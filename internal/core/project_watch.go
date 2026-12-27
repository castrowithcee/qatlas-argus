package core

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strings"
)

// DefaultWatchInterval is the seconds between two queries of a watched remote unless the project sets another.
const DefaultWatchInterval = 60

// MinWatchInterval is the least interval, so that the code platform does not slow the queries down.
const MinWatchInterval = 30

// Watch is what a project has set for runs that start on their own when a branch or tag of its remote gets a
// new commit.
type Watch struct {
	// Rules say what runs for which branch or tag; the first one that matches counts, and none means off.
	Rules []WatchRule
	// Interval is the seconds between two queries of the remote.
	Interval int
	// Error is the message of the last failed query; empty after a successful one.
	Error string
	// CancelRunning makes a new automatic run for a branch cancel the running older ones of that branch and
	// recipe too; the waiting ones are always cancelled.
	CancelRunning bool
}

// WatchRule starts a recipe for the new commits of the branches and tags that match one of its patterns.
type WatchRule struct {
	// Branches and Tags are globs where "*" stands for any characters. The only rule of a project may have no
	// pattern: then it matches nothing and only keeps its recipe.
	Branches, Tags []string
	Recipe         string
	// Target is the branch of the remote each commit is merged with before its test, see TargetFor; empty tests the
	// commit alone.
	Target string
}

func (r WatchRule) patterns() int { return len(r.Branches) + len(r.Tags) }

// Empty reports whether the rule says nothing at all.
func (r WatchRule) Empty() bool { return r.patterns() == 0 && r.Recipe == "" && r.Target == "" }

// TargetFor is the target branch for the commit of the full ref name: empty for a tag and for the target branch
// itself, which run without a merge.
func (r WatchRule) TargetFor(ref string) string {
	if !strings.HasPrefix(ref, "refs/heads/") || ref == "refs/heads/"+r.Target {
		return ""
	}
	return r.Target
}

// On reports whether the project is watched.
func (w Watch) On() bool {
	return slices.ContainsFunc(w.Rules, func(r WatchRule) bool { return r.patterns() > 0 && r.Recipe != "" })
}

// Single is the rule of a project with at most one, which the changes Branches, Tags and Recipe are about; ok is
// false for a project with several.
func (w Watch) Single() (r WatchRule, ok bool) {
	if len(w.Rules) == 1 {
		r = w.Rules[0]
	}
	return r, len(w.Rules) <= 1
}

// WatchChange names the settings to change; a nil field stays as it is. Rules replaces all rules. Branches, Tags
// and Recipe change the rule of a project that has at most one, where an empty pattern list switches that kind
// off; they do not go together with Rules.
type WatchChange struct {
	Rules                  *[]WatchRule
	Branches, Tags, Recipe *string
	Interval               *int
	CancelRunning          *bool
}

// The refusals of a rule that lacks a part, and of a change of the one rule where there are several. Their texts
// name the options of the command line; another surface words them anew.
var (
	ErrWatchRecipe  = fmt.Errorf("%w: watching needs a recipe (--watch-recipe, or recipe= in --watch-rule)", ErrInvalid)
	ErrWatchPattern = fmt.Errorf("%w: each of several rules needs a pattern (branches= or tags= in --watch-rule)", ErrInvalid)
	ErrWatchSeveral = fmt.Errorf("%w: the project has several rules for automatic runs; give all of them with --watch-rule", ErrInvalid)
)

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

// rules returns the rules with the change made, before they are checked, and whether the refs have to be noted
// again: when the change names a pattern, or with Rules when the patterns as a whole are others than before.
func (w Watch) rules(c WatchChange) ([]WatchRule, bool, error) {
	one := c.Branches != nil || c.Tags != nil || c.Recipe != nil
	switch {
	case c.Rules != nil && one:
		return nil, false, fmt.Errorf("%w: --watch-rule does not go together with --watch-branches, --watch-tags and --watch-recipe", ErrInvalid)
	case c.Rules != nil:
		return *c.Rules, !slices.Equal(patternSet(w.Rules), patternSet(*c.Rules)), nil
	case !one:
		return w.Rules, false, nil
	}
	r, ok := w.Single()
	if !ok {
		return nil, false, ErrWatchSeveral
	}
	if c.Branches != nil {
		r.Branches = SplitPatterns(*c.Branches)
	}
	if c.Tags != nil {
		r.Tags = SplitPatterns(*c.Tags)
	}
	if c.Recipe != nil {
		r.Recipe = strings.TrimSpace(*c.Recipe)
	}
	if r.patterns() == 0 && r.Recipe == "" { // a target alone is nothing these changes could remove
		return nil, true, nil
	}
	return []WatchRule{r}, c.Branches != nil || c.Tags != nil, nil
}

// patternSet is every pattern of the rules once, whatever their order.
func patternSet(rules []WatchRule) []string {
	var out []string
	for _, r := range rules {
		for _, b := range r.Branches {
			out = append(out, "branch "+b)
		}
		for _, t := range r.Tags {
			out = append(out, "tag "+t)
		}
	}
	slices.Sort(out)
	return slices.Compact(out)
}

// check refuses a rule that cannot work; several says that the project has more than this one.
func (r WatchRule) check(several bool) error {
	if r.Recipe != "" {
		if err := checkWatchRecipe(r.Recipe); err != nil {
			return refuse(SettingWatchRecipe, err)
		}
	}
	if err := checkPatterns("branch", r.Branches); err != nil {
		return refuse(SettingWatchBranches, err)
	}
	if err := checkPatterns("tag", r.Tags); err != nil {
		return refuse(SettingWatchTags, err)
	}
	if r.Target != "" {
		if err := checkBranchName(r.Target); err != nil {
			return refuse(SettingWatchTarget, err)
		}
	}
	if r.Recipe == "" {
		return refuse(SettingWatchRecipe, ErrWatchRecipe)
	}
	if several && r.patterns() == 0 {
		return refuse(SettingWatchBranches, ErrWatchPattern)
	}
	return nil
}

// apply returns the settings with the change made and whether the refs have to be noted again.
func (w Watch) apply(c WatchChange) (Watch, bool, error) {
	rules, reseed, err := w.rules(c)
	if err != nil {
		return w, false, err
	}
	for i, r := range rules {
		if err := r.check(len(rules) > 1); err != nil {
			var refused *SettingError
			if errors.As(err, &refused) {
				refused.Rule = i
			}
			return w, false, err
		}
	}
	w.Rules = rules
	if c.Interval != nil {
		if *c.Interval < MinWatchInterval {
			return w, false, refuse(SettingWatchInterval, fmt.Errorf("%w: the interval must be at least %d seconds", ErrInvalid, MinWatchInterval))
		}
		w.Interval = *c.Interval
	}
	if c.CancelRunning != nil {
		w.CancelRunning = *c.CancelRunning
	}
	return w, reseed, nil
}

// storedRule is a rule as the database keeps it.
type storedRule struct {
	Branches string `json:"branches"`
	Tags     string `json:"tags"`
	Recipe   string `json:"recipe"`
	Target   string `json:"target,omitempty"`
}

func encodeRules(rules []WatchRule) (string, error) {
	stored := make([]storedRule, len(rules))
	for i, r := range rules {
		stored[i] = storedRule{strings.Join(r.Branches, ","), strings.Join(r.Tags, ","), r.Recipe, r.Target}
	}
	b, err := json.Marshal(stored)
	return string(b), err
}

func decodeRules(text string) ([]WatchRule, error) {
	var stored []storedRule
	if err := json.Unmarshal([]byte(text), &stored); err != nil {
		return nil, fmt.Errorf("the stored rules for automatic runs: %w", err)
	}
	var rules []WatchRule
	for _, r := range stored {
		rules = append(rules, WatchRule{SplitPatterns(r.Branches), SplitPatterns(r.Tags), r.Recipe, r.Target})
	}
	return rules, nil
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
	rules, err := encodeRules(w.Rules)
	if err != nil {
		return err
	}
	if _, err = tx.ExecContext(ctx, `UPDATE projects SET watch_rules = ?,
		watch_interval = ?, watch_cancel_running = ?, watch_error = CASE WHEN ? THEN '' ELSE watch_error END,
		watch_seeded = CASE WHEN ? THEN 0 ELSE watch_seeded END WHERE id = ?`,
		rules, w.Interval, w.CancelRunning, reseed, reseed, p.ID); err != nil {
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

// RuleFor is the first rule with a pattern that matches the full ref name ("refs/heads/..." or "refs/tags/...").
func (w Watch) RuleFor(ref string) (WatchRule, bool) {
	i := slices.IndexFunc(w.Rules, func(r WatchRule) bool { return r.matches(ref) })
	if i < 0 {
		return WatchRule{}, false
	}
	return w.Rules[i], true
}

func (r WatchRule) matches(ref string) bool {
	list, short := r.Branches, strings.TrimPrefix(ref, "refs/heads/")
	if strings.HasPrefix(ref, "refs/tags/") {
		list, short = r.Tags, strings.TrimPrefix(ref, "refs/tags/")
	} else if short == ref {
		return false
	}
	for _, pat := range list {
		if globMatch(pat, short) {
			return true
		}
	}
	return false
}

// globMatch reports whether name matches the pattern, where "*" stands for any characters.
func globMatch(pattern, name string) bool {
	ok, _ := regexp.MatchString("^"+strings.ReplaceAll(regexp.QuoteMeta(pattern), `\*`, `.*`)+"$", name)
	return ok
}
