package cmdman

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/ngicks/cmdman/cmdmanlib/cmdman/model"
	"github.com/ngicks/cmdman/cmdmanlib/cmdman/monitor"
)

func (s *Service) Start(ctx context.Context, idOrName string) error {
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
	switch state {
	case model.EventTypeCreated, model.EventTypeExited, model.EventTypeFailed:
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
