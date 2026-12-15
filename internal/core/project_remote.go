package core

import (
	"context"
	"strings"
)

// SetRemote sets the remote commits of the project are tested from; an empty name clears it, which means
// DefaultRemote. Nothing is written into the project: only the name is stored, the URL is read when it is used.
func (s *Store) SetRemote(ctx context.Context, name, remote string) (Project, error) {
	return s.changeNamed(ctx, name, func(tx Tx, p *Project) error { return p.setRemote(ctx, tx, remote) })
}

func (p *Project) setRemote(ctx context.Context, tx Tx, remote string) error {
	remote = strings.TrimSpace(remote)
	if remote != "" {
		if err := checkRemoteName(remote); err != nil {
			return refuse(SettingRemote, err)
		}
	}
	p.Remote = remote
	_, err := tx.ExecContext(ctx, `UPDATE projects SET remote = ? WHERE id = ?`, remote, p.ID)
	return err
}

// RemoteName is the remote commits of the project are tested from.
func (p Project) RemoteName() string {
	if p.Remote == "" {
		return DefaultRemote
	}
	return p.Remote
}
