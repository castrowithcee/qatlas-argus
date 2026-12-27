package cli

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/spf13/cobra"

	"github.com/castrowithcee/qatlas-kit/output"

	"github.com/castrowithcee/qatlas-argus/internal/core"
)

// watchFlags are the options of `project set` for runs that start on their own.
type watchFlags struct {
	rules                  []string
	branches, tags, recipe string
	interval               int
	cancelRunning          bool
}

const watchHelp = "--watch-branches and --watch-tags set the branches and tags of the remote whose new commits the\n" +
	"service (`qargus serve`) tests on its own, as comma-separated patterns where * matches any characters, for\n" +
	"instance `main,release/*`. --watch-recipe sets the recipe those runs start; watching needs one.\n" +
	"--watch-interval sets the seconds between two queries of the remote (default 60, at least 30). An empty\n" +
	"pattern list (--watch-branches \"\") switches that kind off. Changing a pattern notes the refs that exist then\n" +
	"without a run; only commits that come later start runs. The runs show origin poll. A failed query shows as the\n" +
	"message of the project in `project show` and `test status`.\n\n" +
	"A new commit of a branch makes the service cancel the runs it started for older commits of that branch and the\n" +
	"same recipe that still wait, with the reason superseded. --watch-cancel-running (default off,\n" +
	"--watch-cancel-running=false switches it off again) cancels the running ones too. Runs started with\n" +
	"`test run`, runs for tags and runs from before this behaviour are never cancelled this way.\n\n" +
	"--watch-rule starts different recipes for different branches or tags. Give it once per rule, in the order that\n" +
	"counts: for a branch or tag that matches several rules only the first one starts its recipe. A rule has the\n" +
	"parts branches=, tags=, recipe= and target=, separated by spaces:\n\n" +
	"  --watch-rule 'branches=task/* recipe=test-fast target=main' --watch-rule 'branches=main tags=v* recipe=test'\n\n" +
	"target=<branch> is optional and names a branch of the remote: each new commit of a matching branch is tested\n" +
	"merged with the tip of that branch, as `test run --commit --target` does, which needs Git 2.38 or later. A\n" +
	"commit of the target branch itself and a tag run without a merge. A passed result holds for the state of the\n" +
	"target branch the run names; a later move of that branch starts no new runs.\n\n" +
	"The given rules replace all rules of the project, and an empty one (--watch-rule \"\") removes them all. Another\n" +
	"order or recipe alone does not note the refs again. --watch-branches, --watch-tags and --watch-recipe set the\n" +
	"rule of a project that has at most one and do not go together with --watch-rule; `project show` has their\n" +
	"values only for such a project, and watch_rules, or one line watch_rule for each rule, for every project.\n\n" +
	"The service never asks for a password or a passphrase and does not use your SSH agent, as the agent would give the\n" +
	"tests it starts access to all your keys. To reach a private repository, set up a Git access for its server, also\n" +
	"for a remote over SSH; see `qargus help private-repositories`. Without one, a remote over SSH needs a key without\n" +
	"a passphrase that ssh finds on its own, best a deploy key that can only read this repository, named in\n" +
	"~/.ssh/config or with its full path in core.sshCommand of the project. Or add a remote with the HTTPS address to\n" +
	"the project and name it with --remote; a private repository then needs a credential helper of Git. If your Git\n" +
	"configuration turns HTTPS addresses into SSH (url.<base>.insteadOf), exclude this one in the project:\n" +
	"  git config url.<address>.insteadOf <address>"

func (f *watchFlags) register(cmd *cobra.Command) {
	cmd.Flags().StringArrayVar(&f.rules, "watch-rule", nil, "a rule for automatic runs, repeated in the order that counts, as 'branches=main tags=v* recipe=test' (empty removes all)")
	cmd.Flags().StringVar(&f.branches, "watch-branches", "", "branches whose new commits are tested, comma-separated patterns (empty switches off)")
	cmd.Flags().StringVar(&f.tags, "watch-tags", "", "tags whose new commits are tested, comma-separated patterns (empty switches off)")
	cmd.Flags().StringVar(&f.recipe, "watch-recipe", "", "recipe the automatic runs start")
	cmd.Flags().BoolVar(&f.cancelRunning, "watch-cancel-running", false, "also cancel the running older runs of a branch when a new commit starts a run (default off)")
	cmd.Flags().IntVar(&f.interval, "watch-interval", core.DefaultWatchInterval, "seconds between two queries of the remote (at least 30)")
}

// change is the change the options name, and whether any option was given.
func (f *watchFlags) change(c *cobra.Command) (core.WatchChange, bool, error) {
	var w core.WatchChange
	given := false
	for name, set := range map[string]func() error{
		"watch-rule": func() error {
			rules, err := parseRules(f.rules)
			w.Rules = &rules
			return err
		},
		"watch-branches":       func() error { w.Branches = &f.branches; return nil },
		"watch-tags":           func() error { w.Tags = &f.tags; return nil },
		"watch-recipe":         func() error { w.Recipe = &f.recipe; return nil },
		"watch-interval":       func() error { w.Interval = &f.interval; return nil },
		"watch-cancel-running": func() error { w.CancelRunning = &f.cancelRunning; return nil },
	} {
		if c.Flags().Changed(name) {
			given = true
			if err := set(); err != nil {
				return w, true, err
			}
		}
	}
	return w, given, nil
}

// parseRules reads the values of --watch-rule; a single empty one means no rules.
func parseRules(texts []string) ([]core.WatchRule, error) {
	if len(texts) == 1 && strings.TrimSpace(texts[0]) == "" {
		return nil, nil
	}
	rules := make([]core.WatchRule, len(texts))
	for i, text := range texts {
		seen := map[string]bool{}
		for _, part := range strings.Fields(text) {
			key, value, ok := strings.Cut(part, "=")
			switch {
			case !ok || seen[key]:
				return nil, badRule(text)
			case key == "branches":
				rules[i].Branches = core.SplitPatterns(value)
			case key == "tags":
				rules[i].Tags = core.SplitPatterns(value)
			case key == "recipe":
				rules[i].Recipe = value
			case key == "target":
				rules[i].Target = value
			default:
				return nil, badRule(text)
			}
			seen[key] = true
		}
	}
	return rules, nil
}

func badRule(text string) error {
	return fmt.Errorf("%w: %q is not a rule: give each of branches=, tags=, recipe= and target= at most once, separated by spaces, and patterns separated by commas only",
		core.ErrInvalid, text)
}

// ruleText is a rule as --watch-rule takes it.
func ruleText(r core.WatchRule) string {
	var parts []string
	if len(r.Branches) > 0 {
		parts = append(parts, "branches="+strings.Join(r.Branches, ","))
	}
	if len(r.Tags) > 0 {
		parts = append(parts, "tags="+strings.Join(r.Tags, ","))
	}
	parts = append(parts, "recipe="+r.Recipe)
	if r.Target != "" {
		parts = append(parts, "target="+r.Target)
	}
	return strings.Join(parts, " ")
}

// ruleFields are the rules in their order: a list where the format can nest, else one field per rule.
func ruleFields(rules []core.WatchRule, f output.Format) []output.Field {
	var list []any
	var lines []output.Field
	for _, r := range rules {
		rule := map[string]any{"branches": r.Branches, "tags": r.Tags, "recipe": r.Recipe}
		if r.Target != "" {
			rule["target"] = r.Target
		}
		list = append(list, rule)
		lines = append(lines, output.Field{Name: "watch_rule", Value: ruleText(r)})
	}
	if f == output.FormatJSON || f == output.FormatTOON {
		return []output.Field{{Name: "watch_rules", Value: list}}
	}
	return lines
}

// watchFields are the settings the change named, as stored.
func watchFields(c core.WatchChange, p core.Project, format output.Format) []output.Field {
	var f []output.Field
	r, _ := p.Watch.Single()
	if c.Rules != nil {
		f = ruleFields(p.Watch.Rules, format)
	}
	if c.Branches != nil {
		f = append(f, output.Field{Name: "watch_branches", Value: strings.Join(r.Branches, ",")})
	}
	if c.Tags != nil {
		f = append(f, output.Field{Name: "watch_tags", Value: strings.Join(r.Tags, ",")})
	}
	if c.Recipe != nil {
		f = append(f, output.Field{Name: "watch_recipe", Value: r.Recipe})
	}
	if c.Interval != nil {
		f = append(f, output.Field{Name: "watch_interval", Value: int64(p.Watch.Interval)})
	}
	if c.CancelRunning != nil {
		f = append(f, output.Field{Name: "watch_cancel_running", Value: p.Watch.CancelRunning})
	}
	return f
}

// showWatch are the settings of every project in `project show`. Branches, tags and recipe have a field of their
// own only where they are those of the one rule.
func showWatch(p core.Project, format output.Format) []output.Field {
	var f []output.Field
	if r, ok := p.Watch.Single(); ok {
		f = []output.Field{
			{Name: "watch_branches", Value: strings.Join(r.Branches, ",")},
			{Name: "watch_tags", Value: strings.Join(r.Tags, ",")},
			{Name: "watch_recipe", Value: r.Recipe},
		}
	}
	return append(append(f, ruleFields(p.Watch.Rules, format)...),
		output.Field{Name: "watch_interval", Value: int64(p.Watch.Interval)},
		output.Field{Name: "watch_cancel_running", Value: p.Watch.CancelRunning},
		output.Field{Name: "watch_error", Value: p.Watch.Error})
}

// watchSummary is the settings in one cell: the patterns and the recipe of each rule and the interval; empty when
// not watched.
func watchSummary(w core.Watch) string {
	if !w.On() {
		return ""
	}
	rules := make([]string, len(w.Rules))
	for i, r := range w.Rules {
		var parts []string
		for _, b := range r.Branches {
			parts = append(parts, "branch:"+b)
		}
		for _, t := range r.Tags {
			parts = append(parts, "tag:"+t)
		}
		rules[i] = strings.Join(parts, ",") + " -> " + r.Recipe
		if r.Target != "" {
			rules[i] += " merged with " + r.Target
		}
	}
	return strings.Join(rules, "; ") + " every " + strconv.Itoa(w.Interval) + "s"
}
