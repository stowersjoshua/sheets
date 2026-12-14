package sheets

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sort"

	"github.com/mattn/go-runewidth"
)

// Column widths. Every column starts at cellWidth; colWidths holds only the ones that differ.
// Widths belong to the file, not the CSV (which has nowhere to keep them), so they are saved per
// file in $XDG_STATE_HOME/sheets/column-widths.json and restored when the file is opened again.

const (
	minColWidth = 3
	maxColWidth = 200
)

// colWidth is the width a column is drawn at: its own width, but never wider than the window
// can show next to the row numbers.
func (m model) colWidth(col int) int {
	w := m.cellWidth
	if v, ok := m.colWidths[col]; ok {
		w = v
	}
	if m.width > 0 {
		if room := m.width - m.rowLabelWidth - 3; room >= minColWidth && w > room {
			w = room
		}
	}
	return w
}

// storedColWidth is the width a column is set to, before any clamping to the window.
func (m model) storedColWidth(col int) int {
	if v, ok := m.colWidths[col]; ok {
		return v
	}
	return m.cellWidth
}

func (m *model) setColWidth(col, width int) {
	if m.colWidths == nil {
		m.colWidths = make(map[int]int)
	}
	width = clamp(width, minColWidth, maxColWidth)
	if width == m.cellWidth {
		delete(m.colWidths, col)
	} else {
		m.colWidths[col] = width
	}
}

// resizeCols changes each column's width by delta, then keeps the active cell in view and saves.
func (m *model) resizeCols(cols []int, delta int) {
	for _, col := range cols {
		m.setColWidth(col, m.storedColWidth(col)+delta)
	}
	m.afterWidthChange()
}

// fitCols sizes each column to its widest displayed value plus one space. An empty column goes
// back to the default width.
func (m *model) fitCols(cols []int) {
	for _, col := range cols {
		widest := m.contentWidth(col)
		if widest == 0 {
			m.setColWidth(col, m.cellWidth)
			continue
		}
		m.setColWidth(col, widest+1)
	}
	m.afterWidthChange()
}

func (m *model) afterWidthChange() {
	m.ensureVisible()
	m.saveColWidths()
}

func (m model) contentWidth(col int) int {
	widest := 0
	for key := range m.cells {
		if key.col != col {
			continue
		}
		if w := runewidth.StringWidth(m.displayValue(key.row, key.col)); w > widest {
			widest = w
		}
	}
	return widest
}

// usedCols lists every column that holds a value, left to right.
func (m model) usedCols() []int {
	seen := make(map[int]bool)
	for key := range m.cells {
		seen[key.col] = true
	}
	cols := make([]int, 0, len(seen))
	for col := range seen {
		cols = append(cols, col)
	}
	sort.Ints(cols)
	return cols
}

// selectedCols is the active column, or every column in a visual selection.
func (m model) selectedCols() []int {
	if m.mode != selectMode {
		return []int{m.selectedCol}
	}
	lo, hi := min(m.selectCol, m.selectedCol), max(m.selectCol, m.selectedCol)
	if m.selectRows {
		lo, hi = 0, max(0, m.lastUsedCol())
	}
	cols := make([]int, 0, hi-lo+1)
	for col := lo; col <= hi; col++ {
		cols = append(cols, col)
	}
	return cols
}

func (m model) lastUsedCol() int {
	last := 0
	for key := range m.cells {
		last = max(last, key.col)
	}
	return last
}

// shiftColWidths moves widths right by one from insertCol onward, after a column is inserted.
func (m *model) shiftColWidths(insertCol int) {
	if len(m.colWidths) == 0 {
		return
	}
	shifted := make(map[int]int, len(m.colWidths))
	for col, w := range m.colWidths {
		switch {
		case col < insertCol:
			shifted[col] = w
		case col+1 < totalCols:
			shifted[col+1] = w
		}
	}
	m.colWidths = shifted
	m.saveColWidths()
}

// Saved widths: {"/abs/path.csv": {"A": 20, "C": 8}}.

func colWidthsPath() string {
	dir := os.Getenv("XDG_STATE_HOME")
	if dir == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return ""
		}
		dir = filepath.Join(home, ".local", "state")
	}
	return filepath.Join(dir, "sheets", "column-widths.json")
}

func readSavedWidths() map[string]map[string]int {
	saved := make(map[string]map[string]int)
	path := colWidthsPath()
	if path == "" {
		return saved
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return saved
	}
	_ = json.Unmarshal(data, &saved)
	if saved == nil {
		saved = make(map[string]map[string]int)
	}
	return saved
}

func widthKey(file string) string {
	if file == "" {
		return ""
	}
	if abs, err := filepath.Abs(file); err == nil {
		return abs
	}
	return file
}

// restoreColWidths loads the saved widths for the current file, if there are any.
func (m *model) restoreColWidths() {
	m.colWidths = make(map[int]int)
	key := widthKey(m.currentFilePath)
	if key == "" {
		return
	}
	for label, w := range readSavedWidths()[key] {
		if ref, ok := parseCellRef(label + "1"); ok {
			m.setColWidth(ref.col, w)
		}
	}
}

// saveColWidths records the current file's widths. Failures are ignored: widths are a
// convenience, and the spreadsheet itself is unaffected.
func (m model) saveColWidths() {
	key := widthKey(m.currentFilePath)
	path := colWidthsPath()
	if key == "" || path == "" {
		return
	}
	saved := readSavedWidths()
	if len(m.colWidths) == 0 {
		if _, ok := saved[key]; !ok {
			return
		}
		delete(saved, key)
	} else {
		widths := make(map[string]int, len(m.colWidths))
		for col, w := range m.colWidths {
			widths[columnLabel(col)] = w
		}
		saved[key] = widths
	}
	data, err := json.MarshalIndent(saved, "", "  ")
	if err != nil {
		return
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, append(data, '\n'), 0o644); err != nil {
		return
	}
	_ = os.Rename(tmp, path)
}
