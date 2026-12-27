package doctor

import (
	"context"
	"errors"
	"slices"
	"testing"

	kit "github.com/castrowithcee/qatlas-kit/doctor"
)

func TestProblemsAreTheErrorsAndWarnings(t *testing.T) {
	home(t)
	f := &fakeHost{missing: []string{"git", "just", "docker", "podman"}}
	got, err := Problems(context.Background(), Options{DataDir: t.TempDir(), Host: f.host("linux")})
	if err != nil {
		t.Fatal(err)
	}
	var ids []string
	for _, p := range got {
		ids = append(ids, p.ID)
	}
	// The missing container runtime and the missing service are only notes.
	if want := []string{"git", "just"}; !slices.Equal(ids, want) {
		t.Fatalf("problems %v, want %v", ids, want)
	}
}

func TestProblemsOfACutRunAreOnlyThoseOfFinishedChecks(t *testing.T) {
	home(t)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	release := make(chan struct{})
	defer close(release)
	h := (&fakeHost{missing: []string{"git"}}).host("linux")
	// The disk check hangs and ignores its context.
	h.Free = func(string) (uint64, error) {
		cancel()
		<-release
		return 0, nil
	}
	got, err := Problems(ctx, Options{DataDir: t.TempDir(), Host: h})
	if !errors.Is(err, context.Canceled) || len(got) != 1 || got[0].ID != "git" || got[0].Severity != kit.SeverityError {
		t.Fatalf("problems %+v, error %v", got, err)
	}
}
