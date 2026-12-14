package code

import (
	"regexp"
	"strings"
)

var (
	pyDef   = regexp.MustCompile(`^(?:async\s+)?def\s+(\w+)`)
	pyClass = regexp.MustCompile(`^class\s+(\w+)`)
	// pyBranch also counts the "for" and "if" of comprehensions and the "if" of conditional expressions.
	pyBranch = []string{"if", "elif", "for", "while", "except", "and", "or"}
)

type pyScope struct {
	indent int
	name   string
}

type pyScan struct {
	path       string
	lines      []srcLine
	funcs      []Func
	classes    []pyScope
	cur        *pyScope
	start, end int
}

// pythonFuncs finds functions by indentation: a def ends before the next statement that is not indented deeper.
// Nested functions and lambdas count to the function around them, decorators are outside of it.
// shortcut: no backslash continuations, a def is found only at the start of a statement; upgrade with a parser.
func pythonFuncs(path string, src []byte) ([]Func, error) {
	p := &pyScan{path: path, lines: maskLines("python", src)}
	for n, l := range p.lines {
		if l.stmt {
			p.statement(n+1, l)
		}
		// A trailing comment line is not part of the function, a docstring line is.
		if t := strings.TrimSpace(l.text); p.cur != nil && t != "" && t[0] != '#' {
			p.end = n + 1
		}
	}
	p.flush()
	return p.funcs, nil
}

func (p *pyScan) flush() {
	if p.cur != nil {
		p.funcs = append(p.funcs, Func{Path: p.path, Name: p.cur.name, Start: p.start, End: p.end,
			Complexity: branches(p.lines, p.start, p.end, pyBranch)})
		p.cur = nil
	}
}

// statement closes the function and the classes that the indentation of a new statement ends, then opens a
// class or function that it starts.
func (p *pyScan) statement(n int, l srcLine) {
	ind := len(l.text) - len(strings.TrimLeft(l.text, " \t"))
	if p.cur != nil && ind <= p.cur.indent {
		p.flush()
	}
	for len(p.classes) > 0 && ind <= p.classes[len(p.classes)-1].indent {
		p.classes = p.classes[:len(p.classes)-1]
	}
	if p.cur != nil {
		return
	}
	code := strings.TrimSpace(l.code)
	if m := pyClass.FindStringSubmatch(code); m != nil {
		p.classes = append(p.classes, pyScope{ind, m[1]})
	} else if m := pyDef.FindStringSubmatch(code); m != nil {
		name := m[1]
		if len(p.classes) > 0 {
			name = p.classes[len(p.classes)-1].name + "." + name
		}
		p.cur, p.start = &pyScope{ind, name}, n
	}
}
