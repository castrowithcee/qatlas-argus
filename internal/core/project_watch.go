package core

import (
	"context"
	"fmt"
	"regexp"
	"strings"
)

// DefaultWatchInterval is the seconds between two queries of a watched remote unless the project sets another.
const DefaultWatchInterval = 60

// MinWatchInterval is the least interval, so that the code platform does not slow the queries down.
const MinWatchInterval = 30

// Watch is what a project has set for runs that start on their own when a branch or tag of its remote gets a
// new commit.
type Watch struct {
	// Branches and Tags are globs where "*" stands for any characters; no pattern at all means off.
	Branches, Tags []string
	// Recipe is the recipe the automatic runs start.
	Recipe string
	// Interval is the seconds between two queries of the remote.
	Interval int
	// Error is the message of the last failed query; empty after a successful one.
	Error string
}

// On reports whether the project is watched.
func (w Watch) On() bool { return len(w.Branches)+len(w.Tags) > 0 && w.Recipe != "" }

// WatchChange names the settings to change; a nil field stays as it is, an empty pattern list switches that
// kind off.
type WatchChange struct {
	Branches, Tags, Recipe *string
	Interval               *int
}

// ErrWatchRecipe is wrapped by the refusal of patterns without a recipe. Its text names the option of the command
// line; another surface words it anew.
var ErrWatchRecipe = fmt.Errorf("%w: watching needs a recipe (--watch-recipe)", ErrInvalid)

var watchRecipe = regexp.MustCompile(`^[A-Za-z0-9_][A-Za-z0-9_.-]*$`)

var watchPattern = regexp.MustCompile(`^[A-Za-z0-9._/*+@-]+$`)

// SplitPatterns reads a comma-separated list; empty entries are dropped.
func SplitPatterns(list string) []string {
	var out []string
	for _, part := range strings.Split(list, ",") {
		if part = strings.TrimSpace(part); part != "" {
			out = append(out, part)
		}
	}
	return out
}

func checkPatterns(kind string, list []string) error {
	for _, pat := range list {
		if !watchPattern.MatchString(pat) || strings.HasPrefix(pat, "-") || strings.Contains(pat, "..") {
			return fmt.Errorf("%w: %q is not a usable %s pattern: use letters, digits, . _ / + @ - and * as a wildcard",
				ErrInvalid, pat, kind)
		}
	}
	return nil
}

// checkWatchRecipe accepts what a recipe of just or make is called; whether the project has it is only known
// when a run starts, in the checkout of that run.
func checkWatchRecipe(name string) error {
	if !watchRecipe.MatchString(name) {
		return fmt.Errorf("%w: %q is not a usable recipe name", ErrInvalid, name)
	}
	return nil
}

// apply returns the settings with the change made and whether the change touched the patterns.
func (w Watch) apply(c WatchChange) (Watch, bool, error) {
	reseed := false
	if c.Branches != nil {
		reseed = true
		w.Branches = SplitPatterns(*c.Branches)
	}
	if c.Tags != nil {
		reseed = true
		w.Tags = SplitPatterns(*c.Tags)
	}
	if c.Recipe != nil {
		if w.Recipe = strings.TrimSpace(*c.Recipe); w.Recipe != "" {
			if err := checkWatchRecipe(w.Recipe); err != nil {
				return w, false, refuse(SettingWatchRecipe, err)
			}
		}
	}
	if c.Interval != nil {
		if *c.Interval < MinWatchInterval {
			return w, false, refuse(SettingWatchInterval, fmt.Errorf("%w: the interval must be at least %d seconds", ErrInvalid, MinWatchInterval))
		}
		w.Interval = *c.Interval
	}
	if err := checkPatterns("branch", w.Branches); err != nil {
		return w, false, refuse(SettingWatchBranches, err)
	}
	if err := checkPatterns("tag", w.Tags); err != nil {
		return w, false, refuse(SettingWatchTags, err)
	}
	if len(w.Branches)+len(w.Tags) > 0 && w.Recipe == "" {
		return w, false, refuse(SettingWatchRecipe, ErrWatchRecipe)
	}
	return w, reseed, nil
}

// SetWatch changes the settings for automatic runs. Changing the patterns makes the next query note the refs
// again without a run, so that a new pattern never starts runs for commits that already exist.
func (s *Store) SetWatch(ctx context.Context, name string, c WatchChange) (Project, error) {
	return s.changeNamed(ctx, name, func(tx Tx, p *Project) error { return p.setWatch(ctx, tx, c) })
}

func (p *Project) setWatch(ctx context.Context, tx Tx, c WatchChange) error {
	w, reseed, err := p.Watch.apply(c)
	if err != nil {
		return err
	}
	if _, err = tx.ExecContext(ctx, `UPDATE projects SET watch_branches = ?, watch_tags = ?, watch_recipe = ?,
		watch_interval = ?, watch_error = CASE WHEN ? THEN '' ELSE watch_error END,
		watch_seeded = CASE WHEN ? THEN 0 ELSE watch_seeded END WHERE id = ?`,
		strings.Join(w.Branches, ","), strings.Join(w.Tags, ","), w.Recipe, w.Interval, reseed, reseed, p.ID); err != nil {
		return err
	}
	if reseed {
		if _, err = tx.ExecContext(ctx, `DELETE FROM watch_seen WHERE project_id = ?`, p.ID); err != nil {
			return err
		}
		w.Error = ""
	}
	p.Watch = w
	return nil
}

// WatchesRef reports whether the full ref name ("refs/heads/..." or "refs/tags/...") matches a pattern.
func (w Watch) WatchesRef(ref string) bool {
	list, short := w.Branches, strings.TrimPrefix(ref, "refs/heads/")
	if strings.HasPrefix(ref, "refs/tags/") {
		list, short = w.Tags, strings.TrimPrefix(ref, "refs/tags/")
	} else if short == ref {
		return false
	}
	for _, pat := range list {
		re := "^" + strings.ReplaceAll(regexp.QuoteMeta(pat), `\*`, `.*`) + "$"
		if ok, _ := regexp.MatchString(re, short); ok {
			return true
		}
	}
	return false
}
