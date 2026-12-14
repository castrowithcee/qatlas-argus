package cli

import (
	"regexp"
	"strings"
	"testing"

	"github.com/castrowithcee/qatlas-argus/internal/helptopics"
)

var (
	topicCommand = regexp.MustCompile(`qargus((?: --[a-z-]+(?: [a-z]+)?)*)((?: [a-z-]+)+)`)
	topicOption  = regexp.MustCompile(`--[a-z-]+`)
)

// TestRunnerTopicNamesExistingCommands checks that every command and option the topic runner names exists.
func TestRunnerTopicNamesExistingCommands(t *testing.T) {
	text := strings.ReplaceAll(helptopics.Runner, "\n", " ")
	text = regexp.MustCompile(` +`).ReplaceAllString(text, " ")
	found := 0
	for _, m := range topicCommand.FindAllStringSubmatch(text, -1) {
		path := commandPath(t, strings.Fields(m[2]))
		if path == nil {
			continue
		}
		found++
		code, help, _ := run(t, append(path, "--help")...)
		if code != 0 {
			t.Errorf("qargus %s: no such command", strings.Join(path, " "))
			continue
		}
		rest := strings.TrimPrefix(m[0], "qargus")
		for _, opt := range topicOption.FindAllString(rest, -1) {
			if !strings.Contains(help, opt+" ") && !strings.Contains(help, opt+"=") {
				t.Errorf("qargus %s: no option %s", strings.Join(path, " "), opt)
			}
		}
	}
	if found < 5 {
		t.Fatalf("found %d commands in the topic", found)
	}
	for _, want := range []string{"forks", "status-command", "--commit", "--host", "same user"} {
		if !strings.Contains(strings.ToLower(text), strings.ToLower(want)) {
			t.Errorf("topic lacks %q", want)
		}
	}
	if code, out, _ := run(t, "help", "runner"); code != 0 || !strings.Contains(out, "self-hosted runner") {
		t.Errorf("qargus help runner: code %d, output %.100q", code, out)
	}
	if code, out, _ := run(t, "manpage"); code != 0 || !strings.Contains(out, "self\\-hosted runner") {
		t.Errorf("the manpage lacks the topic runner")
	}
}

// commandPath keeps the leading words of a match that name commands: up to two, as in "test run" or "help".
// It returns nil for a match that names no command, such as words of a sentence.
func commandPath(t *testing.T, words []string) []string {
	t.Helper()
	for n := min(2, len(words)); n > 0; n-- {
		path := words[:n]
		if code, _, _ := run(t, append(append([]string{}, path...), "--help")...); code == 0 && isCommand(t, path) {
			return path
		}
	}
	return nil
}

// isCommand tells a real command from a word that cobra ignores as an argument of its parent.
func isCommand(t *testing.T, path []string) bool {
	_, help, _ := run(t, append(append([]string{}, path...), "--help")...)
	return strings.Contains(help, "qargus "+strings.Join(path, " "))
}
