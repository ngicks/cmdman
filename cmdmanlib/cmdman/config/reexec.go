package config

import (
	"errors"
	"fmt"
)

// ErrNoReexecArgv reports that a feature needs to re-execute the host binary
// and [Config.Reexec] carries no builder for it.
var ErrNoReexecArgv = errors.New("cmdman config: no re-exec argv builder")

// ReexecArgv builds the command lines with which cmdman re-executes its host
// binary: the monitor that supervises a command, and the processes a
// multiplexer pane runs. The library names no CLI verb; the host binary
// knows its own executable, flags and subcommands, and fills every builder.
//
// Each builder returns the whole argv, the executable included. A nil builder
// makes the feature that needs it fail with [ErrNoReexecArgv].
//
// No layer of [Load] sets it, so it gets no partial variant of its own.
//
//kama:partial ignore
type ReexecArgv struct {
	// Monitor returns the argv of the process that supervises command id.
	// cfg is the configuration the monitor must run under; its dirs and its
	// [Config.ConfigPath] have to reach the child, which inherits the
	// environment but not the flags.
	Monitor func(cfg Config, id string) ([]string, error)
	// Attach returns the argv of a pane that attaches to command id.
	Attach func(cfg Config, id string) ([]string, error)
	// Logs returns the argv of a pane that follows the logs of command id
	// across its restarts.
	Logs func(cfg Config, id string) ([]string, error)
	// Widget returns the argv of a frame pane that runs the built-in
	// component. muxToken names the multiplexer window the frame is docked
	// in, or is empty when no window was resolved.
	Widget func(cfg Config, component, muxToken string) ([]string, error)
}

// MonitorArgv returns the argv [ReexecArgv.Monitor] builds for id under c.
func (c Config) MonitorArgv(id string) ([]string, error) {
	if c.Reexec.Monitor == nil {
		return nil, fmt.Errorf("%w: Monitor", ErrNoReexecArgv)
	}
	return checkArgv("Monitor")(c.Reexec.Monitor(c, id))
}

// AttachArgv returns the argv [ReexecArgv.Attach] builds for id under c.
func (c Config) AttachArgv(id string) ([]string, error) {
	if c.Reexec.Attach == nil {
		return nil, fmt.Errorf("%w: Attach", ErrNoReexecArgv)
	}
	return checkArgv("Attach")(c.Reexec.Attach(c, id))
}

// LogsArgv returns the argv [ReexecArgv.Logs] builds for id under c.
func (c Config) LogsArgv(id string) ([]string, error) {
	if c.Reexec.Logs == nil {
		return nil, fmt.Errorf("%w: Logs", ErrNoReexecArgv)
	}
	return checkArgv("Logs")(c.Reexec.Logs(c, id))
}

// WidgetArgv returns the argv [ReexecArgv.Widget] builds for component under
// c.
func (c Config) WidgetArgv(component, muxToken string) ([]string, error) {
	if c.Reexec.Widget == nil {
		return nil, fmt.Errorf("%w: Widget", ErrNoReexecArgv)
	}
	return checkArgv("Widget")(c.Reexec.Widget(c, component, muxToken))
}

// checkArgv wraps a builder's error with the builder's name and rejects an
// empty argv, which would otherwise surface as an opaque exec failure.
func checkArgv(name string) func([]string, error) ([]string, error) {
	return func(argv []string, err error) ([]string, error) {
		if err != nil {
			return nil, fmt.Errorf("build %s argv: %w", name, err)
		}
		if len(argv) == 0 {
			return nil, fmt.Errorf("build %s argv: builder returned an empty argv", name)
		}
		return argv, nil
	}
}
