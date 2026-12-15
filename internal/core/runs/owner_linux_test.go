package runs

import (
	"os"
	"path/filepath"
	"testing"
)

func TestOwnedByCountsOnlyHeldLocksOfRuns(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "runs")
	if err := os.Mkdir(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	before, err := OwnedBy(os.Getpid())
	if err != nil {
		t.Fatal(err)
	}
	for i, name := range []string{"held.lock", "only-open.lock"} {
		f, err := os.Create(filepath.Join(dir, name))
		if err != nil {
			t.Fatal(err)
		}
		defer f.Close()
		if i == 0 {
			if free, err := tryLock(f); !free || err != nil {
				t.Fatalf("free %v, %v", free, err)
			}
		}
	}
	if n, err := OwnedBy(os.Getpid()); err != nil || n != before+1 {
		t.Fatalf("%d runs, %v, want %d", n, err, before+1)
	}
	if n, err := OwnedBy(1 << 30); err != nil || n != 0 {
		t.Fatalf("%d runs of no process, %v", n, err)
	}
}
