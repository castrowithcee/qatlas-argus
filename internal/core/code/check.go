package code

import (
	"context"
	"fmt"

	"github.com/castrowithcee/qatlas-argus/internal/core"
)

// Violation is a file whose value for a rule is above its limit.
type Violation struct {
	Path   string
	Rule   string
	Value  int
	Limit  Limit
	Origin Origin
}

// Notice is a hint without a violation: an exception for a path that no longer exists in the project.
type Notice struct {
	Path    string
	Rule    string
	Message string
}

// Result is the outcome of a check: violations in the order of path and rule, and notices.
type Result struct {
	Violations []Violation
	Notices    []Notice
}

type pathRule struct{ path, rule string }

// resolver finds the limit in force for a file and rule.
type resolver struct {
	settings map[string]Setting
	excepts  map[pathRule]Exception
	frozen   map[pathRule]int
}

func newResolver(l Limits) resolver {
	r := resolver{map[string]Setting{}, map[pathRule]Exception{}, map[pathRule]int{}}
	for _, s := range l.Settings {
		r.settings[s.Rule] = s
	}
	for _, e := range l.Exceptions {
		r.excepts[pathRule{e.Path, e.Rule}] = e
	}
	for _, f := range l.Frozen {
		r.frozen[pathRule{f.Path, f.Rule}] = f.Value
	}
	return r
}

// limit applies the precedence exception, frozen entry, project, default. useFrozen false leaves out the
// frozen list.
func (r resolver) limit(path, rule string, useFrozen bool) (Limit, Origin) {
	if e, ok := r.excepts[pathRule{path, rule}]; ok {
		return e.Limit, OriginException
	}
	if v, ok := r.frozen[pathRule{path, rule}]; ok && useFrozen {
		return Limit(v), OriginFrozen
	}
	s := r.settings[rule]
	return s.Limit, s.Origin
}

// Evaluate checks measured files against the limits.
func Evaluate(files []File, l Limits) Result {
	r := newResolver(l)
	var res Result
	present := map[string]bool{}
	for _, f := range files {
		present[f.Path] = true
		for _, rule := range Rules {
			v, ok := rule.Measure(f)
			if !ok {
				continue
			}
			if lim, origin := r.limit(f.Path, rule.Name, true); lim != Off && v > int(lim) {
				res.Violations = append(res.Violations, Violation{f.Path, rule.Name, v, lim, origin})
			}
		}
	}
	for _, e := range l.Exceptions {
		if !present[e.Path] {
			res.Notices = append(res.Notices, Notice{e.Path, e.Rule,
				fmt.Sprintf("the exception for %s no longer matches a file: %s", e.Rule, e.Reason)})
		}
	}
	return res
}

// Check measures the files of the project and checks them against its limits. It only reads.
func Check(ctx context.Context, s *core.Store, p core.Project) (Result, error) {
	l, err := ReadLimits(ctx, s, p)
	if err != nil {
		return Result{}, err
	}
	rep, err := Analyze(ctx, p.Path, "")
	if err != nil {
		return Result{}, err
	}
	return Evaluate(rep.Files, l), nil
}

// Freeze takes every current violation into the frozen list with its value today, and returns the limits
// afterwards. It works only while the list of the project is empty.
func Freeze(ctx context.Context, s *core.Store, p core.Project) (Limits, error) {
	l, err := ReadLimits(ctx, s, p)
	if err != nil {
		return Limits{}, err
	}
	if len(l.Frozen) > 0 {
		return Limits{}, fmt.Errorf("%w: the frozen list is not empty, use lower to lower it", core.ErrInvalid)
	}
	rep, err := Analyze(ctx, p.Path, "")
	if err != nil {
		return Limits{}, err
	}
	err = s.Write(ctx, func(tx core.Tx) error {
		var n int
		if err := tx.QueryRowContext(ctx, `SELECT count(*) FROM code_frozen WHERE project_id = ?`, p.ID).Scan(&n); err != nil {
			return err
		}
		if n > 0 {
			return fmt.Errorf("%w: the frozen list is not empty, use lower to lower it", core.ErrInvalid)
		}
		for _, v := range Evaluate(rep.Files, l).Violations {
			if _, err := tx.ExecContext(ctx, `INSERT INTO code_frozen (project_id, rule, key, value) VALUES (?, ?, ?, ?)`,
				p.ID, v.Rule, v.Path, v.Value); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return Limits{}, err
	}
	return ReadLimits(ctx, s, p)
}

// Lowered counts what Lower changed.
type Lowered struct {
	Lowered, Removed int
}

// Lower sets each frozen value to the current one if that is lower, and removes an entry whose file is now
// within the limit it would have without the entry, or is gone. It never adds an entry and never raises a value.
func Lower(ctx context.Context, s *core.Store, p core.Project) (Limits, Lowered, error) {
	l, err := ReadLimits(ctx, s, p)
	if err != nil {
		return Limits{}, Lowered{}, err
	}
	rep, err := Analyze(ctx, p.Path, "")
	if err != nil {
		return Limits{}, Lowered{}, err
	}
	byPath := map[string]File{}
	for _, f := range rep.Files {
		byPath[f.Path] = f
	}
	r := newResolver(l)
	var out Lowered
	err = s.Write(ctx, func(tx core.Tx) error {
		for _, e := range l.Frozen {
			rule, _ := FindRule(e.Rule)
			f, found := byPath[e.Path]
			var v int
			var ok bool
			if found && rule.Measure != nil {
				v, ok = rule.Measure(f)
			}
			base, _ := r.limit(e.Path, e.Rule, false)
			var err error
			switch {
			case !ok || base == Off || v <= int(base):
				_, err = tx.ExecContext(ctx, `DELETE FROM code_frozen WHERE project_id = ? AND rule = ? AND key = ?`, p.ID, e.Rule, e.Path)
				out.Removed++
			case v < e.Value:
				_, err = tx.ExecContext(ctx, `UPDATE code_frozen SET value = ? WHERE project_id = ? AND rule = ? AND key = ?`, v, p.ID, e.Rule, e.Path)
				out.Lowered++
			}
			if err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return Limits{}, Lowered{}, err
	}
	l, err = ReadLimits(ctx, s, p)
	return l, out, err
}
