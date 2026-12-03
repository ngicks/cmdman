package cmdman

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/ngicks/cmdman/cmdmanlib/cmdman/model"
	"github.com/ngicks/cmdman/cmdmanlib/cmdman/monitor"
	"github.com/ngicks/cmdman/cmdmanlib/cmdman/store"
)

// StartRequest defines a start of one command.
type StartRequest struct {
	IDOrName string
	// Lifecycle configures the start hooks this start runs.
	Lifecycle LifecycleOption
}

// Start starts a command that is created, exited or failed. Its start_pre
// hooks run once the state allows the start, and its start_post hooks once the
// command runs. A start_pre that fails under on_error fail leaves the command
// as it is.
func (s *Service) Start(ctx context.Context, req StartRequest) error {
	st, err := s.openStore(ctx, true)
	if err != nil {
		return fmt.Errorf("open store: %w", err)
	}
	id, name, cfg, err := s.startable(st, req.IDOrName)
	if err != nil {
		return err
	}
	if len(cfg.LifecycleHooks) == 0 {
		return s.start(ctx, id)
	}
	_, err = s.lifecycleRunner().Start(ctx, lifecycleOwner(id, name, cfg),
		req.Lifecycle.options(), func(ctx context.Context) error {
			return s.start(ctx, id)
		})
	return err
}

// startable resolves idOrName to a command whose state allows a start.
func (s *Service) startable(
	st *store.Store,
	idOrName string,
) (id, name string, cfg *model.CommandConfig, err error) {
	id, name, cfg, err = st.GetCommandConfig(idOrName)
	if err != nil {
		return "", "", nil, fmt.Errorf("get command config: %w", err)
	}
	if err := cfg.Validate(); err != nil {
		return "", "", nil, fmt.Errorf("get command config: %w", err)
	}
	state, _, _, err := st.GetCommandState(id)
	if err != nil {
		return "", "", nil, fmt.Errorf("get command state: %w", err)
	}
	if err := checkStartable(idOrName, state); err != nil {
		return "", "", nil, err
	}
	return id, name, cfg, nil
}

func checkStartable(idOrName string, state model.EventType) error {
	switch state {
	case model.EventTypeCreated, model.EventTypeExited, model.EventTypeFailed:
		return nil
	default:
		return fmt.Errorf(
			"command %s is in state %q, must be %q, %q, or %q",
			idOrName,
			state,
			model.EventTypeCreated,
			model.EventTypeExited,
			model.EventTypeFailed,
		)
	}
}

// start is Start without lifecycle hooks.
func (s *Service) start(ctx context.Context, idOrName string) error {
	st, err := s.openStore(ctx, true)
	if err != nil {
		return fmt.Errorf("open store: %w", err)
	}
	id, _, cfg, err := st.GetCommandConfig(idOrName)
	if err != nil {
		return fmt.Errorf("get command config: %w", err)
	}
	if err := cfg.Validate(); err != nil {
		return fmt.Errorf("get command config: %w", err)
	}

	state, _, stateJSON, err := st.GetCommandState(id)
	if err != nil {
		return fmt.Errorf("get command state: %w", err)
	}
	if err := checkStartable(idOrName, state); err != nil {
		return err
	}

	if err := monitor.SpawnMonitor(s.cfg, id); err != nil {
		return fmt.Errorf("spawn monitor: %w", err)
	}
	since := monitor.StateMark{State: state, MonitorPID: stateJSON.MonitorPID}
	if finalState, err := monitor.WaitForState(
		st, id, model.EventTypeRunning, since, 100,
	); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil
		}
		if finalState == model.EventTypeExited {
			return nil
		}
		return fmt.Errorf("%w (state: %s)", err, finalState)
	}
	return nil
}
