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
	// topicProse are the words after "qargus" in the sentences of the topic that name no command, such as the
	// key run: after the name of a workflow step "Test with qargus".
	topicProse = map[string]bool{"itself": true, "can": true, "needs": true, "refuses": true, "run": true, "service": true}
)

// TestRunnerTopicNamesExistingCommands checks that every command, help topic and option the topic runner names
// exists, and that the topic is in the help and the manual page.
func TestRunnerTopicNamesExistingCommands(t *testing.T) {
	text := regexp.MustCompile(`\s+`).ReplaceAllString(helptopics.Runner, " ")
	found := 0
	for _, m := range topicCommand.FindAllStringSubmatch(text, -1) {
		if words := strings.Fields(m[2]); !topicProse[words[0]] {
			found++
			checkTopicCommand(t, m[0], words)
		}
	}
	if found < 6 {
		t.Fatalf("found %d commands in the topic", found)
	}
	for _, want := range []string{"from forks", "help status-command", "--commit", "--host", "same user"} {
		if !strings.Contains(text, want) {
			t.Errorf("topic lacks %q", want)
		}
	}
	if code, out, _ := run(t, "help", "runner"); code != 0 || !strings.Contains(out, "Never run workflows of pull requests") {
		t.Errorf("qargus help runner: code %d, output %.100q", code, out)
	}
	if code, out, _ := run(t, "manpage"); code != 0 || !strings.Contains(out, "Never run workflows of pull requests") {
		t.Errorf("the manual page lacks the text of the topic runner")
	}
}

// checkTopicCommand checks that the command or help topic of one mention exists and takes its options.
func checkTopicCommand(t *testing.T, mention string, words []string) {
	t.Helper()
	if words[0] == "help" {
		if code, out, _ := run(t, "help", words[1]); code != 0 || !strings.Contains(out, "\n") {
			t.Errorf("qargus help %s: no such help topic", words[1])
		}
		return
	}
	path, help := commandPath(t, words)
	if path == nil {
		t.Errorf("%q names no command", mention)
		return
	}
	for _, opt := range topicOption.FindAllString(mention, -1) {
		if !strings.Contains(help, opt+" ") && !strings.Contains(help, opt+"=") {
			t.Errorf("qargus %s: no option %s", strings.Join(path, " "), opt)
		}
	}
}

// commandPath returns the command the words name and its help. The words after "qargus" name a command up to
// a leaf: a command that still has subcommands must be followed by one of them, so a mistyped subcommand fails.
func commandPath(t *testing.T, words []string) ([]string, string) {
	t.Helper()
	var path []string
	help := ""
	for _, w := range words {
		next := append(append([]string{}, path...), w)
		code, out, _ := run(t, append(next, "--help")...)
		if code != 0 || !strings.Contains(out, "qargus "+strings.Join(next, " ")) {
			break
		}
		path, help = next, out
		if !strings.Contains(out, "Available Commands") {
			return path, help
		}
	}
	if path == nil || strings.Contains(help, "Available Commands") {
		return nil, ""
	}
	return path, help
}
