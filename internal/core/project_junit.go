package core

import (
	"context"
	"fmt"
	"strings"

	"github.com/castrowithcee/qatlas-argus/internal/core/results"
)

// SetJUnit sets the pattern of the JUnit XML files of the project, relative to its directory with "/" as the
// separator on every system; an empty pattern clears it. A pattern that leaves the project is refused.
func (s *Store) SetJUnit(ctx context.Context, name, pattern string) (Project, error) {
	return s.changeNamed(ctx, name, func(tx Tx, p *Project) error { return p.setJUnit(ctx, tx, pattern) })
}

func (p *Project) setJUnit(ctx context.Context, tx Tx, pattern string) error {
	pattern = strings.TrimSpace(pattern)
	if pattern != "" {
		if err := results.CheckPattern(pattern); err != nil {
			return refuse(SettingJUnit, fmt.Errorf("%w: %v", ErrInvalid, err))
		}
	}
	p.JUnit = pattern
	_, err := tx.ExecContext(ctx, `UPDATE projects SET junit_pattern = ? WHERE id = ?`, pattern, p.ID)
	return err
}
