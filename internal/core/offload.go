package core

import (
	"context"
	"database/sql"
	"fmt"
	"regexp"
	"slices"
	"strings"
)

// LocalMachine stands for this machine in an order of machines. No host can have this name.
const LocalMachine = ":local"

// Offload says which recipes a run started on this machine hands to a host, and where.
type Offload struct {
	// Patterns are globs of recipe names where "*" stands for any characters; none means nothing is offloaded.
	Patterns []string
	// Order are the machines in the order they are tried: names of hosts and LocalMachine.
	Order []string
}

// Matches reports whether the recipe is offloaded.
func (o Offload) Matches(recipe string) bool {
	return slices.ContainsFunc(o.Patterns, func(p string) bool { return globMatch(p, recipe) })
}

// ProjectOffload is where a project deviates from the machine; a nil value is inherited. An empty list of patterns
// means the project is never offloaded.
type ProjectOffload struct{ Patterns, Order *[]string }

// Over is the setting that counts for the project.
func (p ProjectOffload) Over(o Offload) Offload {
	if p.Patterns != nil {
		o.Patterns = *p.Patterns
	}
	if p.Order != nil {
		o.Order = *p.Order
	}
	return o
}

// OffloadChange names the values to change; a nil field stays as it is. Both are comma-separated lists, and an empty
// one empties the value. InheritPatterns and InheritOrder, for a project only, take the deviation off.
type OffloadChange struct {
	Patterns, Order               *string
	InheritPatterns, InheritOrder bool
}

// The settings of the offload as a SettingError names them.
const (
	SettingOffloadPatterns = "offload_patterns"
	SettingOffloadOrder    = "offload_order"
)

var offloadPattern = regexp.MustCompile(`^[A-Za-z0-9_*][A-Za-z0-9_.*-]*$`)

func offloadPatterns(list string) ([]string, error) {
	out := SplitPatterns(list)
	for i, p := range out {
		if !offloadPattern.MatchString(p) {
			return nil, refuse(SettingOffloadPatterns, fmt.Errorf("%w: %q is not a usable recipe pattern: use letters, digits, . _ - and * as a wildcard", ErrInvalid, p))
		}
		if slices.Contains(out[:i], p) {
			return nil, refuse(SettingOffloadPatterns, fmt.Errorf("%w: the pattern %q is named twice", ErrInvalid, p))
		}
	}
	return out, nil
}

// offloadOrder checks the machines and returns the hosts with their registered names.
func offloadOrder(ctx context.Context, tx Tx, list string) ([]string, error) {
	out := SplitPatterns(list)
	for i, name := range out {
		if strings.EqualFold(name, LocalMachine) {
			out[i] = LocalMachine
		} else if err := tx.QueryRowContext(ctx, `SELECT name FROM hosts WHERE name = ?`, name).Scan(&out[i]); err == sql.ErrNoRows {
			return nil, refuse(SettingOffloadOrder, fmt.Errorf("%w: no host named %q; this machine is %q", ErrNotFound, name, LocalMachine))
		} else if err != nil {
			return nil, err
		}
		if slices.Contains(out[:i], out[i]) {
			return nil, refuse(SettingOffloadOrder, fmt.Errorf("%w: %q is named twice", ErrInvalid, out[i]))
		}
	}
	return out, nil
}

// Offload is the setting of this machine.
func (s *Store) Offload(ctx context.Context) (Offload, error) {
	var patterns, order string
	err := s.db.SQL().QueryRowContext(ctx, `SELECT patterns, hosts FROM offload`).Scan(&patterns, &order)
	return Offload{SplitPatterns(patterns), SplitPatterns(order)}, err
}

// SetOffload changes the setting of this machine.
func (s *Store) SetOffload(ctx context.Context, c OffloadChange) (Offload, error) {
	if c.InheritPatterns || c.InheritOrder {
		return Offload{}, fmt.Errorf("%w: only a project can inherit the setting", ErrInvalid)
	}
	err := s.Write(ctx, func(tx Tx) error {
		if c.Patterns != nil {
			list, err := offloadPatterns(*c.Patterns)
			if err != nil {
				return err
			}
			if _, err := tx.ExecContext(ctx, `UPDATE offload SET patterns = ?`, strings.Join(list, ",")); err != nil {
				return err
			}
		}
		if c.Order != nil {
			list, err := offloadOrder(ctx, tx, *c.Order)
			if err != nil {
				return err
			}
			if _, err := tx.ExecContext(ctx, `UPDATE offload SET hosts = ?`, strings.Join(list, ",")); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return Offload{}, err
	}
	return s.Offload(ctx)
}

// SetProjectOffload changes where the project deviates from the setting of this machine.
func (s *Store) SetProjectOffload(ctx context.Context, name string, c OffloadChange) (Project, error) {
	return s.changeNamed(ctx, name, func(tx Tx, p *Project) error { return p.setOffload(ctx, tx, c) })
}

func (p *Project) setOffload(ctx context.Context, tx Tx, c OffloadChange) error {
	if c.InheritPatterns && c.Patterns != nil || c.InheritOrder && c.Order != nil {
		return fmt.Errorf("%w: a value is either given or inherited", ErrInvalid)
	}
	o := p.Offload
	if c.InheritPatterns {
		o.Patterns = nil
	}
	if c.InheritOrder {
		o.Order = nil
	}
	if c.Patterns != nil {
		list, err := offloadPatterns(*c.Patterns)
		if err != nil {
			return err
		}
		o.Patterns = &list
	}
	if c.Order != nil {
		list, err := offloadOrder(ctx, tx, *c.Order)
		if err != nil {
			return err
		}
		o.Order = &list
	}
	if _, err := tx.ExecContext(ctx, `UPDATE projects SET offload_patterns = ?, offload_order = ? WHERE id = ?`,
		joined(o.Patterns), joined(o.Order), p.ID); err != nil {
		return err
	}
	p.Offload = o
	return nil
}

// joined is a list of a project as the database keeps it, nil for an inherited one.
func joined(list *[]string) *string {
	if list == nil {
		return nil
	}
	s := strings.Join(*list, ",")
	return &s
}

func split(text sql.NullString) *[]string {
	if !text.Valid {
		return nil
	}
	list := SplitPatterns(text.String)
	return &list
}

// HostUse is where the order of machines named a host.
type HostUse struct {
	// Device is the setting of this machine.
	Device bool
	// Projects are the names of the projects with an order of their own that named it.
	Projects []string
}

// dropFromOrders takes the host out of every order. An order it empties stays empty: it is neither inherited again
// nor read as this machine.
func dropFromOrders(ctx context.Context, tx Tx, host string) (HostUse, error) {
	var use HostUse
	without := func(order []string) (string, bool) {
		rest := slices.DeleteFunc(slices.Clone(order), func(n string) bool { return strings.EqualFold(n, host) })
		return strings.Join(rest, ","), len(rest) < len(order)
	}
	var device string
	if err := tx.QueryRowContext(ctx, `SELECT hosts FROM offload`).Scan(&device); err != nil {
		return use, err
	}
	if rest, ok := without(SplitPatterns(device)); ok {
		use.Device = true
		if _, err := tx.ExecContext(ctx, `UPDATE offload SET hosts = ?`, rest); err != nil {
			return use, err
		}
	}
	projects, err := queryProjects(ctx, tx)
	if err != nil {
		return use, err
	}
	for _, p := range projects {
		if p.Offload.Order == nil {
			continue
		}
		if rest, ok := without(*p.Offload.Order); ok {
			use.Projects = append(use.Projects, p.Name)
			if _, err := tx.ExecContext(ctx, `UPDATE projects SET offload_order = ? WHERE id = ?`, rest, p.ID); err != nil {
				return use, err
			}
		}
	}
	return use, nil
}
