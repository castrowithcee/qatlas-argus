package cli

import (
	"encoding/json"
	"runtime"
	"strings"
	"testing"
)

func TestServiceIsNotSupportedOffLinux(t *testing.T) {
	if runtime.GOOS == "linux" {
		t.Skip("the service runs on Linux")
	}
	for _, name := range []string{"install", "start", "stop", "restart", "remove", "status"} {
		code, _, errOut := run(t, "service", name)
		if code == 0 || !strings.Contains(errOut, "not supported on this system") {
			t.Errorf("%s: code %d, stderr %q", name, code, errOut)
		}
	}
}

func TestServiceHelpNamesLinger(t *testing.T) {
	code, out, _ := run(t, "service", "--help")
	if code != 0 || !strings.Contains(out, "loginctl enable-linger") {
		t.Fatalf("code %d, help %q", code, out)
	}
	if _, out, _ = run(t, "serve", "--help"); !strings.Contains(out, "qargus service install") {
		t.Fatalf("serve does not name the service: %q", out)
	}
}

func decodeService(t *testing.T, out string) map[string]any {
	t.Helper()
	var st map[string]any
	if err := json.Unmarshal([]byte(out), &st); err != nil {
		t.Fatalf("state %q: %v", out, err)
	}
	return st
}
