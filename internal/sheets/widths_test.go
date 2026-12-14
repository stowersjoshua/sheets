package sheets

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

func widthTestModel(t *testing.T) model {
	t.Helper()
	t.Setenv("XDG_STATE_HOME", t.TempDir())
	m := newModel()
	m.width = 80
	m.height = 24
	return m
}

func runCommand(t *testing.T, m model, command string) model {
	t.Helper()
	keys := []tea.KeyMsg{runeKey(":")}
	for _, r := range command {
		keys = append(keys, runeKey(string(r)))
	}
	keys = append(keys, tea.KeyMsg{Type: tea.KeyEnter})
	return applyKeys(t, m, keys...)
}

func TestWidenAndNarrowColumnWithCounts(t *testing.T) {
	m := widthTestModel(t)

	m = applyKeys(t, m, runeKey(">"))
	if got := m.colWidth(0); got != 13 {
		t.Fatalf("expected > to widen A to 13, got %d", got)
	}
	m = applyKeys(t, m, runeKey("5"), runeKey(">"))
	if got := m.colWidth(0); got != 18 {
		t.Fatalf("expected 5> to widen A to 18, got %d", got)
	}
	m = applyKeys(t, m, runeKey("4"), runeKey("0"), runeKey("<"))
	if got := m.colWidth(0); got != minColWidth {
		t.Fatalf("expected 40< to stop at the minimum %d, got %d", minColWidth, got)
	}
	if got := m.colWidth(1); got != m.cellWidth {
		t.Fatalf("expected B to keep the default width, got %d", got)
	}
}

func TestFitColumnUsesDisplayedValues(t *testing.T) {
	m := widthTestModel(t)
	m.setCellValue(0, 0, "a much longer value")
	m.setCellValue(1, 0, "short")
	m.setCellValue(0, 1, "=1+1")

	m = applyKeys(t, m, runeKey("="))
	if got := m.colWidth(0); got != len("a much longer value")+1 {
		t.Fatalf("expected = to fit A to its longest value plus one, got %d", got)
	}

	m.selectedCol = 1
	m = applyKeys(t, m, runeKey("="))
	if got := m.colWidth(1); got != minColWidth {
		t.Fatalf("expected a formula showing 2 to fit to the minimum, got %d", got)
	}

	m.selectedCol = 2
	m.setColWidth(2, 30)
	m = applyKeys(t, m, runeKey("="))
	if got := m.colWidth(2); got != m.cellWidth {
		t.Fatalf("expected fitting an empty column to reset it, got %d", got)
	}
}

func TestSelectModeResizesEverySelectedColumn(t *testing.T) {
	m := widthTestModel(t)
	m = applyKeys(t, m, runeKey("v"), runeKey("l"), runeKey("l"), runeKey("3"), runeKey(">"))
	for col := range 3 {
		if got := m.colWidth(col); got != 15 {
			t.Fatalf("expected column %s at 15, got %d", columnLabel(col), got)
		}
	}
	if got := m.colWidth(3); got != m.cellWidth {
		t.Fatalf("expected D untouched, got %d", got)
	}
	if m.mode != selectMode {
		t.Fatalf("expected to stay in select mode, got %v", m.mode)
	}
}

func TestEveryRenderedLineHasTheSameWidth(t *testing.T) {
	m := widthTestModel(t)
	m.setColWidth(0, 5)
	m.setColWidth(1, 20)
	m.setCellValue(0, 1, "twenty characters!!!")

	lines := strings.Split(m.View(), "\n")
	header := lipgloss.Width(lines[0])
	for i, line := range lines[:6] {
		if w := lipgloss.Width(line); w != header && strings.TrimSpace(line) != "" {
			t.Fatalf("line %d is %d wide, header is %d:\n%s", i, w, header, m.View())
		}
	}
	if !strings.Contains(m.View(), "twenty characters!!!") {
		t.Fatalf("expected the widened column to show its full value:\n%s", m.View())
	}
}

func TestScrollingRightWithWideColumns(t *testing.T) {
	m := widthTestModel(t)
	m.setColWidth(0, 40)
	m.setColWidth(1, 40)

	m = applyKeys(t, m, runeKey("l"))
	if m.colOffset != 1 {
		t.Fatalf("expected moving to B to scroll A out of view, got offset %d", m.colOffset)
	}
	if got := m.visibleCols(); got < 1 {
		t.Fatalf("expected at least one visible column, got %d", got)
	}
}

func TestOversizedColumnIsClampedToTheWindow(t *testing.T) {
	m := widthTestModel(t)
	m.setColWidth(0, maxColWidth)
	if got, room := m.colWidth(0), m.width-m.rowLabelWidth-3; got != room {
		t.Fatalf("expected A drawn at the room available (%d), got %d", room, got)
	}
	if got := m.storedColWidth(0); got != maxColWidth {
		t.Fatalf("expected the stored width to stay %d, got %d", maxColWidth, got)
	}
}

func TestMouseFindsCellsInVariableWidthColumns(t *testing.T) {
	m := widthTestModel(t)
	m.setColWidth(0, 4)
	start := m.rowLabelWidth + 2

	cases := []struct {
		x       int
		col     int
		onCell  bool
		comment string
	}{
		{start, 0, true, "first character of A"},
		{start + 3, 0, true, "last character of A"},
		{start + 4, 0, false, "border after A"},
		{start + 5, 1, true, "first character of B"},
		{start + 5 + 11, 1, true, "last character of B"},
		{start + 5 + 13, 2, true, "first character of C"},
	}
	for _, tc := range cases {
		_, col, ok := m.cellFromMouse(tc.x, 2)
		if ok != tc.onCell || (ok && col != tc.col) {
			t.Fatalf("%s: x=%d gave col=%d ok=%v", tc.comment, tc.x, col, ok)
		}
	}
}

func TestInsertingAColumnShiftsWidths(t *testing.T) {
	m := widthTestModel(t)
	m.setColWidth(1, 20)
	m.selectedCol = 0
	m = applyKeys(t, m, runeKey("a"), tea.KeyMsg{Type: tea.KeyEsc})
	if got := m.colWidth(2); got != 20 {
		t.Fatalf("expected B's width to move to C, got %d", got)
	}
	if got := m.colWidth(1); got != m.cellWidth {
		t.Fatalf("expected the new column B at the default width, got %d", got)
	}
}

func TestWidthAndFitCommands(t *testing.T) {
	m := widthTestModel(t)
	m.setCellValue(0, 0, "abcdefghijklmnopqrstuvwxyz")
	m.setCellValue(0, 2, "x")

	m = runCommand(t, m, "width 30")
	if got := m.colWidth(0); got != 30 || m.commandError {
		t.Fatalf("expected :width 30 to set A to 30, got %d (%q)", got, m.commandMessage)
	}
	m = runCommand(t, m, "width")
	if !strings.Contains(m.commandMessage, "30") {
		t.Fatalf("expected :width to report 30, got %q", m.commandMessage)
	}
	m = runCommand(t, m, "width 1")
	if !m.commandError || m.colWidth(0) != 30 {
		t.Fatalf("expected :width 1 to be refused, got %q and width %d", m.commandMessage, m.colWidth(0))
	}
	m = runCommand(t, m, "width reset")
	if got := m.colWidth(0); got != m.cellWidth {
		t.Fatalf("expected :width reset to restore A, got %d", got)
	}
	m = runCommand(t, m, "fit all")
	if m.colWidth(0) != 27 || m.colWidth(2) != minColWidth || m.colWidth(1) != m.cellWidth {
		t.Fatalf("expected :fit all to fit A and C only, got A=%d B=%d C=%d", m.colWidth(0), m.colWidth(1), m.colWidth(2))
	}
	m = runCommand(t, m, "width reset all")
	if len(m.colWidths) != 0 {
		t.Fatalf("expected :width reset all to clear every width, got %v", m.colWidths)
	}
}

func TestWidthsAreRememberedPerFile(t *testing.T) {
	m := widthTestModel(t)
	path := writeTempCSV(t, "people.csv", "name,email\nAda,ada@example.com\n")
	other := writeTempCSV(t, "other.csv", "x,y\n")

	if err := m.loadCSVFile(path); err != nil {
		t.Fatal(err)
	}
	m = applyKeys(t, m, runeKey("l"), runeKey("="))
	want := len("ada@example.com") + 1

	reopened := newModel()
	if err := reopened.loadCSVFile(path); err != nil {
		t.Fatal(err)
	}
	if got := reopened.colWidth(1); got != want {
		t.Fatalf("expected B to reopen at %d, got %d", want, got)
	}
	if reopened.dirtyFile {
		t.Fatalf("expected resizing not to mark the CSV as modified")
	}

	if err := reopened.loadCSVFile(other); err != nil {
		t.Fatal(err)
	}
	if len(reopened.colWidths) != 0 {
		t.Fatalf("expected another file to start with default widths, got %v", reopened.colWidths)
	}
}
