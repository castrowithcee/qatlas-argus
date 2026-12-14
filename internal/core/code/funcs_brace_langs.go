package code

import "strings"

func words(s string) []string { return strings.Fields(s) }

const baseBranches = "if for while case catch && ||"

// braceLangs holds the function finders of the languages with curly braces. The finders approximate: see
// braceLang.
var braceLangs = map[string]*braceLang{
	"javascript": {funcKw: words("function"), typeKw: words("class"), typeFirst: true, named: true, arrow: true,
		branches: words(baseBranches), ternary: true, attrs: "@"},
	"typescript": {funcKw: words("function"), typeKw: words("class interface enum namespace module"),
		transparent: words("namespace module"), typeFirst: true, named: true, arrow: true,
		branches: words(baseBranches), ternary: true, attrs: "@"},
	"php": {funcKw: words("function"), typeKw: words("class interface trait enum namespace"),
		transparent: words("namespace"), typeFirst: true, branches: words(baseBranches + " elseif foreach and or"),
		ternary: true, matchWord: "match", arrowOp: "=>"},
	"java": {typeKw: words("class interface enum record"), typeFirst: true, named: true,
		branches: words(baseBranches), ternary: true, attrs: "@"},
	"kotlin": {funcKw: words("fun"), typeKw: words("class interface object"), branches: words("if for while catch && ||"),
		matchWord: "when", arrowOp: "->", attrs: "@", exprBody: true},
	"c": {typeKw: words("struct union enum"), named: true, branches: words(baseBranches), ternary: true,
		directives: true},
	"cpp": {typeKw: words("class struct union enum namespace"), transparent: words("namespace"), named: true,
		branches: words(baseBranches), ternary: true, directives: true},
	"csharp": {typeKw: words("class struct interface enum record namespace"), transparent: words("namespace"),
		typeFirst: true, named: true, branches: words(baseBranches + " foreach"), ternary: true, arrowOp: "=>",
		attrs: "[", directives: true},
	"rust": {funcKw: words("fn"), typeKw: words("struct enum union trait impl mod"), transparent: words("mod"),
		branches: words("if for while loop && ||"), matchWord: "match", arrowOp: "=>", attrs: "#["},
	"swift": {funcKw: words("func"), selfNamed: words("init subscript"),
		typeKw: words("class struct enum protocol extension actor"), branches: words("if guard for while case catch && ||"),
		ternary: true, attrs: "@"},
	"shell": {shell: true, branches: words("if elif for while until select && ||")},
}

func init() {
	for name, l := range braceLangs {
		for _, s := range syntaxes {
			if s.name == name {
				l.syn = s
			}
		}
		funcFinders[name] = l.finder
	}
}
