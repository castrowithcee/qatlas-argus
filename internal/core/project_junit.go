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
	pattern = strings.TrimSpace(pattern)
	if pattern != "" {
		if err := results.CheckPattern(pattern); err != nil {
			return Project{}, fmt.Errorf("%w: %v", ErrInvalid, err)
		}
	}
	var p Project
	err := s.Write(ctx, func(tx Tx) error {
		var err error
		if p, err = findProject(ctx, tx, name); err != nil {
			return err
		}
		_, err = tx.ExecContext(ctx, `UPDATE projects SET junit_pattern = ? WHERE id = ?`, pattern, p.ID)
		return err
	})
	if err != nil {
		return Project{}, err
	}
	p.JUnit = pattern
	return p, nil
}
