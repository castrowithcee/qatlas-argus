package code

import (
	"fmt"
	"math"
	"path"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/castrowithcee/qatlas-argus/internal/core"
)

// The names of the rules of the code check.
const (
	RuleLinesCode     = "lines-code"
	RuleLinesTest     = "lines-test"
	RuleLinesMarkdown = "lines-markdown"
	RuleLinesOther    = "lines-other"
	RuleCommentRatio  = "comment-ratio"
	RuleCommentBlock  = "comment-block"
	RuleFuncLines     = "func-lines"
	RuleFuncComplex   = "func-complexity"
)

// Limit is the highest value a file may have for a rule; Off means the rule does not check.
type Limit int

// Off is the limit of a rule that does not check.
const Off Limit = -1

func (l Limit) String() string {
	if l == Off {
		return "off"
	}
	return strconv.Itoa(int(l))
}

// Rule is one check on the files of a project. Measure returns the value of a file, false where the rule does
// not apply to it.
type Rule struct {
	Name    string
	Default Limit
	// Highest is the highest limit a project may set.
	Highest int
	Measure func(File) (int, bool)
	// Func is set instead of Measure for a rule on functions. Its key is "<path>:<function>".
	Func func(Func) int
}

// PerFunc reports whether the rule checks each function and not each file.
func (r Rule) PerFunc() bool { return r.Func != nil }

// Item is one value of a rule: the key it is limited under, and the value.
type Item struct {
	Key   string
	Value int
}

// Items returns the values of a file for the rule: one for the file, or one per function, where a repeated
// function name, as with several init functions, keeps its largest value.
func (r Rule) Items(f File) []Item {
	if !r.PerFunc() {
		if v, ok := r.Measure(f); ok {
			return []Item{{f.Path, v}}
		}
		return nil
	}
	var items []Item
	at := map[string]int{}
	for _, fn := range f.Funcs {
		v := r.Func(fn)
		if i, dup := at[fn.Name]; dup {
			items[i].Value = max(items[i].Value, v)
			continue
		}
		at[fn.Name] = len(items)
		items = append(items, Item{fn.Key(), v})
	}
	return items
}

func linesOf(applies func(File) bool) func(File) (int, bool) {
	return func(f File) (int, bool) { return f.Lines, applies(f) }
}

// Rules lists the rules in the order they are shown. The lines rules split the files: a test file is a test
// whatever its language, markdown is markdown, a programming language is code, anything else is other.
var Rules = []Rule{
	{RuleLinesCode, 500, 1 << 24, linesOf(func(f File) bool { return !f.Test && Programming(f.Language) }), nil},
	{RuleLinesTest, 1000, 1 << 24, linesOf(func(f File) bool { return f.Test }), nil},
	{RuleLinesMarkdown, 300, 1 << 24, linesOf(func(f File) bool { return !f.Test && f.Language == "markdown" }), nil},
	{RuleLinesOther, Off, 1 << 24, linesOf(func(f File) bool {
		return !f.Test && f.Language != "markdown" && !Programming(f.Language)
	}), nil},
	{RuleCommentRatio, Off, 100, func(f File) (int, bool) {
		r, ok := f.Ratio()
		return int(math.Round(r * 100)), ok
	}, nil},
	{RuleCommentBlock, Off, 1 << 24, func(f File) (int, bool) {
		if len(f.Blocks) == 0 {
			return 0, false
		}
		return f.Blocks[0].Lines(), true
	}, nil},
	{RuleFuncLines, 60, 1 << 24, nil, func(f Func) int { return f.Lines() }},
	{RuleFuncComplex, 15, 1 << 24, nil, func(f Func) int { return f.Complexity }},
}

// RuleNames are the names of Rules in order.
var RuleNames = func() []string {
	var n []string
	for _, r := range Rules {
		n = append(n, r.Name)
	}
	return n
}()

// FindRule returns the rule with the name.
func FindRule(name string) (Rule, error) {
	for _, r := range Rules {
		if r.Name == name {
			return r, nil
		}
	}
	return Rule{}, fmt.Errorf("%w: no rule %q, use one of %s", core.ErrInvalid, name, strings.Join(RuleNames, ", "))
}

// Value words for a limit: a number, or one of these.
const (
	ValueDefault = "default"
	ValueOff     = "off"
)

// ParseLimit turns a number or "off" into the limit of the rule.
func ParseLimit(rule Rule, value string) (Limit, error) {
	if value == ValueOff {
		return Off, nil
	}
	n, err := strconv.Atoi(value)
	if err != nil || n < 0 || n > rule.Highest {
		return 0, fmt.Errorf("%w: %s %q is not a whole number from 0 to %d, or off", core.ErrInvalid, rule.Name, value, rule.Highest)
	}
	return Limit(n), nil
}

var drive = regexp.MustCompile(`^[A-Za-z]:`)

// CheckPath accepts a path relative to the project with "/": no absolute path, no "..", no backslash. For a rule
// on functions the key is "<path>:<function>" and the path in front of the first colon is checked.
func CheckPath(rule Rule, key string) error {
	p := key
	if rule.PerFunc() {
		var fn string
		var ok bool
		if p, fn, ok = strings.Cut(key, ":"); !ok || strings.TrimSpace(fn) == "" {
			return fmt.Errorf("%w: %q is no function, write <path>:<function>, such as src/a.go:Parse or src/a.go:Server.Run", core.ErrInvalid, key)
		}
	}
	if p == "" || p == "." || strings.Contains(p, `\`) || strings.HasPrefix(p, "/") || drive.MatchString(p) ||
		slices.Contains(strings.Split(p, "/"), "..") || path.Clean(p) != p {
		return fmt.Errorf("%w: %q is no path relative to the project, write it with / and without .. or a leading /", core.ErrInvalid, p)
	}
	return nil
}
