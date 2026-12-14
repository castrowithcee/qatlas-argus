package cli

import (
	"fmt"
	"strings"

	"github.com/spf13/cobra"

	"github.com/castrowithcee/qatlas-kit/cobracli"
	"github.com/castrowithcee/qatlas-kit/output"

	"github.com/castrowithcee/qatlas-argus/internal/core"
	"github.com/castrowithcee/qatlas-argus/internal/core/code"
)

const ruleHelp = "lines-code (500), lines-test (1000) and lines-markdown (300) are on by default; lines-other, comment-ratio\n" +
	"and comment-block are off. lines-code counts the lines of a source file of a programming language that is no test\n" +
	"file: every language with comment detection except Markdown, so YAML, TOML, HTML, CSS, SCSS, SQL, Dockerfile and\n" +
	"Makefile count, and text, JSON and other files do not. lines-test counts the lines of a test file, lines-markdown\n" +
	"of a Markdown file and lines-other of every other file. comment-ratio is the highest comment share of a file in\n" +
	"percent, comment-block the lines of its longest comment block. func-lines (60) and func-complexity (15) are on by\n" +
	"by default and check each Go function: its lines from the declaration to its end, and its complexity counted\n" +
	"like gocyclo. They are limited per function, so an exception or a frozen entry is named <path>:<function>, such\n" +
	"as src/a.go:Parse, and a method Type.Method, such as src/a.go:Server.Run."

func newCodeLimits(program *cobracli.Program) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "limits",
		Short: "Show and change the limits, exceptions and frozen list of the code check",
		Long: "The code check compares each file with a limit per rule. Argus ships default limits; each project may change\n" +
			"or switch off a rule, give single files an exception with a reason, and freeze the current overruns. The\n" +
			"settings live in the database of qargus, never in the project. For a file and rule the first that exists\n" +
			"wins: exception, frozen entry, value of the project, default.\n\n" + ruleHelp,
	}
	cmd.AddCommand(newLimitsShow(program), newLimitsSet(program), newLimitsExcept(program), newLimitsUnexcept(program),
		newLimitsFreeze(program), newLimitsLower(program))
	return cmd
}

// limitsResult lists the rules in force, the exceptions and the frozen entries.
func limitsResult(l code.Limits) output.Collection {
	var rows []output.Row
	for _, s := range l.Settings {
		rows = append(rows, output.Row{"kind": "rule", "rule": s.Rule, "limit": s.Limit.String(), "origin": string(s.Origin)})
	}
	for _, e := range l.Exceptions {
		rows = append(rows, output.Row{"kind": "exception", "rule": e.Rule, "path": e.Path, "limit": e.Limit.String(),
			"origin": string(code.OriginException), "reason": e.Reason})
	}
	for _, f := range l.Frozen {
		rows = append(rows, output.Row{"kind": "frozen", "rule": f.Rule, "path": f.Path, "limit": fmt.Sprint(f.Value),
			"origin": string(code.OriginFrozen)})
	}
	return output.Collection{Columns: []string{"kind", "rule", "path", "limit", "origin", "reason"}, Rows: rows}
}

// limitsAction runs a change on the project named by the first argument and shows the limits afterwards.
func limitsAction(program *cobracli.Program, c *cobra.Command, name string,
	act func(s *core.Store, p core.Project) (code.Limits, error)) error {
	return withStore(func(s *core.Store) error {
		p, err := s.FindProject(c.Context(), name)
		if err != nil {
			return failure(err)
		}
		l, err := act(s, p)
		if err != nil {
			return failure(err)
		}
		return output.Encode(c.OutOrStdout(), program.Format(), limitsResult(l))
	})
}

// ruleFlags adds one flag per rule; each takes a value, or none if boolean.
func ruleFlags(cmd *cobra.Command, usage string, boolean bool) (values map[string]*string, set map[string]*bool) {
	values, set = map[string]*string{}, map[string]*bool{}
	for _, r := range code.Rules {
		if boolean {
			set[r.Name] = cmd.Flags().Bool(r.Name, false, usage+" "+r.Name)
		} else {
			values[r.Name] = cmd.Flags().String(r.Name, "", usage+" "+r.Name)
		}
	}
	return values, set
}

func changedRules(c *cobra.Command) []string {
	var names []string
	for _, n := range code.RuleNames {
		if c.Flags().Changed(n) {
			names = append(names, n)
		}
	}
	return names
}

func newLimitsShow(program *cobracli.Program) *cobra.Command {
	return &cobra.Command{
		Use:   "show <project>",
		Short: "Show the limits in force, the exceptions and the frozen list",
		Long: "Show one row per rule with its limit and where it comes from (default or project), one row per exception\n" +
			"with its reason and one row per frozen entry. The kind column tells them apart; a limit is a number or off.",
		Args: cobra.ExactArgs(1),
		RunE: func(c *cobra.Command, args []string) error {
			return limitsAction(program, c, args[0], func(s *core.Store, p core.Project) (code.Limits, error) {
				return code.ReadLimits(c.Context(), s, p)
			})
		},
	}
}

func newLimitsSet(program *cobracli.Program) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "set <project> --<rule> <value>|default|off",
		Short: "Change the limit of rules for a project",
		Long: "Change the limit of the given rules and show the limits afterwards. A value is a whole number, off to\n" +
			"switch the rule off, or default to put the default back. All changes are made together, or none if a value\n" +
			"is invalid.\n\n" + ruleHelp,
		Args: cobra.ExactArgs(1),
	}
	values, _ := ruleFlags(cmd, "limit of the rule, a number, default or off:", false)
	cmd.RunE = func(c *cobra.Command, args []string) error {
		names := changedRules(c)
		if len(names) == 0 {
			return failure(fmt.Errorf("%w: give at least one of --%s", core.ErrInvalid, strings.Join(code.RuleNames, ", --")))
		}
		for _, n := range names {
			if err := checkLimitValue(n, *values[n], true); err != nil {
				return failure(err)
			}
		}
		return limitsAction(program, c, args[0], func(s *core.Store, p core.Project) (l code.Limits, err error) {
			for _, n := range names {
				if l, err = code.SetLimit(c.Context(), s, p, n, *values[n]); err != nil {
					return l, err
				}
			}
			return l, nil
		})
	}
	return cmd
}

func checkLimitValue(rule, value string, allowDefault bool) error {
	r, err := code.FindRule(rule)
	if err == nil && !(allowDefault && value == code.ValueDefault) {
		_, err = code.ParseLimit(r, value)
	}
	return err
}

func newLimitsExcept(program *cobracli.Program) *cobra.Command {
	var reason string
	cmd := &cobra.Command{
		Use:   "except <project> <path> --<rule> <value>|off --reason <text>",
		Short: "Give one file its own limit for a rule, or switch the rule off for it",
		Long: "Give the file at <path> its own limit for each given rule, a whole number or off, and show the limits\n" +
			"afterwards. The path is relative to the project and written with /; an absolute path and .. are refused. For\n" +
			"func-lines and func-complexity give <path>:<function> instead.\n" +
			"The reason is required. An exception for the same file and rule is replaced, and it beats a frozen entry,\n" +
			"the limit of the project and the default. If the file does not exist any more, `code check` says so.\n\n" + ruleHelp,
		Args: cobra.ExactArgs(2),
	}
	values, _ := ruleFlags(cmd, "own limit of the file, a number or off:", false)
	cmd.Flags().StringVar(&reason, "reason", "", "why the file may be longer (required)")
	_ = cmd.MarkFlagRequired("reason")
	cmd.RunE = func(c *cobra.Command, args []string) error {
		names := changedRules(c)
		if len(names) == 0 {
			return failure(fmt.Errorf("%w: give at least one of --%s", core.ErrInvalid, strings.Join(code.RuleNames, ", --")))
		}
		for _, n := range names {
			if err := checkLimitValue(n, *values[n], false); err != nil {
				return failure(err)
			}
		}
		return limitsAction(program, c, args[0], func(s *core.Store, p core.Project) (l code.Limits, err error) {
			for _, n := range names {
				if l, err = code.AddException(c.Context(), s, p, args[1], n, *values[n], reason); err != nil {
					return l, err
				}
			}
			return l, nil
		})
	}
	return cmd
}

func newLimitsUnexcept(program *cobracli.Program) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "unexcept <project> <path> [--<rule>]",
		Short: "Remove the exceptions of a file",
		Long: "Remove the exception of the file at <path> for each given rule, or all its exceptions without a rule, and\n" +
			"show the limits afterwards. It fails if there is none to remove.",
		Args: cobra.ExactArgs(2),
	}
	ruleFlags(cmd, "remove only the exception for", true)
	cmd.RunE = func(c *cobra.Command, args []string) error {
		names := changedRules(c)
		if len(names) == 0 {
			names = []string{""}
		}
		return limitsAction(program, c, args[0], func(s *core.Store, p core.Project) (l code.Limits, err error) {
			for _, n := range names {
				if l, err = code.RemoveException(c.Context(), s, p, args[1], n); err != nil {
					return l, err
				}
			}
			return l, nil
		})
	}
	return cmd
}

func newLimitsFreeze(program *cobracli.Program) *cobra.Command {
	return &cobra.Command{
		Use:   "freeze <project>",
		Short: "Freeze the current overruns of a project",
		Long: "Take every file that is over its limit into the frozen list with its value today, and show the limits\n" +
			"afterwards. A frozen entry is the limit of exactly this file and rule, so the check passes until the file\n" +
			"grows. It works only while the frozen list of the project is empty; use `code limits lower` after that.",
		Args: cobra.ExactArgs(1),
		RunE: func(c *cobra.Command, args []string) error {
			return limitsAction(program, c, args[0], func(s *core.Store, p core.Project) (code.Limits, error) {
				return code.Freeze(c.Context(), s, p)
			})
		},
	}
}

func newLimitsLower(program *cobracli.Program) *cobra.Command {
	return &cobra.Command{
		Use:   "lower <project>",
		Short: "Lower the frozen list to the current values",
		Long: "Set each frozen value to the current value of its file if that is lower, and remove an entry whose file\n" +
			"or function is within its limit again or no longer exists. It never adds an entry and never raises a value. The\n" +
			"limits afterwards are shown.",
		Args: cobra.ExactArgs(1),
		RunE: func(c *cobra.Command, args []string) error {
			return limitsAction(program, c, args[0], func(s *core.Store, p core.Project) (code.Limits, error) {
				l, _, err := code.Lower(c.Context(), s, p)
				return l, err
			})
		},
	}
}
