// Package testgit builds throwaway Git repositories for tests. It never touches the global Git configuration.
package testgit

import (
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"
)

// Env makes Git ignore every configuration file outside the repository and use an invented identity.
func Env(t *testing.T) {
	t.Helper()
	for k, v := range map[string]string{
		"GIT_CONFIG_GLOBAL": os.DevNull, "GIT_CONFIG_NOSYSTEM": "1",
		"GIT_AUTHOR_NAME": "Test Author", "GIT_AUTHOR_EMAIL": "author@example.invalid",
		"GIT_COMMITTER_NAME": "Test Author", "GIT_COMMITTER_EMAIL": "author@example.invalid",
	} {
		t.Setenv(k, v)
	}
}

// Run runs git in dir and fails the test on an error.
func Run(t *testing.T, dir string, args ...string) {
	t.Helper()
	cmd := exec.Command("git", append([]string{"-C", dir}, args...)...)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
}

// Init makes dir a repository with the branch main.
func Init(t *testing.T, dir string) {
	t.Helper()
	Env(t)
	Run(t, dir, "init", "-q", "-b", "main")
}

// Commit writes the files (name to content) into dir and commits them all with the message.
func Commit(t *testing.T, dir, message string, files map[string]string) {
	t.Helper()
	for name, text := range files {
		p := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	Run(t, dir, "add", "-A")
	// A fixed, rising date keeps the commit IDs and their order the same in every run.
	n, err := exec.Command("git", "-C", dir, "rev-list", "--count", "--all").Output()
	if err != nil {
		t.Fatal(err)
	}
	count, _ := strconv.Atoi(strings.TrimSpace(string(n)))
	date := time.Date(2026, 1, 2, 3, 4, 5+count, 0, time.UTC).Format(time.RFC3339)
	t.Setenv("GIT_AUTHOR_DATE", date)
	t.Setenv("GIT_COMMITTER_DATE", date)
	Run(t, dir, "-c", "commit.gpgsign=false", "commit", "-q", "--no-verify", "-m", message)
}

// Head is the ID of the commit dir stands on.
func Head(t *testing.T, dir string) string {
	t.Helper()
	out, err := exec.Command("git", "-C", dir, "rev-parse", "HEAD").Output()
	if err != nil {
		t.Fatal(err)
	}
	return string(out[:len(out)-1])
}
