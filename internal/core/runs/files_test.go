package runs

import (
	"context"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// filesRecipes write a file of 2 MB and a small one, nothing at all, and nothing with a failed start of a tool.
const filesRecipes = "keep:\n\t@echo shot > \"$$QARGUS_FILES/shot.png\" && dd if=/dev/zero of=\"$$QARGUS_FILES/video\" bs=1024 count=2048 2>/dev/null\n" +
	"none:\n\t@mkdir \"$$QARGUS_FILES/empty\"\n"

func TestRunKeepsItsFilesWithinTheLimit(t *testing.T) {
	ctx := context.Background()
	s := openStore(t)
	project(t, s, "make", "Makefile", filesRecipes)
	if _, err := s.SQL().Exec(`INSERT INTO retention (name, value) VALUES ('files', 1)`); err != nil {
		t.Fatal(err)
	}
	p, err := s.FindProject(ctx, "shop")
	if err != nil {
		t.Fatal(err)
	}
	before := snapshot(t, p.Path)
	r, out := runToEnd(t, s, "keep")
	if r.State != Passed || r.FilesRemoved != 1 || r.FilesRemovedBytes != 2<<20 || !strings.Contains(out, "removed 1 files") {
		t.Fatalf("keep: %s %q", show(r), out)
	}
	list, err := Files(ctx, s, r.ID)
	if err != nil || list.Dir != s.RunFilesDir(r.ID) || list.Count != 1 || list.Files[0].Name != "shot.png" || list.Bytes == 0 {
		t.Fatalf("files %+v, err %v", list, err)
	}
	if got := snapshot(t, p.Path); got != before {
		t.Fatalf("the project changed: %q, was %q", got, before)
	}
}

func TestAnEmptyFolderOfARunIsRemoved(t *testing.T) {
	s := openStore(t)
	project(t, s, "make", "Makefile", filesRecipes)
	r, out := runToEnd(t, s, "none")
	if r.State != Passed || r.FilesRemoved != 0 {
		t.Fatalf("none: %s %q", show(r), out)
	}
	if _, err := os.Lstat(s.RunFilesDir(r.ID)); !os.IsNotExist(err) {
		t.Fatalf("an empty folder stays: %v", err)
	}
}

func snapshot(t *testing.T, dir string) string {
	t.Helper()
	var b strings.Builder
	err := filepath.WalkDir(dir, func(path string, _ fs.DirEntry, err error) error {
		b.WriteString(path + "\n")
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return b.String()
}

func TestCleanName(t *testing.T) {
	if got := CleanName("a\x1b[31mb\n\u202ec\xff.png"); got != "a?[31mb??c?.png" {
		t.Fatalf("%q", got)
	}
}
