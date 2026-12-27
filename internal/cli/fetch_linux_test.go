package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const shotRecipe = "shot:\n\t@echo png >\"$$QARGUS_FILES/shot.png\"\n"

// keptOnHost runs a recipe on the host that keeps a file and returns the ID of the run here and its summary.
func keptOnHost(t *testing.T) (string, map[string]any) {
	t.Helper()
	code, out, errOut := run(t, "--host", "ci", "--output", "json", "test", "run", "shop", "shot")
	sent := decodeRun(t, out)
	id, _ := sent["local_id"].(string)
	if code != 0 || id == "" {
		t.Fatalf("run: %d, %q, %q", code, out, errOut)
	}
	return id, sent
}

func TestFetchTheFilesOfARunOnAHost(t *testing.T) {
	farHost(t, shotRecipe)
	id, sent := keptOnHost(t)
	command := "qargus test fetch " + id
	wantFields(t, sent, map[string]any{"files_dir": nil, "files": nil, "host_files": 1.0, "host_files_bytes": 4.0,
		"host_files_fetched": false, "host_files_command": command})
	if _, out, _ := run(t, "test", "result", id); !strings.Contains(out, command) {
		t.Fatalf("result as text: %q", out)
	}
	code, out, errOut := run(t, "--output", "json", "test", "fetch", id)
	got := decodeRun(t, out)
	wantFields(t, got, map[string]any{"fetched_files": 1.0, "present_files": 0.0, "omitted": nil, "host_files_gone": false})
	dir, _ := got["files_dir"].(string)
	b, err := os.ReadFile(filepath.Join(dir, "shot.png"))
	if code != 0 || err != nil || string(b) != "png\n" {
		t.Fatalf("fetch: %d, %q, %v", code, errOut, err)
	}
	if code, out, errOut = run(t, "test", "fetch", id); code != 0 {
		t.Fatalf("again as text: %d, %q, %q", code, out, errOut)
	}
	_, out, _ = run(t, "--output", "json", "test", "result", id)
	wantFields(t, decodeRun(t, out), map[string]any{"files_dir": dir, "host_files_fetched": true, "host_files_command": nil})
}

func wantFields(t *testing.T, got, want map[string]any) {
	t.Helper()
	for name, v := range want {
		if got[name] != v {
			t.Errorf("%s is %v, not %v", name, got[name], v)
		}
	}
}

func TestFetchRefusalsAndAHostThatIsOff(t *testing.T) {
	off := farHost(t, shotRecipe)
	id, _ := keptOnHost(t)
	off()
	if code, _, errOut := run(t, "test", "fetch", id); code == 0 || !strings.Contains(errOut, "qargus serve") {
		t.Fatalf("host off: %d, %q", code, errOut)
	}
}

func TestFetchOfARunOfThisMachineIsRefused(t *testing.T) {
	makeProject(t)
	_, out, _ := run(t, "--output", "json", "test", "run", "shop", "green")
	id, _ := decodeRun(t, out)["id"].(string)
	if code, _, errOut := run(t, "test", "fetch", id); code == 0 || !strings.Contains(errOut, "ran on this machine") {
		t.Fatalf("%d, %q", code, errOut)
	}
}

// A file beyond the limit of this machine is left out, said so and no failure.
func TestFetchSaysWhatItLeftOut(t *testing.T) {
	farHost(t, "big:\n\t@head -c 2000000 /dev/zero >\"$$QARGUS_FILES/big\"\n")
	code, out, errOut := run(t, "--host", "ci", "--output", "json", "test", "run", "shop", "big")
	id, _ := decodeRun(t, out)["local_id"].(string)
	if code != 0 || id == "" {
		t.Fatalf("run: %d, %q", code, errOut)
	}
	if code, _, errOut := run(t, "retention", "set", "--files", "1"); code != 0 {
		t.Fatal(errOut)
	}
	code, out, errOut = run(t, "--output", "json", "test", "fetch", id)
	list, _ := decodeRun(t, out)["omitted"].([]any)
	if code != 0 || len(list) != 1 || !strings.Contains(errOut, "left out 1 file (") {
		t.Fatalf("%d, %q, %q", code, out, errOut)
	}
}
