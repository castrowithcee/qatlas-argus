// Package results reads the outcome of a test run from the formats projects commonly write: JUnit XML files
// and the output of `go test -json`. Both are data of the project and not trusted: every read is bounded, and
// names are cleaned of control characters.
package results

import (
	"errors"
	"strings"
	"unicode"
	"unicode/utf8"
)

// The bounds of one read.
const (
	// MaxFileSize is the largest JUnit file or log part that is read.
	MaxFileSize = 16 << 20
	// MaxFiles is how many JUnit files one run reads.
	MaxFiles = 200
	// MaxTests is how many test cases one run counts; the rest is ignored.
	MaxTests = 200000
	// MaxFailures is how many failures keep their name.
	MaxFailures = 100
	// maxName is the longest name kept, in characters.
	maxName = 200
)

// Format names where a result was read from.
const (
	FormatJUnit  = "junit"
	FormatGoJSON = "gotest"
)

// Failure is a test that failed: its package or class and its name.
type Failure struct {
	Suite string `json:"suite"`
	Name  string `json:"name"`
}

// Result counts the tests of a run.
type Result struct {
	Passed  int
	Failed  int
	Skipped int
	// Format is the format the counts were read from.
	Format string
	// Failures holds at most MaxFailures of the failed tests.
	Failures []Failure
}

// Total is the number of counted tests.
func (r Result) Total() int { return r.Passed + r.Failed + r.Skipped }

// ErrTooLarge is wrapped by a read that stopped at a bound.
var ErrTooLarge = errors.New("too large")

func (r *Result) addFailure(suite, name string) {
	r.Failed++
	if len(r.Failures) < MaxFailures {
		r.Failures = append(r.Failures, Failure{Suite: clean(suite), Name: clean(name)})
	}
}

// merge adds o to r.
func (r *Result) merge(o Result) {
	r.Passed += o.Passed
	r.Failed += o.Failed
	r.Skipped += o.Skipped
	if o.Format != "" {
		r.Format = o.Format
	}
	room := MaxFailures - len(r.Failures)
	r.Failures = append(r.Failures, o.Failures[:max(min(room, len(o.Failures)), 0)]...)
}

// clean turns control characters and invalid bytes into spaces and shortens the name.
func clean(s string) string {
	s = strings.Map(func(r rune) rune {
		if unicode.IsControl(r) || r == utf8.RuneError {
			return ' '
		}
		return r
	}, s)
	if utf8.RuneCountInString(s) > maxName {
		s = string([]rune(s)[:maxName-1]) + "…"
	}
	return s
}

// Checked is the result another machine sent, with every value brought within the bounds of a result read here. It is
// nil for one that counts no test.
func Checked(sent Result) *Result {
	r := Result{Passed: count(sent.Passed), Failed: count(sent.Failed), Skipped: count(sent.Skipped)}
	if r.Total() == 0 {
		return nil
	}
	if sent.Format == FormatJUnit || sent.Format == FormatGoJSON {
		r.Format = sent.Format
	}
	for _, f := range sent.Failures[:min(len(sent.Failures), MaxFailures)] {
		r.Failures = append(r.Failures, Failure{Suite: clean(f.Suite), Name: clean(f.Name)})
	}
	return &r
}

// count keeps the number of tests of a result within what one can hold: every file and the log at their bound.
func count(n int) int { return min(max(n, 0), MaxTests) }
