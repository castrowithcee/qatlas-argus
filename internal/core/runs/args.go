package runs

import (
	"encoding/json"
	"strings"
	"unicode"
)

// noArgs is the stored form of a run without arguments.
const noArgs = "[]"

// UnknownArgs stands for unknown arguments in text. ArgsText quotes an argument that reads the same.
const UnknownArgs = "(unknown)"

// knownArgs is never nil, as nil arguments of a run are unknown ones.
func knownArgs(args []string) []string { return append([]string{}, args...) }

// encodeArgs is the stored form of known arguments. The same arguments always give the same text.
func encodeArgs(args []string) string {
	b, _ := json.Marshal(knownArgs(args)) // a list of strings always encodes
	return string(b)
}

// ArgsText writes known arguments in one line, with quotes where an argument needs them to be read as one; it is
// empty for none.
func ArgsText(args []string) string {
	out := make([]string, len(args))
	for i, a := range args {
		out[i] = a
		if a == "" || strings.ContainsFunc(a, func(r rune) bool { return unicode.IsSpace(r) || strings.ContainsRune(`'"()`, r) }) {
			out[i] = "'" + strings.ReplaceAll(a, "'", `'"'"'`) + "'"
		}
	}
	return strings.Join(out, " ")
}

// ArgsValue is the arguments of a run for output: in JSON a list, also an empty one, and null where they are
// unknown; as text ArgsText or UnknownArgs.
func ArgsValue(r Run, text bool) any {
	switch {
	case !text && r.Args == nil:
		return nil
	case !text:
		// Raw, because the output drops an empty list, which would read as unknown.
		return json.RawMessage(encodeArgs(r.Args))
	case r.Args == nil:
		return UnknownArgs
	}
	return ArgsText(r.Args)
}
