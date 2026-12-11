package release

import (
	"os"
	"strings"
	"testing"
)

// TestTrustedKeysMatchAllowedSigners keeps the key in the program and the key the release workflow signs against
// the same.
func TestTrustedKeysMatchAllowedSigners(t *testing.T) {
	raw, err := os.ReadFile("../../.github/release-allowed-signers")
	if err != nil {
		t.Fatal(err)
	}
	want := Namespace + " " + trustedKeyLines[0] + "\n"
	if len(trustedKeyLines) != 1 || string(raw) != want {
		t.Fatalf("allowed signers %q, want %q", raw, want)
	}
	if len(TrustedKeys()) != 1 {
		t.Fatalf("got %d keys, want 1", len(TrustedKeys()))
	}
}

func TestAPIIgnoresEnvironmentInReleaseBuild(t *testing.T) {
	t.Setenv(APIEnv, "http://127.0.0.1:1/repos/a/b")
	if got := API(); got != DefaultAPI {
		t.Fatalf("release build took %q from the environment", got)
	}
	testKeyLines = "x"
	t.Cleanup(func() { testKeyLines = "" })
	if got := API(); !strings.HasPrefix(got, "http://127.0.0.1:1") {
		t.Fatalf("test build ignored the environment: %q", got)
	}
}
