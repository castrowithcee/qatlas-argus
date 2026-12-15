package main

import (
	"os"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/castrowithcee/qatlas-kit/archtest"
)

func rules() []archtest.Rule {
	return []archtest.Rule{
		{
			Name:  "core-knows-no-surface",
			Files: archtest.Files{Under: []string{"internal/core"}, Tests: archtest.WithTests},
			Check: archtest.ForbidImports("internal/cli", "internal/tui", "internal/service", "internal/client", "internal/protocol", "internal/daemon"),
			Hint:  "the core sits below the command line, the terminal interface and the service and knows none of them",
		},
		{
			Name:  "service-knows-no-surface",
			Files: archtest.Files{Under: []string{"internal/service", "internal/client", "internal/protocol", "internal/daemon"}, Tests: archtest.WithTests},
			Check: archtest.ForbidImports("internal/cli", "internal/tui"),
			Hint:  "the service, its client and its protocol depend only on the core, never on the command line or the terminal interface",
		},
		{
			Name:  "cli-does-not-import-tui",
			Files: archtest.Files{Under: []string{"internal/cli"}, Tests: archtest.WithTests},
			Check: archtest.ForbidImports("internal/tui"),
			Hint:  "both surfaces call the core and not each other",
		},
		{
			Name:  "tui-does-not-import-cli",
			Files: archtest.Files{Under: []string{"internal/tui"}, Tests: archtest.WithTests},
			Check: archtest.ForbidImports("internal/cli"),
			Hint:  "both surfaces call the core and not each other",
		},
	}
}

func TestArchitecture(t *testing.T) {
	archtest.Check(t, os.DirFS("."), rules(), nil)
}

// TestRulesCatchForbiddenImports proves that each rule fails on the import it forbids.
func TestRulesCatchForbiddenImports(t *testing.T) {
	const mod = "github.com/castrowithcee/qatlas-argus"
	cases := []struct{ name, from, to, rule string }{
		{"core imports cli", "core", "cli", "core-knows-no-surface"},
		{"core imports tui", "core", "tui", "core-knows-no-surface"},
		{"cli imports tui", "cli", "tui", "cli-does-not-import-tui"},
		{"tui imports cli", "tui", "cli", "tui-does-not-import-cli"},
		{"core imports service", "core", "service", "core-knows-no-surface"},
		{"core imports client", "core", "client", "core-knows-no-surface"},
		{"core imports protocol", "core", "protocol", "core-knows-no-surface"},
		{"service imports cli", "service", "cli", "service-knows-no-surface"},
		{"client imports tui", "client", "tui", "service-knows-no-surface"},
		{"protocol imports cli", "protocol", "cli", "service-knows-no-surface"},
		{"daemon imports cli", "daemon", "cli", "service-knows-no-surface"},
		{"core imports daemon", "core", "daemon", "core-knows-no-surface"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			fsys := fstest.MapFS{"go.mod": {Data: []byte("module " + mod + "\n")}}
			for _, p := range []string{"core", "cli", "tui", "service", "client", "protocol", "daemon"} {
				src := "package " + p + "\n"
				if p == c.from {
					src += "import _ \"" + mod + "/internal/" + c.to + "\"\n"
				}
				fsys["internal/"+p+"/a.go"] = &fstest.MapFile{Data: []byte(src)}
			}
			findings, err := archtest.Find(fsys, rules()...)
			if err != nil {
				t.Fatal(err)
			}
			if len(findings) != 1 || !strings.Contains(findings[0].Rule, c.rule) {
				t.Fatalf("want one finding of %s, got %+v", c.rule, findings)
			}
		})
	}
}
