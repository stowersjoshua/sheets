package sheets

import (
	"os"
	"path/filepath"

	"github.com/BurntSushi/toml"
	"github.com/charmbracelet/lipgloss"
)

// Theme holds the colours sheets draws with. Each value is a hex colour ("#a5c8ff") or an ANSI
// number ("8"). An empty value means "use the terminal's own colour", which keeps a translucent
// terminal see-through. Values not set in theme.toml keep sheets' built-in look.
type Theme struct {
	Header       string `toml:"header"`        // column letters and row numbers
	HeaderActive string `toml:"header_active"` // the active cell's column letter and row number
	Grid         string `toml:"grid"`          // cell borders
	Formula      string `toml:"formula"`       // cells holding a formula
	Error        string `toml:"error"`         // formula errors, command errors

	// The active cell. If cursor is empty, the active cell is drawn in reverse video.
	Cursor          string `toml:"cursor"`
	OnCursor        string `toml:"on_cursor"`
	FormulaCursor   string `toml:"formula_cursor"` // the active cell when it holds a formula
	OnFormulaCursor string `toml:"on_formula_cursor"`
	ErrorCursor     string `toml:"error_cursor"` // the active cell when its formula fails
	OnErrorCursor   string `toml:"on_error_cursor"`

	Selection         string `toml:"selection"` // visual-mode range
	OnSelection       string `toml:"on_selection"`
	SelectionCursor   string `toml:"selection_cursor"` // the active cell inside the range
	OnSelectionCursor string `toml:"on_selection_cursor"`

	StatusBackground string `toml:"status_background"`
	StatusText       string `toml:"status_text"`
	StatusAccent     string `toml:"status_accent"`
	EditCursor       string `toml:"edit_cursor"` // text cursor while editing a cell

	// The mode label at the left of the status bar.
	ModeNormal     string `toml:"mode_normal"`
	OnModeNormal   string `toml:"on_mode_normal"`
	ModeInsert     string `toml:"mode_insert"`
	OnModeInsert   string `toml:"on_mode_insert"`
	ModeSelect     string `toml:"mode_select"`
	OnModeSelect   string `toml:"on_mode_select"`
	ModeGoto       string `toml:"mode_goto"`
	OnModeGoto     string `toml:"on_mode_goto"`
	GotoColumn     string `toml:"goto_column"` // jump labels for columns
	GotoRow        string `toml:"goto_row"`    // jump labels for rows
	GotoDim        string `toml:"goto_dim"`    // everything else while jump labels show
	CommandLine    string `toml:"command_line"`
	SelectedBorder string `toml:"selection_border"`
}

func defaultTheme() Theme {
	return Theme{
		Header:            "8",
		HeaderActive:      "15",
		Grid:              "8",
		Formula:           "2",
		Error:             "9",
		OnFormulaCursor:   "2",
		OnErrorCursor:     "9",
		Selection:         "#264F78",
		OnSelection:       "15",
		SelectionCursor:   "#2F66C7",
		OnSelectionCursor: "15",
		StatusBackground:  "0",
		StatusText:        "7",
		StatusAccent:      "#D79921",
		EditCursor:        "#D79921",
		ModeNormal:        "33",
		OnModeNormal:      "15",
		ModeInsert:        "#D79921",
		OnModeInsert:      "15",
		ModeSelect:        "13",
		OnModeSelect:      "15",
		ModeGoto:          "#61AFEF",
		OnModeGoto:        "0",
		GotoColumn:        "#61AFEF",
		GotoRow:           "#E5C07B",
		GotoDim:           "239",
		CommandLine:       "7",
		SelectedBorder:    "#2F66C7",
	}
}

// LoadTheme reads $XDG_CONFIG_HOME/sheets/theme.toml (or ~/.config/sheets/theme.toml) over the
// defaults. A missing or unreadable file leaves the defaults alone.
func LoadTheme() Theme {
	t := defaultTheme()
	dir := os.Getenv("XDG_CONFIG_HOME")
	if dir == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return t
		}
		dir = filepath.Join(home, ".config")
	}
	_, _ = toml.DecodeFile(filepath.Join(dir, "sheets", "theme.toml"), &t)
	return t
}

// fg and bg add a colour to a style only when one is set, so an empty theme value leaves the
// terminal's own colour (and its transparency) in place.
func fg(s lipgloss.Style, c string) lipgloss.Style {
	if c == "" {
		return s
	}
	return s.Foreground(lipgloss.Color(c))
}

func bg(s lipgloss.Style, c string) lipgloss.Style {
	if c == "" {
		return s
	}
	return s.Background(lipgloss.Color(c))
}

// cursorStyle is the active cell: filled with fill and drawn in text, or reverse video when no
// fill is set (text then tints the reversed colours, as sheets did originally).
func cursorStyle(fill, text string) lipgloss.Style {
	if fill == "" {
		return fg(lipgloss.NewStyle().Reverse(true), text)
	}
	return fg(bg(lipgloss.NewStyle(), fill), text)
}
