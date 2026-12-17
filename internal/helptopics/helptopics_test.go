package helptopics

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
)

// exampleScript returns the first indented script of the topic status-command that follows heading.
func exampleScript(t *testing.T, heading string) string {
	t.Helper()
	_, text, found := strings.Cut(statusCommand, heading)
	_, text, hasScript := strings.Cut(text, "\n    #!/bin/sh\n")
	if !found || !hasScript {
		t.Fatalf("no script after %q", heading)
	}
	script := "#!/bin/sh\n"
	for _, line := range strings.Split(text, "\n") {
		code, ok := strings.CutPrefix(line, "    ")
		if !ok {
			break
		}
		// The help wraps at 80 columns without a terminal, which would break a copied command.
		if len(line) > 80 {
			t.Errorf("line of the script is longer than 80 characters: %q", line)
		}
		script += code + "\n"
	}
	return script
}

// TestStatusCommandConnectExample runs the example of the topic with a stand-in for qconnect that records its
// arguments.
func TestStatusCommandConnectExample(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("the example is a shell script")
	}
	if strings.Index(statusCommand, "with Qatlas Connect (recommended") > strings.Index(statusCommand, "Alternative for GitHub with gh") {
		t.Error("the recommended example must come before the alternative")
	}
	dir := t.TempDir()
	script, record := filepath.Join(dir, "qargus-status"), filepath.Join(dir, "args")
	for path, text := range map[string]string{
		script:                         exampleScript(t, "Example for GitHub with Qatlas Connect"),
		filepath.Join(dir, "qconnect"): "#!/bin/sh\nprintf '%s\\n' \"$@\" >\"$RECORD\"\n",
	} {
		if err := os.WriteFile(path, []byte(text), 0o700); err != nil {
			t.Fatal(err)
		}
	}
	const commit = "0123456789abcdef0123456789abcdef01234567"
	const recipe = `check $(exit 1) "a  b" *`
	description := "qargus: " + recipe + strings.Repeat("x", 200)
	for qargus, github := range map[string]string{"queued": "pending", "running": "pending", "passed": "success", "failed": "failure",
		"cancelled": "error", "lost": "error"} {
		for _, remote := range []string{"https://github.com/example-org/shop.git", "github.com:example-org/shop.git"} {
			cmd := exec.Command("sh", script)
			cmd.Dir = dir
			cmd.Env = append(os.Environ(), "PATH="+dir+string(os.PathListSeparator)+os.Getenv("PATH"), "RECORD="+record,
				"QARGUS_STATE="+qargus, "QARGUS_COMMIT="+commit, "QARGUS_RECIPE="+recipe, "QARGUS_REMOTE_URL="+remote,
				"QARGUS_DESCRIPTION="+description)
			if out, err := cmd.CombinedOutput(); err != nil {
				t.Fatalf("%s: %v: %s", qargus, err, out)
			}
			got, err := os.ReadFile(record)
			if err != nil {
				t.Fatal(err)
			}
			want := []string{"invoke", "github.commit-statuses.create", "--connection", "example-github", "--confirm",
				"--arg", "repository=example-org/shop", "--arg", "sha=" + commit, "--arg", "state=" + github,
				"--arg", "context=qargus/" + recipe, "--arg", "description=" + description[:140]}
			if args := strings.Split(strings.TrimSuffix(string(got), "\n"), "\n"); !slices.Equal(args, want) {
				t.Errorf("%s from %s:\ngot  %q\nwant %q", qargus, remote, args, want)
			}
		}
	}
}
