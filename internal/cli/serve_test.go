package cli

import (
	"errors"
	"runtime"
	"strings"
	"testing"

	"github.com/castrowithcee/qatlas-kit/cli"

	"github.com/castrowithcee/qatlas-argus/internal/service"
)

func TestServeHelpNamesTheSSHTunnel(t *testing.T) {
	code, out, _ := run(t, "serve", "--help")
	if code != 0 || !strings.Contains(out, "ssh -N -L") || !strings.Contains(out, "serve.sock") {
		t.Fatalf("code %d, help %q", code, out)
	}
}

func TestServeFailuresHaveANextStep(t *testing.T) {
	for _, err := range []error{service.ErrRestart, service.ErrRunning, service.ErrUnsupported} {
		var f *cli.Failure
		if !errors.As(serveFailure(err), &f) || f.NextStep == "" || !errors.Is(f, err) {
			t.Errorf("%v: got %#v", err, serveFailure(err))
		}
	}
}

func TestServeIsNotSupportedOffLinux(t *testing.T) {
	if runtime.GOOS == "linux" {
		t.Skip("the service runs on Linux")
	}
	code, _, errOut := run(t, "serve")
	if code == 0 || !strings.Contains(errOut, "not supported on this system") {
		t.Fatalf("code %d, stderr %q", code, errOut)
	}
}
