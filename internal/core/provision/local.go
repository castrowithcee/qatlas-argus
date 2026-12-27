package provision

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"strings"
	"syscall"
	"time"
	"unicode"
)

// Local runs the steps on this machine. Where ask holds they get the terminal of this process, so an interface that
// draws on it hands it over first; else they get no terminal and no input.
func Local(ask func() bool) Runner {
	return Runner{
		Ask: ask,
		Query: func(ctx context.Context, argv []string) ([]byte, error) {
			return command(ctx, argv).Output()
		},
		Change: func(ctx context.Context, argv []string) error {
			cmd := command(ctx, argv)
			if ask() {
				// The files themselves and no copy, so that what a person types never passes through this process.
				cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stderr, os.Stderr
				if err := cmd.Run(); err != nil {
					return fmt.Errorf("`%s`: %w", strings.Join(argv, " "), err)
				}
				return nil
			}
			detach(cmd)
			out, err := cmd.CombinedOutput()
			if err != nil {
				return fmt.Errorf("`%s`: %w%s", strings.Join(argv, " "), err, lastLine(out))
			}
			return nil
		},
	}
}

func command(ctx context.Context, argv []string) *exec.Cmd {
	cmd := exec.CommandContext(ctx, argv[0], argv[1:]...)
	// A killed sudo could not turn the echo of the terminal on again. Windows only knows killing.
	if runtime.GOOS != "windows" {
		cmd.Cancel = func() error { return cmd.Process.Signal(syscall.SIGTERM) }
	}
	cmd.WaitDelay = 5 * time.Second
	return cmd
}

// lastLine is the last line of the output of a failed program without control characters, as it names the reason.
func lastLine(out []byte) string {
	lines := bytes.FieldsFunc(out, func(r rune) bool { return r == '\n' || r == '\r' })
	for i := len(lines) - 1; i >= 0; i-- {
		line := strings.TrimSpace(strings.Map(func(r rune) rune {
			if unicode.IsControl(r) {
				return -1
			}
			return r
		}, string(lines[i])))
		if line != "" {
			return ": " + string([]rune(line)[:min(len([]rune(line)), 300)])
		}
	}
	return ""
}
