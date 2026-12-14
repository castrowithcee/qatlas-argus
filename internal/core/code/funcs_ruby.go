package code

import (
	"regexp"
	"slices"
	"strings"
)

var (
	rbBranch = []string{"if", "elsif", "unless", "while", "until", "when", "rescue", "and", "or"}
	// rbDef reads the name after "def"; the last group is set for the endless form "def x = ...".
	rbDef   = regexp.MustCompile(`^\s*([^\s(;]+)(?:\s*\([^)]*\))?\s*(=[^=~>])?`)
	rbClass = regexp.MustCompile(`^\s*([A-Za-z_][\w:]*)`)
	// rbStart are the words after which an "if" is no modifier but opens a block that needs an "end".
	rbStart = []string{"", ";", "=", "(", "|", "&", "{", "return", "then", "else", "and", "or", "not", "do"}
)

type rbScope struct {
	class, def bool
	name       string
	start      int
}

type rbScan struct {
	path  string
	lines []srcLine
	stack []rbScope
	funcs []Func
}

// rubyFuncs finds methods by counting the keywords that need an "end". Blocks and nested methods count to the
// method around them.
// shortcut: no heredocs, regex or %-literals with keywords, and an unclosed method is dropped; upgrade with a parser.
func rubyFuncs(path string, src []byte) ([]Func, error) {
	r := &rbScan{path: path, lines: maskLines("ruby", src)}
	for n, l := range r.lines {
		r.line(n+1, l.code)
	}
	return r.funcs, nil
}

func (r *rbScan) line(n int, code string) {
	loop := false // a "do" after while, until or for belongs to it
	for _, w := range words(code) {
		switch w.s {
		case "end":
			r.pop(n)
		case "def":
			r.def(n, code[w.at+len(w.s):])
		case "class", "module":
			name := ""
			if m := rbClass.FindStringSubmatch(code[w.at+len(w.s):]); m != nil {
				name = m[1][strings.LastIndex(m[1], ":")+1:]
			}
			r.stack = append(r.stack, rbScope{class: true, name: name})
		case "begin", "case":
			r.stack = append(r.stack, rbScope{})
		case "if", "unless", "while", "until":
			if slices.Contains(rbStart, prevToken(code[:w.at])) {
				r.stack = append(r.stack, rbScope{})
				loop = loop || w.s == "while" || w.s == "until"
			}
		case "for":
			r.stack = append(r.stack, rbScope{})
			loop = true
		case "do":
			if !loop {
				r.stack = append(r.stack, rbScope{})
			}
			loop = false
		}
	}
}

// prevToken is the word or the character before the end of s, "" at the start of a line.
func prevToken(s string) string {
	s = strings.TrimRight(s, " \t")
	i := len(s)
	for i > 0 && isIdent(s[i-1]) {
		i--
	}
	if i == len(s) && i > 0 {
		i--
	}
	return s[i:]
}

func (r *rbScan) def(n int, rest string) {
	m := rbDef.FindStringSubmatch(rest)
	if m == nil {
		return
	}
	for _, s := range r.stack {
		if s.def {
			if m[2] == "" {
				r.stack = append(r.stack, rbScope{})
			}
			return
		}
	}
	name := m[1][strings.LastIndex(m[1], ".")+1:]
	for i := len(r.stack) - 1; i >= 0; i-- {
		if s := r.stack[i]; s.class && s.name != "" {
			name = s.name + "." + name
			break
		}
	}
	if m[2] != "" {
		r.emit(name, n, n)
		return
	}
	r.stack = append(r.stack, rbScope{def: true, name: name, start: n})
}

func (r *rbScan) pop(n int) {
	if len(r.stack) == 0 {
		return
	}
	top := r.stack[len(r.stack)-1]
	r.stack = r.stack[:len(r.stack)-1]
	if top.def {
		r.emit(top.name, top.start, n)
	}
}

func (r *rbScan) emit(name string, start, end int) {
	r.funcs = append(r.funcs, Func{Path: r.path, Name: name, Start: start, End: end,
		Complexity: branches(r.lines, start, end, rbBranch, "&&", "||", " ? ")})
}
