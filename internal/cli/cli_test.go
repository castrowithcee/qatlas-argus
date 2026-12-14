package cli

import (
	"os"
	"path/filepath"

	"bytes"
	"encoding/json"
	"github.com/spf13/cobra"
	"strings"
	"testing"
)

func run(t *testing.T, args ...string) (int, string, string) {
	t.Helper()
	var out, errOut bytes.Buffer
	code := Run(args, &out, &errOut)
	return code, out.String(), errOut.String()
}

func TestVersion(t *testing.T) {
	code, out, _ := run(t, "version")
	if code != 0 || !strings.Contains(out, "qargus "+version) {
		t.Fatalf("code %d, output %q", code, out)
	}
	code, out, _ = run(t, "--output", "json", "version")
	var got map[string]string
	if err := json.Unmarshal([]byte(out), &got); code != 0 || err != nil || got["version"] != version {
		t.Fatalf("code %d, output %q, err %v", code, out, err)
	}
}

func TestHelpListsTopic(t *testing.T) {
	code, out, _ := run(t, "help")
	if code != 0 || !strings.Contains(out, "qargus") {
		t.Fatalf("code %d, output %q", code, out)
	}
}

func TestManpageToStdout(t *testing.T) {
	code, out, errOut := run(t, "manpage")
	if code != 0 || !strings.Contains(out, ".TH") || !strings.Contains(out, "qargus") {
		t.Fatalf("code %d, output %.200q, stderr %q", code, out, errOut)
	}
}

func TestUnknownCommandIsUsageError(t *testing.T) {
	if code, _, _ := run(t, "nope"); code != 2 {
		t.Fatalf("code %d, want 2", code)
	}
}

func TestRunCommandsOnlyUnderTest(t *testing.T) {
	for _, name := range []string{"recipes", "status", "queue", "history", "log", "result", "budget"} {
		if code, _, _ := run(t, name); code != 2 {
			t.Errorf("qargus %s: code %d, want 2", name, code)
		}
		if code, _, _ := run(t, "test", name, "--help"); code != 0 {
			t.Errorf("qargus test %s --help: code %d, want 0", name, code)
		}
	}
}

func TestManpageTree(t *testing.T) {
	root := &cobra.Command{Use: "demo", Short: "Demo tool"}
	root.PersistentFlags().Bool("dry-run", false, "Do nothing")
	root.AddCommand(&cobra.Command{Use: "go", Short: ".starts with a dot \\ and 'x", Run: func(*cobra.Command, []string) {}})
	dir := t.TempDir()
	if err := manpageTree(root, dir); err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(filepath.Join(dir, "demo.1"))
	if err != nil {
		t.Fatal(err)
	}
	page := string(b)
	for _, want := range []string{`.TH "DEMO" "1"`, "demo go", `\-\-dry\-run`, `\&.starts with a dot \e and 'x`} {
		if !strings.Contains(page, want) {
			t.Errorf("page lacks %q:\n%s", want, page)
		}
	}
	for _, l := range strings.Split(page, "\n") {
		if strings.HasPrefix(l, ".starts") {
			t.Errorf("line starts a request: %q", l)
		}
	}
}

func TestDefaultActionStartsInteractiveOrShowsHelp(t *testing.T) {
	var out, errOut bytes.Buffer
	started := false
	if code := RunWith(nil, &out, &errOut, func() error { started = true; return nil }); code != 0 || !started {
		t.Fatalf("code %d, started %v", code, started)
	}
	out.Reset()
	if code := RunWith(nil, &out, &errOut, nil); code != 0 || !strings.Contains(out.String(), "Usage") {
		t.Fatalf("code %d, output %q", code, out.String())
	}
}
