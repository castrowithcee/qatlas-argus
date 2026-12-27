package core

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// Host is a remote qargus service, reached through a local address that a relay client or a tunnel provides.
type Host struct {
	Name      string
	Address   string
	CreatedAt time.Time
}

var hostName = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]{0,62}$`)

// HostNetwork checks a host address and returns the network and the address to dial: an absolute path is a
// Unix socket, otherwise only 127.0.0.1, [::1] and localhost with a port are allowed. Argus never reaches
// another network address. The address comes back normalized (localhost in lower case).
func HostNetwork(address string) (network, addr string, err error) {
	if strings.ContainsRune(address, 0) {
		return "", "", fmt.Errorf("%w: the address contains a NUL character", ErrInvalid)
	}
	if filepath.IsAbs(address) {
		return "unix", address, nil
	}
	host, port, splitErr := net.SplitHostPort(address)
	n, convErr := strconv.Atoi(port)
	if splitErr != nil || convErr != nil || n < 1 || n > 65535 || port != strconv.Itoa(n) {
		return "", "", fmt.Errorf("%w: %q is not a socket path or a loopback address with a port", ErrInvalid, address)
	}
	switch strings.ToLower(host) {
	case "127.0.0.1", "::1", "localhost":
		return "tcp", net.JoinHostPort(strings.ToLower(host), port), nil
	}
	return "", "", fmt.Errorf("%w: %q is not a loopback address; only 127.0.0.1, [::1] and localhost are allowed", ErrInvalid, address)
}

// AddHost registers the host name with its address.
func (s *Store) AddHost(ctx context.Context, name, address string) (Host, error) {
	if !hostName.MatchString(name) {
		return Host{}, fmt.Errorf("%w: %q is not a usable host name (letters, digits, . _ -, starting with a letter or digit, up to 63 characters)", ErrInvalid, name)
	}
	_, address, err := HostNetwork(address)
	if err != nil {
		return Host{}, err
	}
	h := Host{Name: name, Address: address, CreatedAt: time.Now().UTC().Truncate(time.Second)}
	err = s.Write(ctx, func(tx Tx) error {
		var n int
		if err := tx.QueryRowContext(ctx, `SELECT count(*) FROM hosts WHERE name = ?`, name).Scan(&n); err != nil {
			return err
		}
		if n > 0 {
			return fmt.Errorf("%w: a host named %q exists", ErrExists, name)
		}
		_, err := tx.ExecContext(ctx, `INSERT INTO hosts (name, address, created_at) VALUES (?, ?, ?)`,
			h.Name, h.Address, h.CreatedAt.Format(time.RFC3339))
		return err
	})
	return h, err
}

// Instance is the random ID of this data directory. It stays the same whatever name and address others reach it by.
func (s *Store) Instance(ctx context.Context) (string, error) {
	var id string
	err := s.db.SQL().QueryRowContext(ctx, `SELECT id FROM instance`).Scan(&id)
	return id, err
}

// RemoveHost drops the entry of the host and takes it out of every order of machines, which it reports.
func (s *Store) RemoveHost(ctx context.Context, name string) (Host, HostUse, error) {
	h, err := s.FindHost(ctx, name)
	if err != nil {
		return Host{}, HostUse{}, err
	}
	var use HostUse
	err = s.Write(ctx, func(tx Tx) error {
		if use, err = dropFromOrders(ctx, tx, h.Name); err != nil {
			return err
		}
		_, err := tx.ExecContext(ctx, `DELETE FROM hosts WHERE name = ?`, h.Name)
		return err
	})
	return h, use, err
}

// Hosts lists the hosts by name.
func (s *Store) Hosts(ctx context.Context) ([]Host, error) {
	rows, err := s.db.SQL().QueryContext(ctx, `SELECT name, address, created_at FROM hosts ORDER BY name`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Host
	for rows.Next() {
		var h Host
		var created string
		if err := rows.Scan(&h.Name, &h.Address, &created); err != nil {
			return nil, err
		}
		h.CreatedAt, _ = time.Parse(time.RFC3339, created)
		out = append(out, h)
	}
	return out, rows.Err()
}

// FindHost returns the host with the name, regardless of case; an unknown name wraps ErrNotFound.
func (s *Store) FindHost(ctx context.Context, name string) (Host, error) {
	var h Host
	var created string
	err := s.db.SQL().QueryRowContext(ctx, `SELECT name, address, created_at FROM hosts WHERE name = ?`, name).
		Scan(&h.Name, &h.Address, &created)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return Host{}, fmt.Errorf("%w: no host named %q", ErrNotFound, name)
		}
		return Host{}, err
	}
	h.CreatedAt, _ = time.Parse(time.RFC3339, created)
	return h, nil
}
