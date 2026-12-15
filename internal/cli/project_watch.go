package cli

import (
	"strconv"
	"strings"

	"github.com/spf13/cobra"

	"github.com/castrowithcee/qatlas-kit/output"

	"github.com/castrowithcee/qatlas-argus/internal/core"
)

// watchFlags are the options of `project set` for runs that start on their own.
type watchFlags struct {
	branches, tags, recipe string
	interval               int
}

const watchHelp = "--watch-branches and --watch-tags set the branches and tags of the remote whose new commits the\n" +
	"service (`qargus serve`) tests on its own, as comma-separated patterns where * matches any characters, for\n" +
	"instance `main,release/*`. --watch-recipe sets the recipe those runs start; watching needs one.\n" +
	"--watch-interval sets the seconds between two queries of the remote (default 60, at least 30). An empty\n" +
	"pattern list (--watch-branches \"\") switches that kind off. Changing a pattern notes the refs that exist then\n" +
	"without a run; only commits that come later start runs. The runs show origin poll. A failed query shows as the\n" +
	"message of the project in `project show` and `test status`.\n\n" +
	"The service never asks for a password or a passphrase and does not use your SSH agent, as the agent would give the\n" +
	"tests it starts access to all your keys. A remote over SSH needs a key without a passphrase that ssh finds on its\n" +
	"own, best a deploy key that can only read this repository, named in ~/.ssh/config or with its full path in\n" +
	"core.sshCommand of the project. Without one, add a remote with the HTTPS address to the project and name it with\n" +
	"--remote; a private repository then needs a credential helper of Git. If your Git configuration turns HTTPS\n" +
	"addresses into SSH (url.<base>.insteadOf), exclude this one in the project:\n" +
	"  git config url.<address>.insteadOf <address>"

func (f *watchFlags) register(cmd *cobra.Command) {
	cmd.Flags().StringVar(&f.branches, "watch-branches", "", "branches whose new commits are tested, comma-separated patterns (empty switches off)")
	cmd.Flags().StringVar(&f.tags, "watch-tags", "", "tags whose new commits are tested, comma-separated patterns (empty switches off)")
	cmd.Flags().StringVar(&f.recipe, "watch-recipe", "", "recipe the automatic runs start")
	cmd.Flags().IntVar(&f.interval, "watch-interval", core.DefaultWatchInterval, "seconds between two queries of the remote (at least 30)")
}

// given reports whether any option was given.
func (f *watchFlags) given(c *cobra.Command) bool {
	_, given := f.change(c)
	return given
}

// change is the change the options name, and whether any option was given.
func (f *watchFlags) change(c *cobra.Command) (core.WatchChange, bool) {
	var w core.WatchChange
	given := false
	for name, set := range map[string]func(){
		"watch-branches": func() { w.Branches = &f.branches },
		"watch-tags":     func() { w.Tags = &f.tags },
		"watch-recipe":   func() { w.Recipe = &f.recipe },
		"watch-interval": func() { w.Interval = &f.interval },
	} {
		if c.Flags().Changed(name) {
			set()
			given = true
		}
	}
	return w, given
}

// fields are the settings the change named, as stored.
func watchFields(c core.WatchChange, p core.Project) []output.Field {
	var f []output.Field
	if c.Branches != nil {
		f = append(f, output.Field{Name: "watch_branches", Value: strings.Join(p.Watch.Branches, ",")})
	}
	if c.Tags != nil {
		f = append(f, output.Field{Name: "watch_tags", Value: strings.Join(p.Watch.Tags, ",")})
	}
	if c.Recipe != nil {
		f = append(f, output.Field{Name: "watch_recipe", Value: p.Watch.Recipe})
	}
	if c.Interval != nil {
		f = append(f, output.Field{Name: "watch_interval", Value: int64(p.Watch.Interval)})
	}
	return f
}

// showWatch are the settings of every project in `project show`.
func showWatch(p core.Project) []output.Field {
	return []output.Field{
		{Name: "watch_branches", Value: strings.Join(p.Watch.Branches, ",")},
		{Name: "watch_tags", Value: strings.Join(p.Watch.Tags, ",")},
		{Name: "watch_recipe", Value: p.Watch.Recipe},
		{Name: "watch_interval", Value: int64(p.Watch.Interval)},
		{Name: "watch_error", Value: p.Watch.Error},
	}
}

// watchSummary is the settings in one cell: the patterns, the recipe and the interval; empty when not watched.
func watchSummary(w core.Watch) string {
	if !w.On() {
		return ""
	}
	var parts []string
	for _, b := range w.Branches {
		parts = append(parts, "branch:"+b)
	}
	for _, t := range w.Tags {
		parts = append(parts, "tag:"+t)
	}
	return strings.Join(parts, ",") + " -> " + w.Recipe + " every " + strconv.Itoa(w.Interval) + "s"
}
