package results

import (
	"encoding/xml"
	"errors"
	"fmt"
	"io"
)

// ParseJUnit counts the test cases of a JUnit XML document. Nested suites are walked, and only test cases are
// counted, so the totals that suites carry as attributes cannot count a test twice. A case with a failure or an
// error element failed, one with a skipped element was skipped. The document is read through a bound; Go's
// decoder resolves no external entity and no DTD. The names of failed tests pass through hide.
func ParseJUnit(r io.Reader, hide func(string) string) (Result, error) {
	dec := xml.NewDecoder(io.LimitReader(r, MaxFileSize+1))
	p := junitParser{hide: hide}
	for {
		tok, err := dec.Token()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return p.res, fmt.Errorf("not valid XML: %w", err)
		}
		if dec.InputOffset() > MaxFileSize {
			return p.res, fmt.Errorf("%w: more than %d bytes", ErrTooLarge, MaxFileSize)
		}
		if err := p.token(tok); err != nil {
			return p.res, err
		}
	}
	if p.res.Total() > 0 {
		p.res.Format = FormatJUnit
	}
	return p.res, nil
}

// junitParser walks the tokens of a document: the names of the open suites and the open test case.
type junitParser struct {
	hide   func(string) string
	res    Result
	suites []string
	cur    *junitCase
}

func (p *junitParser) token(tok xml.Token) error {
	switch t := tok.(type) {
	case xml.StartElement:
		return p.start(t)
	case xml.EndElement:
		switch {
		case t.Name.Local == "testsuite" && len(p.suites) > 0:
			p.suites = p.suites[:len(p.suites)-1]
		case t.Name.Local == "testcase" && p.cur != nil:
			p.cur.count(&p.res, p.hide)
			p.cur = nil
		}
	}
	return nil
}

func (p *junitParser) start(t xml.StartElement) error {
	switch t.Name.Local {
	case "testsuite":
		p.suites = append(p.suites, attr(t, "name"))
	case "testcase":
		if p.res.Total() >= MaxTests {
			return fmt.Errorf("%w: more than %d tests", ErrTooLarge, MaxTests)
		}
		p.cur = &junitCase{suite: attr(t, "classname"), name: attr(t, "name")}
		if p.cur.suite == "" && len(p.suites) > 0 {
			p.cur.suite = p.suites[len(p.suites)-1]
		}
	case "failure", "error":
		if p.cur != nil {
			p.cur.failed = true
		}
	case "skipped":
		if p.cur != nil {
			p.cur.skipped = true
		}
	}
	return nil
}

type junitCase struct {
	suite, name     string
	failed, skipped bool
}

func (c junitCase) count(r *Result, hide func(string) string) {
	switch {
	case c.failed:
		r.addFailure(hide(c.suite), hide(c.name))
	case c.skipped:
		r.Skipped++
	default:
		r.Passed++
	}
}

func attr(e xml.StartElement, name string) string {
	for _, a := range e.Attr {
		if a.Name.Local == name {
			return a.Value
		}
	}
	return ""
}
