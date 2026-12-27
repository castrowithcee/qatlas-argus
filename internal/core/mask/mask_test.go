package mask

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"
)

func bytesOf(values ...string) [][]byte {
	out := make([][]byte, len(values))
	for i, v := range values {
		out[i] = []byte(v)
	}
	return out
}

func TestValuesAreReplacedHoweverTheStreamIsSplit(t *testing.T) {
	lines := "invented-1\ninvented-2\ninvented-3"
	for name, c := range map[string]struct {
		values   []string
		in, want string
	}{
		"one value":               {[]string{"invented"}, "a invented b invented", "a [redacted] b [redacted]"},
		"side by side":            {[]string{"invented"}, "inventedinvented", "[redacted][redacted]"},
		"only its beginning":      {[]string{"invented"}, "a invent", "a invent"},
		"beginning, then all":     {[]string{"ininvented"}, "inininvented.", "in[redacted]."},
		"contains another":        {[]string{"invented", "an-invented-one"}, "an-invented-one, invented, an-invented", "[redacted], [redacted], an-[redacted]"},
		"starts with another":     {[]string{"invented", "invented-one"}, "invented-one invented-two", "[redacted] [redacted]-two"},
		"overlaps another":        {[]string{"abcdefgh", "efghijkl"}, "<abcdefghijkl>", "<[redacted]>"},
		"overlaps itself":         {[]string{"aaaaaa"}, "<aaaaaaaaaa>", "<[redacted]>"},
		"several lines":           {[]string{lines}, "a\n" + lines + "\nb", "a\n[redacted]\nb"},
		"lines of Windows":        {[]string{lines}, strings.ReplaceAll(lines, "\n", "\r\n"), "[redacted]"},
		"line break at its end":   {[]string{"invented\n"}, "invented invented\n", "[redacted] [redacted]\n"},
		"escaped in JSON":         {[]string{"in<ven>\"ted\"\n1"}, `{"a":"in\u003cven\u003e\"ted\"\n1"}`, `{"a":"[redacted]"}`},
		"a quoted Go string":      {[]string{"in\x01vented"}, fmt.Sprintf("%q", "in\x01vented"), `"[redacted]"`},
		"too short":               {[]string{"pass", "invented"}, "pass invented", "pass [redacted]"},
		"inside the marker":       {[]string{"redacted", "invented"}, "invented", "[redacted]"},
		"more than text":          {[]string{"invänted"}, "\xff\x00invänted\xff", "\xff\x00[redacted]\xff"},
		"beginning of a long one": {[]string{"abcabcabd", "bcabca"}, "abcabcabc", "a[redacted]bc"},
	} {
		m := New(bytesOf(c.values...))
		if got := m.Apply(c.in); got != c.want {
			t.Errorf("%s: %q, want %q", name, got, c.want)
		}
		for size := 1; size < len(c.in); size++ {
			var b strings.Builder
			w := m.Writer(&b)
			for rest := c.in; rest != ""; {
				n := min(size, len(rest))
				if _, err := w.Write([]byte(rest[:n])); err != nil {
					t.Fatal(err)
				}
				rest = rest[n:]
			}
			if err := w.Flush(); err != nil || b.String() != c.want {
				t.Errorf("%s in pieces of %d: %q, %v, want %q", name, size, b.String(), err, c.want)
			}
		}
	}
}

func TestOnlyAPossibleBeginningIsKeptBack(t *testing.T) {
	var b strings.Builder
	w := New(bytesOf("invented")).Writer(&b)
	for _, step := range [][2]string{{"no line break", "no line break"}, {" in", "no line break "}, {"side", "no line break inside"}} {
		_, _ = w.Write([]byte(step[0]))
		if b.String() != step[1] {
			t.Fatalf("after %q: %q, want %q", step[0], b.String(), step[1])
		}
	}
}

func TestNotifyComesOnceAllBeforeTheTokenIsPassedOn(t *testing.T) {
	var b strings.Builder
	w := New(bytesOf("invented")).Writer(&b)
	at := ""
	w.Notify([]byte("\x00token"), func() { at += "<" + b.String() + ">" })
	for _, p := range []string{"one invented\x00to", "ken", " two", "\x00token"} {
		_, _ = w.Write([]byte(p))
	}
	if _ = w.Flush(); at != "<one [redacted]>" || b.String() != "one [redacted] two\x00token" {
		t.Fatalf("at the token %q, in the end %q", at, b.String())
	}
}

func TestNothingToReplace(t *testing.T) {
	if m := New(bytesOf("", "short", "five5\n\n")); m != nil || m.Apply("short") != "short" {
		t.Fatal("values below the minimum are replaced")
	}
	if Covers([]byte("five5\n")) || !Covers([]byte("sixsix")) {
		t.Fatal("minimum length")
	}
	// The JSON of a masked text stays JSON.
	line := New(bytesOf("invented")).Apply(`{"Test":"TestX/invented"}`)
	if !json.Valid([]byte(line)) {
		t.Fatal(line)
	}
}
