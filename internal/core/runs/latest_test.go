package runs

import (
	"context"
	"testing"
)

func TestLatestByRecipe(t *testing.T) {
	s := openStore(t)
	ctx := context.Background()
	// The later start sorts earlier as text.
	insertRun(t, s, "a1", "shop", "check", "passed", "2026-01-02T00:00:00.5Z", "/x")
	insertRun(t, s, "a2", "shop", "check", "cancelled", "2026-01-02T00:00:00.55Z", "/x")
	insertRun(t, s, "b1", "shop", "build", "passed", "2026-01-03T00:00:00Z", "/x")
	insertRun(t, s, "b2", "shop", "build", "running", "2026-01-03T00:00:01Z", "/x")
	insertRun(t, s, "x1", "blog", "check", "failed", "2026-01-09T00:00:00Z", "/x")
	// The same name in the other task runner is a recipe of its own.
	insertRun(t, s, "m1", "shop", "check", "failed", "2026-01-01T00:00:00Z", "/x")
	if _, err := s.SQL().Exec(`UPDATE runs SET runner = 'make' WHERE id = 'm1'`); err != nil {
		t.Fatal(err)
	}
	last, err := LatestByRecipe(ctx, s, "shop")
	if err != nil || ids(last) != "b2,a2,m1" {
		t.Fatalf("got %q, err %v", ids(last), err)
	}
	for _, c := range []struct{ runner, recipe, want string }{{"just", "check", "a2"}, {"make", "check", "m1"}, {"make", "build", ""}} {
		if r, ok := OfRecipe(last, c.runner, c.recipe); r.ID != c.want || ok != (c.want != "") {
			t.Errorf("%s %s: %q %v", c.runner, c.recipe, r.ID, ok)
		}
	}
	if none, err := LatestByRecipe(ctx, s, "old"); err != nil || len(none) != 0 {
		t.Fatalf("got %q, err %v", ids(none), err)
	}
}
