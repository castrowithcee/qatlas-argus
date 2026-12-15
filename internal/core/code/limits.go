package code

import (
	"cmp"
	"context"
	"database/sql"
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/castrowithcee/qatlas-argus/internal/core"
)

// Origin says where the limit in force for a file and rule comes from.
type Origin string

// The origins in the order of their precedence, the strongest first: an exception of the file, an entry of the
// frozen list, the value of the project, the default of the rule.
const (
	OriginException Origin = "exception"
	OriginFrozen    Origin = "frozen"
	OriginProject   Origin = "project"
	OriginDefault   Origin = "default"
)

// Setting is the limit of a rule for the project and where it comes from: OriginProject or OriginDefault.
type Setting struct {
	Rule   string
	Limit  Limit
	Origin Origin
}

// Exception lifts the limit of one rule for one file: to Limit, or off. Reason says why.
type Exception struct {
	Path   string
	Rule   string
	Limit  Limit
	Reason string
}

// Frozen is the value a file had for a rule when the list was frozen, or when it was last lowered. It is the
// limit of exactly this file and rule.
type Frozen struct {
	Path  string
	Rule  string
	Value int
}

// Limits is everything the code check of a project is set to.
type Limits struct {
	// Settings has one entry per rule, in the order of Rules.
	Settings   []Setting
	Exceptions []Exception
	Frozen     []Frozen
}

type queryer interface {
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
}

// ReadLimits returns the limits of the project.
func ReadLimits(ctx context.Context, s *core.Store, p core.Project) (Limits, error) {
	return readLimits(ctx, s.SQL(), p.ID)
}

func readLimits(ctx context.Context, q queryer, id string) (Limits, error) {
	var l Limits
	set := map[string]Limit{}
	err := scan(ctx, q, `SELECT rule, value FROM code_limits WHERE project_id = ?`, id, func(r *sql.Rows) error {
		var name string
		var v sql.NullInt64
		if err := r.Scan(&name, &v); err != nil {
			return err
		}
		set[name] = fromNull(v)
		return nil
	})
	if err != nil {
		return l, err
	}
	for _, r := range Rules {
		st := Setting{Rule: r.Name, Limit: r.Default, Origin: OriginDefault}
		if v, ok := set[r.Name]; ok {
			st.Limit, st.Origin = v, OriginProject
		}
		l.Settings = append(l.Settings, st)
	}
	err = scan(ctx, q, `SELECT key, rule, value, reason FROM code_exceptions WHERE project_id = ?`, id, func(r *sql.Rows) error {
		var e Exception
		var v sql.NullInt64
		if err := r.Scan(&e.Path, &e.Rule, &v, &e.Reason); err != nil {
			return err
		}
		e.Limit = fromNull(v)
		l.Exceptions = append(l.Exceptions, e)
		return nil
	})
	if err != nil {
		return l, err
	}
	err = scan(ctx, q, `SELECT key, rule, value FROM code_frozen WHERE project_id = ?`, id, func(r *sql.Rows) error {
		var f Frozen
		if err := r.Scan(&f.Path, &f.Rule, &f.Value); err != nil {
			return err
		}
		l.Frozen = append(l.Frozen, f)
		return nil
	})
	byRule := func(a, b string) int { return slices.Index(RuleNames, a) - slices.Index(RuleNames, b) }
	slices.SortFunc(l.Exceptions, func(a, b Exception) int {
		return cmp.Or(strings.Compare(a.Path, b.Path), byRule(a.Rule, b.Rule))
	})
	slices.SortFunc(l.Frozen, func(a, b Frozen) int {
		return cmp.Or(strings.Compare(a.Path, b.Path), byRule(a.Rule, b.Rule))
	})
	return l, err
}

func scan(ctx context.Context, q queryer, query, id string, row func(*sql.Rows) error) error {
	rows, err := q.QueryContext(ctx, query, id)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		if err := row(rows); err != nil {
			return err
		}
	}
	return rows.Err()
}

func fromNull(v sql.NullInt64) Limit {
	if !v.Valid {
		return Off
	}
	return Limit(v.Int64)
}

// toNull stores Off as NULL.
func toNull(l Limit) sql.NullInt64 { return sql.NullInt64{Int64: int64(l), Valid: l != Off} }

// SetLimit changes the limit of a rule for the project and returns the limits afterwards. The value is a
// number, "off", or ValueDefault, which removes the setting of the project.
func SetLimit(ctx context.Context, s *core.Store, p core.Project, rule, value string) (Limits, error) {
	err := s.Write(ctx, func(tx core.Tx) error { return SetLimits(ctx, tx, p.ID, map[string]string{rule: value}) })
	if err != nil {
		return Limits{}, err
	}
	return ReadLimits(ctx, s, p)
}

// SetLimits changes the limits of the rules in values within a transaction of the caller, each to a value as
// SetLimit takes it. A refusal is a core.SettingError that names the rule; the caller gives up the transaction.
func SetLimits(ctx context.Context, tx core.Tx, projectID string, values map[string]string) error {
	for _, rule := range slices.Sorted(maps.Keys(values)) {
		if err := setLimit(ctx, tx, projectID, rule, values[rule]); err != nil {
			return err
		}
	}
	return nil
}

func setLimit(ctx context.Context, tx core.Tx, projectID, rule, value string) error {
	r, err := FindRule(rule)
	if err != nil {
		return &core.SettingError{Setting: rule, Err: err}
	}
	if value == ValueDefault {
		_, err := tx.ExecContext(ctx, `DELETE FROM code_limits WHERE project_id = ? AND rule = ?`, projectID, rule)
		return err
	}
	l, err := ParseLimit(r, value)
	if err != nil {
		return &core.SettingError{Setting: rule, Err: err}
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO code_limits (project_id, rule, value) VALUES (?, ?, ?)
		ON CONFLICT (project_id, rule) DO UPDATE SET value = excluded.value`, projectID, rule, toNull(l))
	return err
}

// AddException lifts the limit of a rule for one file of the project, to a number or "off", for the given
// reason, which must not be empty. An exception for the same file and rule is replaced. It returns the limits
// afterwards.
func AddException(ctx context.Context, s *core.Store, p core.Project, path, rule, value, reason string) (Limits, error) {
	r, err := FindRule(rule)
	if err != nil {
		return Limits{}, err
	}
	if err := CheckPath(r, path); err != nil {
		return Limits{}, err
	}
	l, err := ParseLimit(r, value)
	if err != nil {
		return Limits{}, err
	}
	if reason = strings.TrimSpace(reason); reason == "" {
		return Limits{}, fmt.Errorf("%w: an exception needs a reason", core.ErrInvalid)
	}
	err = s.Write(ctx, func(tx core.Tx) error {
		_, err := tx.ExecContext(ctx, `INSERT INTO code_exceptions (project_id, rule, key, value, reason) VALUES (?, ?, ?, ?, ?)
			ON CONFLICT (project_id, rule, key) DO UPDATE SET value = excluded.value, reason = excluded.reason`,
			p.ID, rule, path, toNull(l), reason)
		return err
	})
	if err != nil {
		return Limits{}, err
	}
	return ReadLimits(ctx, s, p)
}

// RemoveException removes the exception of a file for one rule, or for all rules if rule is empty. It fails
// with core.ErrNotFound where there is none. It returns the limits afterwards.
func RemoveException(ctx context.Context, s *core.Store, p core.Project, path, rule string) (Limits, error) {
	if rule != "" {
		if _, err := FindRule(rule); err != nil {
			return Limits{}, err
		}
	}
	err := s.Write(ctx, func(tx core.Tx) error {
		res, err := tx.ExecContext(ctx, `DELETE FROM code_exceptions WHERE project_id = ? AND key = ? AND (? = '' OR rule = ?)`,
			p.ID, path, rule, rule)
		if err != nil {
			return err
		}
		if n, _ := res.RowsAffected(); n == 0 {
			return fmt.Errorf("%w: no exception for %q%s", core.ErrNotFound, path, map[bool]string{true: " and rule " + rule}[rule != ""])
		}
		return nil
	})
	if err != nil {
		return Limits{}, err
	}
	return ReadLimits(ctx, s, p)
}
