package core

import (
	"context"
	"fmt"
)

// MaxPorts is the most ports a project can ask for per run.
const MaxPorts = 10

// SettingPorts is the setting of the number of ports of a run, as a SettingError names it.
const SettingPorts = "ports"

// SetPorts sets how many TCP ports on 127.0.0.1 each run of the project gets; 0 means none.
func (s *Store) SetPorts(ctx context.Context, name string, n int) (Project, error) {
	return s.changeNamed(ctx, name, func(tx Tx, p *Project) error { return p.setPorts(ctx, tx, n) })
}

func (p *Project) setPorts(ctx context.Context, tx Tx, n int) error {
	if n < 0 || n > MaxPorts {
		return refuse(SettingPorts, fmt.Errorf("%w: %d ports is not allowed: use 0 to %d", ErrInvalid, n, MaxPorts))
	}
	p.Ports = n
	_, err := tx.ExecContext(ctx, `UPDATE projects SET port_count = ? WHERE id = ?`, n, p.ID)
	return err
}
