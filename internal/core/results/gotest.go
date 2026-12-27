package results

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
)

type goEvent struct {
	Action  string
	Package string
	Test    string
}

// ParseGoJSON counts the tests in the events of `go test -json` found among the lines of a log. Lines that are
// no such event, such as the recipe's own output, are skipped. Every test with a verdict counts, a subtest and
// its parent each once; a package without a test name is no test. Reading stops at MaxFileSize bytes. The names of
// failed tests pass through hide.
func ParseGoJSON(r io.Reader, hide func(string) string) (Result, error) {
	sc := bufio.NewScanner(io.LimitReader(r, MaxFileSize))
	sc.Buffer(make([]byte, 0, 64<<10), 1<<20)
	var res Result
	for sc.Scan() {
		line := bytes.TrimSpace(sc.Bytes())
		if len(line) == 0 || line[0] != '{' {
			continue
		}
		var ev goEvent
		if json.Unmarshal(line, &ev) != nil || ev.Test == "" {
			continue
		}
		switch ev.Action {
		case "pass":
			res.Passed++
		case "skip":
			res.Skipped++
		case "fail":
			res.addFailure(hide(ev.Package), hide(ev.Test))
		}
		if res.Total() >= MaxTests {
			return res, fmt.Errorf("%w: more than %d tests", ErrTooLarge, MaxTests)
		}
	}
	if res.Total() > 0 {
		res.Format = FormatGoJSON
	}
	if err := sc.Err(); errors.Is(err, bufio.ErrTooLong) {
		return res, fmt.Errorf("%w: a line of more than 1 MiB", ErrTooLarge)
	} else if err != nil {
		return res, err
	}
	return res, nil
}
