// Command pty runs a program at a pseudo-terminal and types an answer for each prompt, for the scenario.
//
//	pty [<prompt> <answer>]... -- <program> [<argument>...]
//
// It prints what the program showed and ends with its exit code. A prompt that ends with a colon reads a secret, so
// its answer is typed only once the terminal echoes nothing.
package main

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/castrowithcee/qatlas-kit/ptytest"
)

func main() {
	code, err := run(os.Args[1:])
	if err != nil {
		fmt.Fprintln(os.Stderr, "pty:", err)
		code = 100
	}
	os.Exit(code)
}

func run(args []string) (int, error) {
	i := slices.Index(args, "--")
	if i < 0 || i%2 != 0 || len(args) == i+1 {
		return 0, errors.New("usage: pty [<prompt> <answer>]... -- <program> [<argument>...]")
	}
	path, err := exec.LookPath(args[i+1])
	if err != nil {
		return 0, err
	}
	// Wide, so that no line is wrapped.
	t, err := ptytest.Start(ptytest.Command{Path: path, Args: args[i+2:], Env: os.Environ(),
		Size: ptytest.Size{Columns: 200, Rows: 50}})
	if err != nil {
		return 0, err
	}
	defer t.Close()
	defer func() { fmt.Print(t.Output()) }()
	scale, err := strconv.Atoi(os.Getenv("TEST_TIME_SCALE"))
	if err != nil || scale < 1 {
		scale = 1
	}
	limit, seen := time.Duration(scale)*time.Minute, 0
	for j := 0; j < i; j += 2 {
		prompt := args[j]
		if err := t.WaitFor(limit, func(out string) bool { return strings.Contains(out[seen:], prompt) }); err != nil {
			return 0, fmt.Errorf("no prompt %q: %w", prompt, err)
		}
		seen += strings.Index(t.Output()[seen:], prompt) + len(prompt)
		if strings.HasSuffix(prompt, ":") {
			err := t.WaitFor(limit, func(string) bool {
				echo, err := t.Echo()
				return err != nil || !echo // Windows cannot tell
			})
			if err != nil {
				return 0, fmt.Errorf("the input of %q is shown: %w", prompt, err)
			}
		}
		if _, err := t.Write([]byte(args[j+1] + "\r")); err != nil {
			return 0, err
		}
	}
	return t.Wait(limit)
}
