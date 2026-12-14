package cli

import (
	"time"

	"github.com/spf13/cobra"

	"github.com/castrowithcee/qatlas-kit/cobracli"
	"github.com/castrowithcee/qatlas-kit/output"

	"github.com/castrowithcee/qatlas-argus/internal/core"
	"github.com/castrowithcee/qatlas-argus/internal/core/code"
)

// totalFields are the sums of a commit in the order every view shows them.
func totalFields(t code.Totals) []output.Field {
	return []output.Field{{Name: "files", Value: t.Files}, {Name: "lines", Value: t.Lines}, {Name: "code", Value: t.Code},
		{Name: "comment", Value: t.Comment}, {Name: "blank", Value: t.Blank}, {Name: "comment_percent", Value: percent(t.Ratio())}}
}

func commitFields(c code.Commit) []output.Field {
	return append([]output.Field{{Name: "commit", Value: c.ID}, {Name: "committed_at", Value: c.CommittedAt.Format(time.RFC3339)},
		{Name: "subject", Value: c.Subject}}, totalFields(c.Total)...)
}

func newCodeRecord(program *cobracli.Program) *cobra.Command {
	return &cobra.Command{
		Use:   "record <project>",
		Short: "Store the numbers of the current commit of a project",
		Long: "Store the numbers that `code show` counts for the current commit, once per commit, and only for a Git\n" +
			"working tree without uncommitted or untracked changes. See `code history` and `code diff`.",
		Args: cobra.ExactArgs(1),
		RunE: func(c *cobra.Command, args []string) error {
			return withStore(func(s *core.Store) error {
				p, err := s.FindProject(c.Context(), args[0])
				if err != nil {
					return failure(err)
				}
				r, err := code.Record(c.Context(), s, p)
				if err != nil {
					return failure(err)
				}
				fields := append([]output.Field{{Name: "recorded", Value: r.New}}, commitFields(r.Commit)...)
				return output.Encode(c.OutOrStdout(), program.Format(), output.Object{Fields: fields})
			})
		},
	}
}

func newCodeHistory(program *cobracli.Program) *cobra.Command {
	var limit int
	cmd := &cobra.Command{
		Use:   "history <project>",
		Short: "Show the recorded numbers of a project, commit by commit",
		Long: "List the commits recorded with `code record`, the newest commit first, with the sums of\n" +
			"files, lines, code, comment and blank lines and the comment share. --limit keeps the first n commits.",
		Args: cobra.ExactArgs(1),
		RunE: func(c *cobra.Command, args []string) error {
			return withStore(func(s *core.Store) error {
				p, err := s.FindProject(c.Context(), args[0])
				if err != nil {
					return failure(err)
				}
				commits, err := code.History(c.Context(), s, p, limit)
				if err != nil {
					return failure(err)
				}
				rows := make([]output.Row, len(commits))
				for i, k := range commits {
					rows[i] = output.Row{}
					for _, f := range commitFields(k) {
						rows[i][f.Name] = f.Value
					}
				}
				return output.Encode(c.OutOrStdout(), program.Format(), output.Collection{Columns: []string{"commit", "committed_at",
					"files", "lines", "code", "comment", "blank", "comment_percent", "subject"}, Rows: rows})
			})
		},
	}
	cmd.Flags().IntVar(&limit, "limit", 0, "show only the newest n commits (0 shows all)")
	return cmd
}

func newCodeDiff(program *cobracli.Program) *cobra.Command {
	return &cobra.Command{
		Use:   "diff <project> <from> <to>",
		Short: "Compare the recorded numbers of two commits file by file",
		Long: "Compare two recorded commits. A commit is its full ID or a unique start of at least four hexadecimal\n" +
			"digits. Each row is a file that is new, removed or changed between <from> and <to>, with the differences\n" +
			"of its lines, code, comment and blank lines and its comment share before and after.",
		Args: cobra.ExactArgs(3),
		RunE: func(c *cobra.Command, args []string) error {
			return withStore(func(s *core.Store) error {
				p, err := s.FindProject(c.Context(), args[0])
				if err != nil {
					return failure(err)
				}
				cmp, err := code.Diff(c.Context(), s, p, args[1], args[2])
				if err != nil {
					return failure(err)
				}
				rows := make([]output.Row, len(cmp.Changes))
				for i, ch := range cmp.Changes {
					d := ch.Delta()
					rows[i] = output.Row{"path": ch.Path, "status": ch.Status, "lines": d.Lines, "code": d.Code,
						"comment": d.Comment, "blank": d.Blank, "comment_percent_from": side(ch.Status != code.StatusNew, ch.From),
						"comment_percent_to": side(ch.Status != code.StatusRemoved, ch.To)}
				}
				return output.Encode(c.OutOrStdout(), program.Format(), output.Collection{Columns: []string{"path", "status", "lines",
					"code", "comment", "blank", "comment_percent_from", "comment_percent_to"}, Rows: rows})
			})
		},
	}
}

// side is the comment share of one side of a change; nil where that side does not exist.
func side(exists bool, f code.File) any {
	if !exists {
		return nil
	}
	return percent(f.Ratio())
}
