package code

import (
	"path"
	"strings"
)

// quote is one form of string literal. A string that does not span lines ends at the end of its line unless
// an escape continues it.
type quote struct {
	open, close string
	escape      bool
	multiline   bool
	// doc marks a literal that counts as a comment when it starts its line (a Python docstring).
	doc bool
}

// syntax is what the scanner needs to tell comments from code in one language.
type syntax struct {
	name        string
	lineComment string
	block       [2]string
	quotes      []quote
	// wordStart limits the line comment to the start of a word, as in shell, where "$#" is no comment.
	wordStart bool
	// codeEscape lets a backslash outside of strings protect the next character, as in shell.
	codeEscape bool
	// shebang counts a first line "#!" as code.
	shebang bool
}

var (
	goSyntax = &syntax{name: "go", lineComment: "//", block: [2]string{"/*", "*/"}, quotes: []quote{
		{open: `"`, close: `"`, escape: true}, {open: "`", close: "`", multiline: true}, {open: `'`, close: `'`, escape: true},
	}}
	scriptQuotes = []quote{
		{open: `"`, close: `"`, escape: true}, {open: `'`, close: `'`, escape: true},
		{open: "`", close: "`", escape: true, multiline: true},
	}
	pythonSyntax = &syntax{name: "python", lineComment: "#", shebang: true, quotes: []quote{
		{open: `"""`, close: `"""`, escape: true, multiline: true, doc: true},
		{open: `'''`, close: `'''`, escape: true, multiline: true, doc: true},
		{open: `"`, close: `"`, escape: true}, {open: `'`, close: `'`, escape: true},
	}}
	shellSyntax = &syntax{name: "shell", lineComment: "#", wordStart: true, codeEscape: true, shebang: true, quotes: []quote{
		{open: `"`, close: `"`, escape: true, multiline: true}, {open: `'`, close: `'`, multiline: true},
	}}
)

func scriptSyntax(name string) *syntax {
	return &syntax{name: name, lineComment: "//", block: [2]string{"/*", "*/"}, quotes: scriptQuotes}
}

// byExt maps lower-case file extensions to their syntax. Files with another extension get lines and blanks
// only.
var byExt = func() map[string]*syntax {
	js, ts := scriptSyntax("javascript"), scriptSyntax("typescript")
	m := map[string]*syntax{".go": goSyntax, ".py": pythonSyntax, ".pyi": pythonSyntax}
	for _, e := range []string{".js", ".jsx", ".mjs", ".cjs"} {
		m[e] = js
	}
	for _, e := range []string{".ts", ".tsx", ".mts", ".cts"} {
		m[e] = ts
	}
	for _, e := range []string{".sh", ".bash", ".zsh"} {
		m[e] = shellSyntax
	}
	return m
}()

// Languages are the names --lang accepts besides Other.
var Languages = []string{"go", "javascript", "python", "shell", "typescript"}

// Other is the language of files without comment detection.
const Other = "other"

func syntaxFor(name string) *syntax {
	return byExt[strings.ToLower(path.Ext(name))]
}

type mode uint8

const (
	inCode mode = iota
	inBlock
	inString
)

// scanner classifies the lines of one file; it carries the state that spans lines.
type scanner struct {
	syn     *syntax
	mode    mode
	str     *quote
	docOpen bool // the open string is a docstring, so its lines are comments
	lineNo  int
}

// line reports whether the line holds code and whether it holds comment text. A blank line holds neither and
// keeps the state.
func (s *scanner) line(text string) (code, comment bool) {
	s.lineNo++
	if strings.TrimSpace(text) == "" {
		return false, false
	}
	if s.lineNo == 1 && s.syn.shebang && strings.HasPrefix(text, "#!") {
		return true, false
	}
	for i := 0; i < len(text); {
		switch s.mode {
		case inBlock:
			comment = true
			if strings.HasPrefix(text[i:], s.syn.block[1]) {
				s.mode, i = inCode, i+len(s.syn.block[1])
			} else {
				i++
			}
		case inString:
			code, comment = code || !s.docOpen, comment || s.docOpen
			i = s.inString(text, i)
		default:
			var c, cm, stop bool
			i, c, cm, stop = s.inCode(text, i, !code && !comment)
			code, comment = code || c, comment || cm
			if stop {
				return code, comment
			}
		}
	}
	s.endLine(text)
	return code, comment
}

// endLine ends a string that does not span lines, unless a backslash continues it.
func (s *scanner) endLine(text string) {
	if s.mode == inString && !s.str.multiline && !s.escapedEnd(text) {
		s.mode = inCode
	}
}

// escapedEnd reports whether the line ends in an unpaired backslash, which continues a string.
func (s *scanner) escapedEnd(text string) bool {
	n := 0
	for i := len(text) - 1; i >= 0 && text[i] == '\\'; i-- {
		n++
	}
	return s.str.escape && n%2 == 1
}

// inString moves i past the end of the open string, or to the end of the line.
func (s *scanner) inString(text string, i int) int {
	for i < len(text) {
		switch {
		case s.str.escape && text[i] == '\\':
			i += 2
		case strings.HasPrefix(text[i:], s.str.close):
			s.mode = inCode
			return i + len(s.str.close)
		default:
			i++
		}
	}
	return len(text)
}

// inCode reads one token of code at i. first is true while nothing but blanks stood before it on the line.
func (s *scanner) inCode(text string, i int, first bool) (next int, code, comment, stop bool) {
	syn := s.syn
	rest := text[i:]
	switch {
	case syn.block[0] != "" && strings.HasPrefix(rest, syn.block[0]):
		s.mode = inBlock
		return i + len(syn.block[0]), false, true, false
	case strings.HasPrefix(rest, syn.lineComment) && (!syn.wordStart || i == 0 || strings.ContainsRune(" \t;&|(", rune(text[i-1]))):
		return len(text), false, true, true
	case syn.codeEscape && rest[0] == '\\':
		return i + 2, true, false, false
	}
	for k := range syn.quotes {
		if q := &syn.quotes[k]; strings.HasPrefix(rest, q.open) {
			s.mode, s.str = inString, q
			s.docOpen = q.doc && first
			return i + len(q.open), !s.docOpen, s.docOpen, false
		}
	}
	return i + 1, rest[0] != ' ' && rest[0] != '\t', false, false
}
