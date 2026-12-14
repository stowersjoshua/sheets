package sheets

import (
	"os"
	"testing"
)

// TestMain keeps the tests away from the user's own config (keys, theme.toml) and saved column
// widths, so they see sheets' defaults and never write to ~/.local/state.
func TestMain(m *testing.M) {
	dir, err := os.MkdirTemp("", "sheets-test-")
	if err != nil {
		panic(err)
	}
	os.Setenv("XDG_CONFIG_HOME", dir+"/config")
	os.Setenv("XDG_STATE_HOME", dir+"/state")
	code := m.Run()
	os.RemoveAll(dir)
	os.Exit(code)
}
