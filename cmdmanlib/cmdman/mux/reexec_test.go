package mux

import (
	"os"
	"testing"

	"github.com/ngicks/cmdman/cmdmanlib/cmdman/config"
)

// testReexec stands in for the host binary's re-exec builders. The library
// leaves the argv shape to the host; the tests pin the plumbing with argv that
// mirrors the cmdman CLI's, so a pane's command reads the same as in a real
// window.
func testReexec(exe string) config.ReexecArgv {
	dirs := func(cfg config.Config) []string {
		argv := []string{exe}
		if cfg.DataDir != "" {
			argv = append(argv, "--data-dir", cfg.DataDir)
		}
		if cfg.RuntimeDir != "" {
			argv = append(argv, "--runtime-dir", cfg.RuntimeDir)
		}
		return argv
	}
	return config.ReexecArgv{
		Attach: func(cfg config.Config, id string) ([]string, error) {
			return append(dirs(cfg), "attach", id), nil
		},
		Logs: func(cfg config.Config, id string) ([]string, error) {
			return append(dirs(cfg), "logs", "--sticky", id), nil
		},
		Widget: func(_ config.Config, component, muxToken string) ([]string, error) {
			argv := []string{exe, "tui", "widget", component, "--no-quit"}
			if muxToken != "" {
				argv = append(argv, "--mux-token", muxToken)
			}
			return argv, nil
		},
	}
}

// testExecutable is the test binary, which stands in for the host binary in
// panes the tests spawn for real.
func testExecutable(t *testing.T) string {
	t.Helper()
	exe, err := os.Executable()
	if err != nil {
		t.Fatalf("os.Executable: %v", err)
	}
	return exe
}
