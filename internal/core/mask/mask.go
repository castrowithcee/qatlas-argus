// Package mask replaces the values of the vault in the output of a run, before anything is stored. Unlike the
// kit's package redact it also finds a value in a stream that arrives in pieces, and hides values that overlap.
//
// Only what is printed unchanged is found: a value as it is, with either kind of line break, and in the escaped
// forms of JSON and of a Go string.
package mask

import (
	"bytes"
	"encoding/json"
	"io"
	"strconv"
	"strings"

	"github.com/castrowithcee/qatlas-kit/redact"
)

// Marker stands in the output for a value.
const Marker = redact.Marker

// MinLength is the length in bytes from which on a value is replaced. A shorter one would hide words that have
// nothing to do with it, such as the verdicts of a test tool, and stays readable.
const MinLength = 6

// Covers reports whether the value is long enough to be replaced in the output of a run. Line breaks at its end do
// not count.
func Covers(value []byte) bool { return len(trim(string(value))) >= MinLength }

// trim leaves out the line breaks at the end of a value, which programs often drop before they print it.
func trim(value string) string { return strings.TrimRight(value, "\r\n") }

// Mask holds the values to replace. A nil Mask replaces nothing.
type Mask struct {
	// byFirst has the forms of all values by their first byte.
	byFirst [256][][]byte
}

// New returns the mask of the values, or nil if none of them is replaced.
func New(values [][]byte) *Mask {
	m, seen := &Mask{}, map[string]bool{"": true}
	for _, v := range values {
		if !Covers(v) {
			continue
		}
		for _, form := range forms(trim(string(v))) {
			if !seen[form] {
				seen[form] = true
				m.byFirst[form[0]] = append(m.byFirst[form[0]], []byte(form))
			}
		}
	}
	if len(seen) == 1 {
		return nil
	}
	return m
}

func forms(value string) []string {
	unix := strings.ReplaceAll(value, "\r\n", "\n")
	out := []string{value, unix, strings.ReplaceAll(unix, "\n", "\r\n")}
	for _, v := range out[:3] {
		quoted := strconv.Quote(v)
		out = append(out, quoted[1:len(quoted)-1])
		for _, html := range []bool{true, false} {
			var b bytes.Buffer
			enc := json.NewEncoder(&b)
			enc.SetEscapeHTML(html)
			_ = enc.Encode(v) // a string always encodes
			out = append(out, strings.TrimSuffix(b.String(), "\"\n")[1:])
		}
	}
	return out
}

// Apply returns the text with every value replaced.
func (m *Mask) Apply(text string) string {
	if m == nil {
		return text
	}
	var b strings.Builder
	w := m.Writer(&b)
	_, _ = w.Write([]byte(text))
	_ = w.Flush()
	return b.String()
}

// Writer returns a writer that passes a stream on to out with every value replaced.
func (m *Mask) Writer(out io.Writer) *Writer { return &Writer{m: m, out: out} }

// Writer replaces values in a stream. It keeps back only the end of what it got that may be the beginning of a
// value, until more arrives or Flush is called.
type Writer struct {
	m   *Mask
	out io.Writer
	buf []byte
	// covered is how many bytes of buf belong to a value whose Marker is written already.
	covered int
	token   []byte
	reached func()
}

// Notify calls reached when the token has arrived in the stream and everything before it, but for what is kept back,
// is passed on. The token itself is left out.
func (w *Writer) Notify(token []byte, reached func()) { w.token, w.reached = token, reached }

// Write takes all of p, also when out fails.
func (w *Writer) Write(p []byte) (int, error) {
	w.buf = append(w.buf, p...)
	return len(p), w.advance(false)
}

// Flush passes on what is kept back, for the end of the stream.
func (w *Writer) Flush() error { return w.advance(true) }

func (w *Writer) advance(final bool) error {
	out := make([]byte, 0, len(w.buf))
	var reached func()
	i := 0
	for i < len(w.buf) {
		rest := w.buf[i:]
		if len(w.token) > 0 && bytes.HasPrefix(rest, w.token) {
			i += len(w.token)
			reached, w.token = w.reached, nil
			continue
		}
		length, open := w.m.match(rest)
		if !final && (open || begins(w.token, rest)) {
			break
		}
		if length > 0 {
			if i >= w.covered {
				out = append(out, Marker...)
			}
			w.covered = max(w.covered, i+length)
		}
		if i >= w.covered {
			out = append(out, rest[0])
		}
		i++
	}
	w.buf = append(w.buf[:0], w.buf[i:]...)
	w.covered = max(w.covered-i, 0)
	var err error
	if len(out) > 0 {
		_, err = w.out.Write(out)
	}
	if reached != nil {
		reached()
	}
	return err
}

// match returns the length of the longest value at the start of text, 0 for none, and whether text may still turn
// out to be the start of a longer one.
func (m *Mask) match(text []byte) (length int, open bool) {
	for _, form := range m.byFirst[text[0]] {
		if bytes.HasPrefix(text, form) {
			length = max(length, len(form))
		} else if begins(form, text) {
			open = true
		}
	}
	return length, open
}

// begins reports whether text is the start of the longer pattern.
func begins(pattern, text []byte) bool {
	return len(text) < len(pattern) && bytes.HasPrefix(pattern, text)
}
