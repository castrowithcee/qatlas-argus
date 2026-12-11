package runs

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/castrowithcee/qatlas-argus/internal/core"
	"github.com/castrowithcee/qatlas-argus/internal/core/results"
)

// The events lines end in "; true" so that make on Windows hands them to sh: a line without a shell
// metacharacter runs there without a shell, and cmd's echo keeps the single quotes.
const resultMakefile = `xml:
	@mkdir -p out
	@echo '<testsuite name="shop"><testcase classname="shop.Cart" name="adds"/><testcase classname="shop.Cart" name="pays"><failure/></testcase></testsuite>' > out/report.xml
	@exit 1

events:
	@echo '{"Action":"pass","Package":"example.test/shop","Test":"TestAdd"}'; true
	@echo '{"Action":"skip","Package":"example.test/shop","Test":"TestLater"}'; true

plain:
	@echo nothing to read
`

func TestRunStoresTheResultOfJUnitFiles(t *testing.T) {
	s := openStore(t)
	project(t, s, "make", "Makefile", resultMakefile)
	ctx := context.Background()
	if _, err := s.SetJUnit(ctx, "shop", "out/*.xml"); err != nil {
		t.Fatal(err)
	}
	r, _ := runToEnd(t, s, "xml")
	res, err := Result(ctx, s, r.ID)
	if err != nil || res == nil || res.Passed != 1 || res.Failed != 1 || res.Format != results.FormatJUnit ||
		len(res.Failures) != 1 || res.Failures[0] != (results.Failure{Suite: "shop.Cart", Name: "pays"}) {
		t.Fatalf("result %+v, err %v", res, err)
	}
	// The file stays after the run; a run that writes none must not read it again.
	p, err := s.FindProject(ctx, "shop")
	if err != nil {
		t.Fatal(err)
	}
	old := time.Now().Add(-time.Hour)
	if err := os.Chtimes(filepath.Join(p.Path, "out", "report.xml"), old, old); err != nil {
		t.Fatal(err)
	}
	r, _ = runToEnd(t, s, "plain")
	if res, err := Result(ctx, s, r.ID); err != nil || res != nil {
		t.Fatalf("stale file read: %+v, err %v", res, err)
	}
}

func TestRunStoresTheResultOfGoTestEvents(t *testing.T) {
	s := openStore(t)
	project(t, s, "make", "Makefile", resultMakefile)
	r, _ := runToEnd(t, s, "events")
	res, err := Result(context.Background(), s, r.ID)
	if err != nil || res == nil || res.Passed != 1 || res.Skipped != 1 || res.Format != results.FormatGoJSON {
		t.Fatalf("result %+v, err %v", res, err)
	}
	r, _ = runToEnd(t, s, "plain")
	if res, err := Result(context.Background(), s, r.ID); err != nil || res != nil {
		t.Fatalf("plain run has a result: %+v, err %v", res, err)
	}
}

func TestResultOfAnUnknownRun(t *testing.T) {
	s := openStore(t)
	if _, err := Result(context.Background(), s, "nope"); !errors.Is(err, ErrNoRun) {
		t.Fatalf("err %v", err)
	}
}

func TestSetJUnitRefusesAWayOut(t *testing.T) {
	s := openStore(t)
	project(t, s, "make", "Makefile", resultMakefile)
	for _, p := range []string{"../x/*.xml", "/tmp/*.xml"} {
		if _, err := s.SetJUnit(context.Background(), "shop", p); !errors.Is(err, core.ErrInvalid) || !strings.Contains(err.Error(), "project") {
			t.Fatalf("%q: %v", p, err)
		}
	}
}
