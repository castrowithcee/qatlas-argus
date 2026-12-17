package cli

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestProjectCleanupRecipeIsSetShownAndRemoved(t *testing.T) {
	if _, err := exec.LookPath("make"); err != nil {
		t.Skip("make is not installed")
	}
	dir := setup(t)
	if err := os.WriteFile(filepath.Join(dir, "Makefile"), []byte("down:\n\t@true\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	run(t, "project", "add", dir)
	if _, out, _ := run(t, "--output", "json", "project", "show", "shop"); !strings.Contains(out, `"cleanup_recipe":""`) {
		t.Fatalf("not empty by default: %s", out)
	}
	code, out, errOut := run(t, "--output", "json", "project", "set", "shop", "--cleanup-recipe", "down")
	if r := decodeRun(t, out); code != 0 || r["cleanup_recipe"] != "down" {
		t.Fatalf("set: code %d, out %q, err %q", code, out, errOut)
	}
	if _, out, _ := run(t, "--output", "json", "project", "show", "shop"); !strings.Contains(out, `"cleanup_recipe":"down"`) {
		t.Fatalf("show: %s", out)
	}
	for _, bad := range []string{"-x", "missing"} {
		if code, _, _ := run(t, "project", "set", "shop", "--cleanup-recipe", bad); code != 2 {
			t.Fatalf("%q: code %d, want 2", bad, code)
		}
	}
	run(t, "project", "set", "shop", "--cleanup-recipe", "")
	if _, out, _ := run(t, "--output", "json", "project", "show", "shop"); !strings.Contains(out, `"cleanup_recipe":""`) {
		t.Fatalf("not removed: %s", out)
	}
}
