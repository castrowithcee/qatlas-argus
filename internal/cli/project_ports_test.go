package cli

import (
	"strings"
	"testing"
)

func TestProjectPortsAreSetShownAndRefusedAboveTen(t *testing.T) {
	dir := setup(t)
	run(t, "project", "add", dir)
	if _, out, _ := run(t, "--output", "json", "project", "show", "shop"); !strings.Contains(out, `"ports":0`) {
		t.Fatalf("show before: %s", out)
	}
	code, out, errOut := run(t, "--output", "json", "project", "set", "shop", "--ports", "2")
	if r := decodeRun(t, out); code != 0 || r["ports"] != float64(2) {
		t.Fatalf("set: code %d, out %q, err %q", code, out, errOut)
	}
	if _, out, _ := run(t, "--output", "json", "project", "show", "shop"); !strings.Contains(out, `"ports":2`) {
		t.Fatalf("show: %s", out)
	}
	for _, bad := range []string{"11", "-1"} {
		if code, _, errOut := run(t, "project", "set", "shop", "--ports", bad); code == 0 || !strings.Contains(errOut, "0 to 10") {
			t.Fatalf("%s: code %d, err %q", bad, code, errOut)
		}
	}
	run(t, "project", "set", "shop", "--ports", "0")
	if _, out, _ := run(t, "--output", "json", "project", "show", "shop"); !strings.Contains(out, `"ports":0`) {
		t.Fatalf("not cleared: %s", out)
	}
}

func TestPortsHelpShowsThePatternAndTheRace(t *testing.T) {
	code, out, _ := run(t, "help", "ports")
	for _, want := range []string{"${QARGUS_PORT_1:-3000}", "remaining race", "QARGUS_PORT_<n>"} {
		if code != 0 || !strings.Contains(out, want) {
			t.Fatalf("help ports lacks %q (code %d): %s", want, code, out)
		}
	}
}
