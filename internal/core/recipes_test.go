package core

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

// projectWith makes a project directory holding the testdata file under the name a task runner expects.
func projectWith(t *testing.T, name, data string) Project {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("testdata", "recipes", data))
	if err != nil {
		t.Fatal(err)
	}
	dir := mkProject(t, "shop")
	put(t, dir, name, string(b))
	return Project{Name: "shop", Path: dir}
}

func TestMakeRecipes(t *testing.T) {
	r := projectWith(t, "Makefile", "shop.makefile").Recipes(context.Background())
	want := []Recipe{
		{Source: "make", Name: "all", Description: "Build everything"},
		{Source: "make", Name: "test", Description: "Run the tests"},
		{Source: "make", Name: "clean"},
		{Source: "make", Name: "release"},
	}
	if len(r.Notes) != 0 || len(r.Recipes) != len(want) {
		t.Fatalf("got %+v", r)
	}
	for i, w := range want {
		if r.Recipes[i] != w {
			t.Errorf("recipe %d: got %+v, want %+v", i, r.Recipes[i], w)
		}
	}
}

func TestMakeFileIsNotEvaluated(t *testing.T) {
	p := projectWith(t, "Makefile", "shell.makefile")
	r := p.Recipes(context.Background())
	if len(r.Recipes) != 1 || r.Recipes[0].Name != "build" {
		t.Fatalf("got %+v", r)
	}
	if _, err := os.Stat(filepath.Join(p.Path, "evil-marker")); err == nil {
		t.Fatal("the shell call of the Makefile ran")
	}
}

func TestJustRecipes(t *testing.T) {
	if _, err := exec.LookPath("just"); err != nil {
		t.Skip("just is not installed")
	}
	p := projectWith(t, "justfile", "shop.justfile")
	r := p.Recipes(context.Background())
	want := []Recipe{
		{Source: "just", Name: "build", Params: "target=all +files=main", Description: "Build the shop"},
		{Source: "just", Name: "check", Params: "*args", Description: "Run the checks"},
		{Source: "just", Name: "plain"},
	}
	if len(r.Notes) != 0 || len(r.Recipes) != len(want) {
		t.Fatalf("got %+v", r)
	}
	for i, w := range want {
		if r.Recipes[i] != w {
			t.Errorf("recipe %d: got %+v, want %+v", i, r.Recipes[i], w)
		}
	}
	if _, err := os.Stat(filepath.Join(p.Path, "evil-marker")); err == nil {
		t.Fatal("a recipe of the justfile ran")
	}
}

func TestJustMissingAndBroken(t *testing.T) {
	p := projectWith(t, "justfile", "shop.justfile")
	t.Setenv("PATH", t.TempDir())
	r := p.Recipes(context.Background())
	if len(r.Recipes) != 0 || len(r.Notes) != 1 || r.Notes[0] != (Note{Source: "just", Reason: NoteMissing}) {
		t.Fatalf("missing just: got %+v", r)
	}
}

func TestJustBroken(t *testing.T) {
	if _, err := exec.LookPath("just"); err != nil {
		t.Skip("just is not installed")
	}
	dir := mkProject(t, "broken")
	put(t, dir, "justfile", "build: missing-recipe\n")
	r := Project{Path: dir}.Recipes(context.Background())
	if len(r.Notes) != 1 || r.Notes[0].Reason != NoteUnreadable {
		t.Fatalf("got %+v", r)
	}
}
