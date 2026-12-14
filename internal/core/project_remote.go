package core

import (
	"context"
	"strings"
)

// SetRemote sets the remote commits of the project are tested from; an empty name clears it, which means
// DefaultRemote. Nothing is written into the project: only the name is stored, the URL is read when it is used.
func (s *Store) SetRemote(ctx context.Context, name, remote string) (Project, error) {
	remote = strings.TrimSpace(remote)
	if remote != "" {
		if err := checkRemoteName(remote); err != nil {
			return Project{}, err
		}
	}
	var p Project
	err := s.Write(ctx, func(tx Tx) error {
		var err error
		if p, err = findProject(ctx, tx, name); err != nil {
			return err
		}
		_, err = tx.ExecContext(ctx, `UPDATE projects SET remote = ? WHERE id = ?`, remote, p.ID)
		return err
	})
	if err != nil {
		return Project{}, err
	}
	p.Remote = remote
	return p, nil
}

// RemoteName is the remote commits of the project are tested from.
func (p Project) RemoteName() string {
	if p.Remote == "" {
		return DefaultRemote
	}
	return p.Remote
}
