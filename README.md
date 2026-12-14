# Sheets

Spreadsheets in your terminal.

<br />
<p align="center">
  <img width="750" height="600" alt="demo" src="https://github.com/user-attachments/assets/6531c666-34dd-4616-b341-e0ac9c54ec7c" />
</p>
<br />

## Personalizations

This is a personal fork of [maaslalani/sheets](https://github.com/maaslalani/sheets). Everything below
the section is upstream's documentation. It adds two things: **adjustable column widths** and
**configurable colors**.

### Column widths

Every column starts 12 characters wide. Change it with:

| Key or command | What it does |
|---|---|
| <kbd>></kbd>, <kbd><</kbd> | Widen or narrow the current column by one character. A count resizes by that many: <kbd>5></kbd> |
| <kbd>=</kbd> | Fit the current column to its longest value |
| <kbd>></kbd>, <kbd><</kbd> in visual mode | Resize every selected column at once (<kbd>V</kbd> selects whole rows, so every used column) |
| `:fit` · `:fit all` (or `:fitall`) | Fit the current column · fit every column that has values |
| `:width` · `:width 20` | Show the current column's width · set it (3 to 200) |
| `:width reset` · `:width reset all` | Put the current column · every column back to 12 |

- A column wider than the window is drawn at the window's width, and keeps its set width for when there's room.
- **Widths are remembered per file.** A CSV has nowhere to keep them, so they're saved to
  `~/.local/state/sheets/column-widths.json` (or `$XDG_STATE_HOME/sheets/`) as soon as they change, and come back
  the next time that file is opened. They don't count as an unsaved change to the spreadsheet.
- Inserting a column with <kbd>a</kbd> or <kbd>A</kbd> moves the widths along with the columns.
- In visual mode <kbd>=</kbd> still starts a formula, as upstream.
- The keys can be changed in `config.toml` with the actions `widen_column`, `narrow_column` and `fit_column`.

### Colors

Every color is configurable through `~/.config/sheets/theme.toml` (or `$XDG_CONFIG_HOME/sheets/theme.toml`).

- Each value is a hex color (`"#a5c8ff"`) or an ANSI color number (`"8"`).
- Leave a key out to keep the upstream color, so without a theme file sheets looks exactly like upstream.
- Set a key to `""` to use the terminal's own color. With a translucent terminal, that keeps the
  grid and status bar see-through.
- The file is read at startup; restart sheets to see changes.

```toml
header = "#8d9199"            # column letters and row numbers
header_active = "#a5c8ff"     # the active cell's letter and number
grid = "#43474e"              # cell borders
formula = "#dabde2"           # cells holding a formula
error = "#ffb4ab"             # formula and command errors

cursor = "#a5c8ff"            # the active cell (leave unset for reverse video)
on_cursor = "#00315e"
formula_cursor = "#dabde2"    # the active cell when it holds a formula
on_formula_cursor = "#3d2946"
error_cursor = "#ffb4ab"      # the active cell when its formula fails
on_error_cursor = "#690005"

selection = "#224876"         # a visual-mode range
on_selection = "#d4e3ff"
selection_cursor = "#3c6090"  # the active cell inside the range
on_selection_cursor = "#d4e3ff"
selection_border = "#a5c8ff"

status_background = ""        # "" lets the terminal background show through
status_text = "#c3c6cf"
status_accent = "#dabde2"
edit_cursor = "#dabde2"       # text cursor while editing a cell
command_line = "#e1e2e9"

mode_normal = "#a5c8ff"       # the mode label at the left of the status bar
on_mode_normal = "#00315e"
mode_insert = "#dabde2"
on_mode_insert = "#3d2946"
mode_select = "#bcc7dc"
on_mode_select = "#273141"
mode_goto = "#224876"
on_mode_goto = "#d4e3ff"
goto_column = "#a5c8ff"       # jump labels
goto_row = "#dabde2"
goto_dim = "#43474e"          # everything else while jump labels show
```

**Matching the wallpaper:** I generate this file with [matugen](https://github.com/InioX/matugen),
so sheets follows my wallpaper the way the rest of my desktop does. In the template, each value is a
Material color role, such as `"{{colors.primary.default.hex}}"`. The example above is one such output.

### Building this version

```sh
git clone https://github.com/stowersjoshua/sheets && cd sheets
go build -o sheets .
```

## Command Line Interface

Launch the TUI

```bash
> sheets budget.csv
```

Read from stdin:

```bash
> sheets <<< ID,Name,Age
1,Alice,24
2,Bob,32
3,Charlie,26
```

Read a specific cell:

```bash
> sheets budget.csv B9
2760
```

Or, range:

```bash
> sheets budget.csv B1:B3
1200
950
810
```

Modify a cell:

```bash
> sheets budget.csv B7=10 B8=20
```

## Navigation

* <kbd>h</kbd>, <kbd>j</kbd>, <kbd>k</kbd>, <kbd>l</kbd>: Move the active cell
* <kbd>gg</kbd>, <kbd>G</kbd>, <kbd>5G</kbd>, <kbd>gB9</kbd>: Jump to the top, bottom, a row number, or a specific cell
* <kbd>0</kbd>, <kbd>^</kbd>, <kbd>$</kbd>: Jump to the first column, first non-empty column, or last non-empty column in the row
* <kbd>H</kbd>, <kbd>M</kbd>, <kbd>L</kbd>: Jump to the top, middle, or bottom visible row
* <kbd>ctrl+u</kbd>, <kbd>ctrl+d</kbd>: Move half a page up or down
* <kbd>zt</kbd>, <kbd>zz</kbd>, <kbd>zb</kbd>,: Align the current row to the top, middle, or bottom of the window
* <kbd>/</kbd>, <kbd>?</kbd>: Search forward or backward
* <kbd>n</kbd>, <kbd>N</kbd>: Repeat the last search
* <kbd>ma</kbd>, <kbd>'a</kbd>: Set a mark and jump back to it later
* <kbd>ctrl+o</kbd>, <kbd>ctrl+i</kbd>: Move backward or forward through the jump list
* <kbd>q</kbd>, <kbd>ctrl+c</kbd>: Quit

### Editing & Selection

* <kbd>i</kbd>, <kbd>I</kbd>, <kbd>c</kbd>: Edit the current cell, edit from the start, or clear the cell and edit
* <kbd>ESC</kbd>: Leave insert, visual, or command mode
* <kbd>enter</kbd>, <kbd>tab</kbd>, <kbd>shift+tab</kbd>: In insert mode, commit and move down, right, or left
* <kbd>ctrl+n</kbd>, <kbd>ctrl+p</kbd>: In insert mode, commit and move down or up
* <kbd>o</kbd>, <kbd>O</kbd>: Insert a row below or above and start editing
* <kbd>v</kbd>, <kbd>V</kbd>: Start a visual selection or row selection
* <kbd>y</kbd>, <kbd>yy</kbd>: Copy the current cell, or yank the current row(s)
* <kbd>x</kbd>, <kbd>p</kbd>: Cut the current cell or selection, and paste the current register
* <kbd>dd</kbd>: Delete the current row
* <kbd>u</kbd>, <kbd>ctrl+r</kbd>, <kbd>U</kbd>: Undo and redo
* <kbd>.</kbd>: Repeat the last change

### Visual Mode

* <kbd>=</kbd>: In visual mode, insert a formula after the selected range `=|(B1:B8)`.

### Command Mode

Press <kbd>:</kbd> to open the command prompt, then use commands such as:

- <kbd>:w</kbd> to save
- <kbd>:w path.csv</kbd> to save to a new file
- <kbd>:e path.csv</kbd> to open another CSV
- <kbd>:q</kbd> or <kbd>:wq</kbd> to quit
- <kbd>:goto B9</kbd> or <kbd>:B9</kbd> to jump to a cell

## Configuration

Keybindings can be customized via a [Helix](https://docs.helix-editor.com/keymap.html)-style TOML config file at `~/.config/sheets/config.toml` (or `$XDG_CONFIG_HOME/sheets/config.toml`).

```toml
[keys.normal]
"C-c" = "quit"
"C-s" = "command_prompt"

[keys.insert]
"C-c" = "commit_down"

[keys.select]
"d" = "cut_selection"
```

Each section maps a key to an action name. Only specify the bindings you want to override — unset keys keep their defaults. Set a key to `"nop"` to disable it.

<details>
<summary>Available actions</summary>

#### Navigation

| Action | Description |
|--------|-------------|
| `move_left` | Move one cell left |
| `move_right` | Move one cell right |
| `move_up` | Move one cell up |
| `move_down` | Move one cell down |
| `move_to_first_col` | Jump to first column |
| `move_to_first_nonempty_col` | Jump to first non-empty column |
| `move_to_last_nonempty_col` | Jump to last non-empty column |
| `move_to_window_top` | Jump to top visible row |
| `move_to_window_middle` | Jump to middle visible row |
| `move_to_window_bottom` | Jump to bottom visible row |
| `scroll_half_up` | Scroll half page up |
| `scroll_half_down` | Scroll half page down |
| `goto_pending` | Start goto cell input |
| `goto_bottom` | Jump to last row |
| `jump_forward` | Jump list forward |
| `jump_backward` | Jump list backward |

#### Editing

| Action | Description |
|--------|-------------|
| `enter_insert` | Edit current cell |
| `enter_insert_start` | Edit from start of cell |
| `change_cell` | Clear cell and edit |
| `delete_pending` | Start delete row |
| `open_col_after` | Insert column after and edit |
| `open_col_before` | Insert column before and edit |
| `open_row_below` | Insert row below and edit |
| `open_row_above` | Insert row above and edit |
| `yank` | Copy cell |
| `cut` | Cut cell |
| `paste` | Paste |
| `undo` | Undo |
| `redo` | Redo |
| `repeat_change` | Repeat last change |
| `toggle_bold` | Toggle bold formatting |
| `widen_column` | Widen the current column (this fork; also in select mode) |
| `narrow_column` | Narrow the current column (this fork; also in select mode) |
| `fit_column` | Fit the current column to its contents (this fork) |

#### Mode

| Action | Description |
|--------|-------------|
| `quit` | Quit |
| `command_prompt` | Open command prompt |
| `search_forward` | Search forward |
| `search_backward` | Search backward |
| `search_next` | Next search match |
| `search_prev` | Previous search match |
| `enter_select` | Enter visual select |
| `enter_row_select` | Enter row select |
| `register_pending` | Select register |
| `mark_set` | Set mark |
| `mark_jump` | Jump to mark |
| `mark_jump_exact` | Jump to mark (exact) |
| `align_pending` | Start alignment command |

#### Select mode

| Action | Description |
|--------|-------------|
| `copy_selection` | Copy selection |
| `copy_selection_ref` | Copy selection as reference |
| `cut_selection` | Cut selection |
| `delete_selection` | Clear selection without affecting clipboard |
| `formula_from_selection` | Insert formula from selection |
| `toggle_row_select` | Toggle row selection |
| `toggle_selection_bold` | Toggle bold on selection |

#### Insert mode

| Action | Description |
|--------|-------------|
| `commit_down` | Commit and move down |
| `commit_right` | Commit and move right |
| `commit_left` | Commit and move left |
| `commit_up` | Commit and move up |
| `cursor_left` | Move cursor left |
| `cursor_right` | Move cursor right |
| `cursor_home` | Move cursor to start |
| `cursor_end` | Move cursor to end |
| `delete_at_cursor` | Delete at cursor |
| `delete_before_cursor` | Delete before cursor |
| `delete_to_start` | Delete to start |
| `delete_to_end` | Delete to end |
| `delete_word_before` | Delete word before cursor |
| `insert_space` | Insert space |

</details>

**Key notation:** `C-x` for Ctrl+x, `S-tab` for Shift+Tab, `ret` for Enter, `space`, `backspace`, `del`, `esc`, `up`/`down`/`left`/`right`, `home`/`end`, `tab`. Literal characters like `h`, `j`, `:`, `/` are written as-is.

## Installation

Install with Homebrew on macOS or Linux:

```sh
brew install sheets
```

Or install with Go:

```sh
go install github.com/maaslalani/sheets@main
```

Or download a binary from the [releases](https://github.com/maaslalani/sheets/releases).

## License

[MIT](https://github.com/maaslalani/sheets/blob/master/LICENSE)

## Feedback

I'd love to hear your feedback on improving `sheets`.

Feel free to reach out via:
* [Email](mailto:maas@lalani.dev)
* [Twitter](https://twitter.com/maaslalani)
* [GitHub issues](https://github.com/maaslalani/sheets/issues/new)

---

<sub><sub>z</sub></sub><sub>z</sub>z
