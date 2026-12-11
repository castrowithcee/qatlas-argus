package core

import (
	"regexp"
	"strings"
)

// makeVar matches a variable reference or function call; shortcut: nested parentheses are not matched.
var makeVar = regexp.MustCompile(`\$[({][^)}]*[)}]`)

// makeDirectives start lines that are no rules, although they may hold a colon.
var makeDirectives = map[string]bool{
	"ifeq": true, "ifneq": true, "ifdef": true, "ifndef": true, "else": true, "endif": true, "include": true,
	"-include": true, "sinclude": true, "define": true, "endef": true, "export": true, "unexport": true,
	"override": true, "vpath": true, "undefine": true, "private": true,
}

// makeRecipes reads the explicit targets of a Makefile as text. Nothing is expanded or evaluated, so a target
// that is built from a variable is not listed, and `include` is not followed. shortcut: all branches of a
// conditional count, upgrade if a project needs the branch make would take.
func makeRecipes(src string) []Recipe {
	var r makeReader
	r.index = map[string]int{}
	for _, line := range strings.Split(src, "\n") {
		r.line(strings.TrimRight(line, "\r"))
	}
	return r.list
}

// makeReader holds what is known between the lines of a Makefile.
type makeReader struct {
	list     []Recipe
	index    map[string]int
	comment  string
	inDefine bool
	cont     bool
}

func (r *makeReader) add(name, desc string) {
	if i, ok := r.index[name]; ok {
		if r.list[i].Description == "" {
			r.list[i].Description = desc
		}
		return
	}
	r.index[name] = len(r.list)
	r.list = append(r.list, Recipe{Source: "make", Name: name, Description: desc})
}

func (r *makeReader) line(line string) {
	wasCont := r.cont
	r.cont = strings.HasSuffix(line, "\\") && !strings.HasSuffix(line, "\\\\")
	if wasCont || strings.HasPrefix(line, "\t") {
		return
	}
	word, _, _ := strings.Cut(strings.TrimSpace(line), " ")
	if r.inDefine || word == "define" {
		r.inDefine = word != "endef"
		return
	}
	if c, ok := strings.CutPrefix(line, "#"); ok {
		r.comment = strings.TrimSpace(c)
		return
	}
	desc := r.comment
	r.comment = ""
	if line == "" || line[0] == ' ' || makeDirectives[word] {
		return
	}
	for _, name := range makeTargets(line) {
		r.add(name, desc)
	}
	if phony, ok := strings.CutPrefix(line, ".PHONY:"); ok {
		for _, name := range strings.Fields(phony) {
			r.add(name, "")
		}
	}
}

// makeTargets returns the plain explicit targets of a rule line; assignments, pattern rules, special targets
// and names with variable references give none.
func makeTargets(line string) []string {
	head, rest, ok := strings.Cut(line, ":")
	if !ok || strings.Contains(head, "=") || strings.HasPrefix(rest, "=") || strings.HasPrefix(rest, ":=") {
		return nil
	}
	rule, _, _ := strings.Cut(rest, ";")
	if strings.Contains(strings.TrimPrefix(rule, ":"), ":") { // static pattern rule
		return nil
	}
	var out []string
	for _, name := range strings.Fields(makeVar.ReplaceAllString(head, "$$")) {
		if !strings.ContainsAny(name, "%$") && !strings.HasPrefix(name, ".") {
			out = append(out, name)
		}
	}
	return out
}
