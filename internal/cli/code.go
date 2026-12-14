package cli

import (
	"fmt"
	"math"
	"slices"
	"strings"

	"github.com/spf13/cobra"

	"github.com/castrowithcee/qatlas-kit/cobracli"
	"github.com/castrowithcee/qatlas-kit/output"

	"github.com/castrowithcee/qatlas-argus/internal/core"
	"github.com/castrowithcee/qatlas-argus/internal/core/code"
)

const (
	showFiles    = "files"
	showComments = "comments"
	showTotals   = "totals"
	showFuncs    = "functions"
)

// percent is the comment share in percent with one decimal; nil where the share is undefined.
func percent(ratio float64, ok bool) any {
	if !ok {
		return nil
	}
	return math.Round(ratio*1000) / 10
}

func newCodeCommand(program *cobracli.Program) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "code",
		Short: "Show, record and compare lines, comment share and the longest comments of a project",
		Long: "Measure the files of a project: `code show` counts the lines of the current files, `code record` stores\n" +
			"the numbers of the current commit, `code history` lists the recorded commits and `code diff` compares two\n" +
			"of them. `code check` tests the files against limits that `code limits` sets per project. Files are only read.",
	}
	cmd.AddCommand(newCodeShow(program), newCodeRecord(program), newCodeHistory(program), newCodeDiff(program),
		newCodeCheck(program), newCodeLimits(program))
	return cmd
}

// funcLanguagesHelp tells where the function values are exact and where they are not. The list comes from the
// core, so a language that gains a function finder shows up here without a change.
var funcLanguagesHelp = "The values for Go are exact. For " + strings.Join(code.ApproximatedLanguages(), ", ") +
	" they are approximations from a scan of keywords, braces or indentation, which can be off for unusual syntax such as macros;" +
	" an exception for the function or file helps."

func newCodeShow(program *cobracli.Program) *cobra.Command {
	var sortKey, lang, show string
	var limit int
	cmd := &cobra.Command{
		Use:   "show <project>",
		Short: "Show lines, comment share and the longest comments of the files of a project",
		Long: "Count the lines of every file of a project: all lines, code lines, comment lines and blank lines, and the\n" +
			"comment share, which is comment lines among all lines that are not blank. A line with code and a trailing\n" +
			"comment counts as code. Comments are detected for Go, JavaScript, TypeScript, Python (docstrings count as\n" +
			"comments), PHP, Java, Kotlin, C, C++, C#, Rust, Ruby, Swift, shell, SQL, HTML, CSS, SCSS, YAML, TOML,\n" +
			"Dockerfile, Makefile and Markdown; text, JSON and other files get only the lines and the blank lines.\n\n" +
			"A file is marked as a test file (column test) by its name: Go *_test.go; JavaScript and TypeScript *.test.*,\n" +
			"*.spec.* and files below __tests__/; Python test_*.py and *_test.py; PHP *Test.php; Java and Kotlin *Test.*\n" +
			"and *Tests.*; C# *Test.cs and *Tests.cs; Rust files below tests/; Ruby *_spec.rb and *_test.rb; Swift\n" +
			"*Tests.swift; C and C++ *_test.* and test_*.*; shell *.bats and *_test.sh.\n\n" +
			"In a Git working tree the files are the tracked and the not ignored untracked ones; else every file\n" +
			"except .git, node_modules and vendor. Binary files and symbolic links are skipped. Files are only read.\n\n" +
			"--show files (the default) lists the files, --show comments the longest comment blocks of the project\n" +
			"with their lines, --show totals the sums of the project, --show functions the functions of the project,\n" +
			"longest first, with start and end line, lines and complexity (counted like gocyclo: 1 plus each if, for,\n" +
			"range, case other than default, && and ||; a closure counts to its function). " + funcLanguagesHelp + "\n" +
			"Functions are not found in generated Go files; a file that does not parse gets a row with a note instead\n" +
			"and keeps its other numbers. --sort orders the files: path ascending, every\n" +
			"other key (" + strings.Join(code.SortKeys[1:], ", ") + ") descending. --lang keeps one language: " +
			strings.Join(code.Languages, ", ") + ", other. --limit keeps the first n rows.",
		Args: cobra.ExactArgs(1),
		RunE: func(c *cobra.Command, args []string) error {
			if limit < 0 || !slices.Contains([]string{showFiles, showComments, showTotals, showFuncs}, show) {
				return failure(fmt.Errorf("%w: --limit needs 0 or more and --show one of %s, %s, %s, %s", core.ErrInvalid,
					showFiles, showComments, showTotals, showFuncs))
			}
			if err := code.SortFiles(nil, sortKey); err != nil {
				return failure(err)
			}
			return withStore(func(s *core.Store) error {
				p, err := s.FindProject(c.Context(), args[0])
				if err != nil {
					return failure(err)
				}
				r, err := code.Analyze(c.Context(), p.Path, lang)
				if err != nil {
					return failure(err)
				}
				_ = code.SortFiles(r.Files, sortKey)
				return output.Encode(c.OutOrStdout(), program.Format(), codeResult(r, show, limit))
			})
		},
	}
	cmd.Flags().StringVar(&sortKey, "sort", "lines", "order of the files: "+strings.Join(code.SortKeys, ", "))
	cmd.Flags().IntVar(&limit, "limit", 0, "show only the first n rows (0 shows all)")
	cmd.Flags().StringVar(&lang, "lang", "", "only files of one language: "+strings.Join(code.Languages, ", ")+", other")
	cmd.Flags().StringVar(&show, "show", showFiles, "what to show: files, comments, totals or functions")
	return cmd
}

// codeResult turns a report into the rows of one view.
func codeResult(r code.Report, show string, limit int) output.Result {
	switch show {
	case showTotals:
		t := r.Total
		return output.Object{Fields: []output.Field{
			{Name: "files", Value: t.Files}, {Name: "lines", Value: t.Lines}, {Name: "code", Value: t.Code},
			{Name: "comment", Value: t.Comment}, {Name: "blank", Value: t.Blank}, {Name: "comment_percent", Value: percent(t.Ratio())},
		}}
	case showFuncs:
		return funcsResult(r, limit)
	case showComments:
		blocks := r.Longest
		if limit > 0 && len(blocks) > limit {
			blocks = blocks[:limit]
		}
		rows := make([]output.Row, len(blocks))
		for i, b := range blocks {
			rows[i] = output.Row{"path": b.Path, "start": b.Start, "end": b.End, "lines": b.Lines(), "text": b.Preview}
		}
		return output.Collection{Columns: []string{"path", "start", "end", "lines", "text"}, Rows: rows}
	}
	files := r.Files
	if limit > 0 && len(files) > limit {
		files = files[:limit]
	}
	rows := make([]output.Row, len(files))
	for i, f := range files {
		longest := 0
		if len(f.Blocks) > 0 {
			longest = f.Blocks[0].Lines()
		}
		rows[i] = output.Row{"path": f.Path, "language": f.Language, "test": f.Test, "lines": f.Lines, "code": f.Code, "comment": f.Comment,
			"blank": f.Blank, "comment_percent": percent(f.Ratio()), "longest_comment": longest}
	}
	return output.Collection{Columns: []string{"path", "language", "test", "lines", "code", "comment", "blank", "comment_percent",
		"longest_comment"}, Rows: rows}
}

// funcsResult lists the longest functions of the project, then the files whose functions could not be measured.
func funcsResult(r code.Report, limit int) output.Collection {
	fs := r.LongestFuncs
	if limit > 0 && len(fs) > limit {
		fs = fs[:limit]
	}
	rows := make([]output.Row, 0, len(fs))
	for _, f := range fs {
		rows = append(rows, output.Row{"path": f.Path, "function": f.Name, "start": f.Start, "end": f.End, "lines": f.Lines(),
			"complexity": f.Complexity})
	}
	for _, f := range r.Files {
		if f.FuncErr != "" {
			rows = append(rows, output.Row{"path": f.Path, "note": "the functions are not measured: " + f.FuncErr})
		}
	}
	return output.Collection{Columns: []string{"path", "function", "start", "end", "lines", "complexity", "note"}, Rows: rows}
}
