package service

import (
	"bufio"
	"bytes"
	"encoding/json"
	"io"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/castrowithcee/qatlas-argus/internal/protocol"
)

func TestLogWriterSendsLinesAndSplitsLongOnes(t *testing.T) {
	var b bytes.Buffer
	w := &logWriter{out: sender{&b}}
	long := strings.Repeat("é", logChunk)
	for _, s := range []string{"one\ntw", "o\n" + long + "\nre", "st"} {
		if _, err := io.WriteString(w, s); err != nil {
			t.Fatal(err)
		}
	}
	if err := w.flush(); err != nil {
		t.Fatal(err)
	}
	var texts []string
	for sc := bufio.NewScanner(&b); sc.Scan(); {
		var m protocol.Message
		if err := json.Unmarshal(sc.Bytes(), &m); err != nil || m.Type != protocol.TypeLog {
			t.Fatalf("%s: %v", sc.Text(), err)
		}
		texts = append(texts, m.Text)
	}
	n := len(texts)
	if n < 5 || texts[0] != "one\n" || texts[1] != "two\n" || texts[n-1] != "rest" ||
		strings.Join(texts[2:n-1], "") != long+"\n" {
		t.Fatalf("%d texts, first %q, last %q", n, texts[:2], texts[n-1])
	}
	for _, s := range texts {
		if len(s) > logChunk || !utf8.ValidString(s) {
			t.Fatalf("part of %d bytes, valid %v", len(s), utf8.ValidString(s))
		}
	}
}
