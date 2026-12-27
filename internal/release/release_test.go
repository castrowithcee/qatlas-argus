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

func TestOlderComparesTheVersionInTheArchiveName(t *testing.T) {
	for _, c := range []struct {
		offered, running string
		older            bool
	}{
		{"v1.2.3", "v1.2.3", false}, {"v1.2.4", "v1.2.3", false}, {"v1.10.0", "v1.9.9", false}, {"v1.9.9", "v1.10.0", true},
		{"v1.2.3-rc.2", "v1.2.3", true}, {"v1.2.3", "v1.2.3-rc.2", false}, {"v1.2.3-rc.2", "v1.2.3-rc.10", true}, {"v0.9.0", "v1.0.0", true},
	} {
		if older, err := Older(ArchiveName(c.offered), c.running); err != nil || older != c.older {
			t.Errorf("%s over %s: %v, %v", c.offered, c.running, older, err)
		}
	}
	for _, c := range [][2]string{{ArchiveName("v1.2.3"), "dev"}, {ArchiveName("v1.2.3"), ""}, {"", "v1.2.3"}, {"qargus_v1.2.3.tar.gz", "v1.2.3"},
		{ArchiveName("v1.2.03"), "v1.2.3"}, {"other_v1.2.4_linux_amd64.tar.gz", "v1.2.3"}, {ArchiveName("v99999999999999999999.0.0"), "v1.2.3"}} {
		if older, err := Older(c[0], c[1]); err == nil {
			t.Errorf("%s over %s: %v without an error", c[0], c[1], older)
		}
	}
}
