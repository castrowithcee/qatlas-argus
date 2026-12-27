package cli

import (
	"context"
	"errors"
	"os"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/castrowithcee/qatlas-kit/cli"
	"github.com/castrowithcee/qatlas-kit/cobracli"
	"github.com/castrowithcee/qatlas-kit/output"
)

// fakeLinger is fakeSystemd with a login manager that leaves lingering to an administrator, or allows it, and a sudo
// that turns it on unless it fails. It returns what turned lingering on or tried to.
func fakeLinger(t *testing.T, allows bool, fail error) *fakeProvision {
	t.Helper()
	if os.Getuid() == 0 {
		t.Skip("root needs no sudo")
	}
	fakeSystemd(t, 0)
	on, f, inner := false, &fakeProvision{fail: fail}, daemonHost.Run
	f.done = func() { on = fail == nil }
	f.use(t)
	daemonHost.Run = func(ctx context.Context, name string, args ...string) ([]byte, error) {
		switch {
		case name != "loginctl":
			return inner(ctx, name, args...)
		case slices.Contains(args, "enable-linger") && !allows:
			return nil, errRefused
		case slices.Contains(args, "enable-linger"):
			f.did, on = append(f.did, name+" "+strings.Join(args, " ")), true
			return nil, nil
		case on:
			return []byte("Linger=yes\n"), nil
		}
		return []byte("Linger=no\n"), nil
	}
	return f
}

// answer puts a person at the terminal who answers the question; it counts the questions.
func answer(t *testing.T, yes bool) *int {
	t.Helper()
	oldTerminal, oldConfirm, asked := atTerminal, confirmLinger, 0
	t.Cleanup(func() { atTerminal, confirmLinger = oldTerminal, oldConfirm })
	atTerminal = func() bool { return true }
	confirmLinger = func(*cobracli.Gate) error {
		asked++
		if yes {
			return nil
		}
		return &cli.Failure{Code: output.CodeConfirmationDeclined}
	}
	return &asked
}

func TestServiceInstallTurnsLingeringOnAfterAYes(t *testing.T) {
	id := strconv.Itoa(os.Getuid())
	t.Run("refused by the system", func(t *testing.T) {
		f, asked := fakeLinger(t, false, nil), answer(t, true)
		code, out, errOut := run(t, "service", "install")
		if code != 0 || *asked != 1 || !slices.Equal(f.did, []string{"sudo loginctl enable-linger " + id}) || strings.Contains(out, "enable-linger") {
			t.Fatalf("code %d, asked %d, ran %v, out %q, err %q", code, *asked, f.did, out, errOut)
		}
		// Lingering is on now, so nothing is asked.
		if code, _, _ := run(t, "service", "install"); code != 0 || *asked != 1 || len(f.did) != 1 {
			t.Fatalf("again: code %d, asked %d, ran %v", code, *asked, f.did)
		}
	})
	t.Run("allowed by the system", func(t *testing.T) {
		f := fakeLinger(t, true, nil)
		code, out, errOut := run(t, "--output", "json", "service", "install", "--confirm")
		if code != 0 || decodeService(t, out)["linger"] != true || !slices.Equal(f.did, []string{"loginctl --no-ask-password enable-linger " + id}) {
			t.Fatalf("code %d, ran %v, out %q, err %q", code, f.did, out, errOut)
		}
	})
}

func TestServiceInstallLeavesLingeringOffWithoutAYes(t *testing.T) {
	check := func(t *testing.T, f *fakeProvision, args ...string) {
		t.Helper()
		code, out, errOut := run(t, append([]string{"--output", "json"}, args...)...)
		st := decodeService(t, out)
		if code != 0 || len(f.did) != 0 || st["installed"] != true || st["linger"] != false ||
			!strings.Contains(st["hint"].(string), "`loginctl enable-linger`") {
			t.Fatalf("%v: code %d, ran %v, out %q, err %q", args, code, f.did, out, errOut)
		}
	}
	t.Run("nobody to ask", func(t *testing.T) {
		f := fakeLinger(t, true, nil)
		check(t, f, "service", "install")
		check(t, f, "--agent", "service", "install")
	})
	t.Run("an agent at a terminal", func(t *testing.T) {
		f, asked := fakeLinger(t, true, nil), answer(t, true)
		check(t, f, "--agent", "service", "install")
		if *asked != 0 {
			t.Fatal("an agent was asked")
		}
	})
	t.Run("a no", func(t *testing.T) {
		f, asked := fakeLinger(t, true, nil), answer(t, false)
		if code, out, errOut := run(t, "service", "install"); code != 0 || *asked != 1 || len(f.did) != 0 || !strings.Contains(out, "loginctl enable-linger") {
			t.Fatalf("code %d, asked %d, ran %v, out %q, err %q", code, *asked, f.did, out, errOut)
		}
	})
}

func TestServiceInstallSucceedsWhereSudoCannotAsk(t *testing.T) {
	id := strconv.Itoa(os.Getuid())
	f := fakeLinger(t, false, errors.New("a password is required"))
	code, out, errOut := run(t, "--output", "json", "service", "install", "--confirm")
	st := decodeService(t, out)
	if code != 0 || !slices.Equal(f.did, []string{"sudo -n loginctl enable-linger " + id}) || st["installed"] != true ||
		st["linger"] != false || !strings.Contains(st["hint"].(string), "`sudo loginctl enable-linger "+id+"`") || !strings.Contains(errOut, "a password is required") {
		t.Fatalf("code %d, ran %v, out %q, err %q", code, f.did, out, errOut)
	}
}
