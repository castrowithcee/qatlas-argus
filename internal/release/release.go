// Package release holds the identity qargus trusts for its releases: the signature namespace, the public keys that
// may sign a release and the names of the release files. Verification itself lives in qatlas-kit.
package release

import (
	"fmt"
	"math"
	"os"
	"regexp"
	"runtime"
	"slices"
	"strconv"
	"strings"

	"golang.org/x/crypto/ssh"
)

const (
	// Namespace is the SSHSIG namespace every release signature is made for.
	Namespace = "qargus-release"
	// SignatureAsset is the name of the release file that holds the signature over checksums.txt.
	SignatureAsset = "checksums.txt.sig"
	// Program is the executable and the archive prefix.
	Program = "qargus"
	// ManEntry is the main manpage inside the release archive.
	ManEntry = "share/man/man1/qargus.1"
	// APIEnv replaces the release API in a test build only.
	APIEnv = "QARGUS_RELEASE_API"
	// DefaultAPI is the GitHub API base of the public repository the releases come from.
	DefaultAPI = "https://api.github.com/repos/castrowithcee/qatlas-argus"
)

// trustedKeyLines lists the public keys that may sign a release, in authorized_keys format. A successor key is
// added one release before a rotation so that installed programs already trust it. The list is fixed at build
// time. It must match .github/release-allowed-signers.
var trustedKeyLines = []string{
	"ssh-ed25519 AAAAC3NzaC1lZDI1NTE5AAAAID7C35kD1CJs5ca479uxjsVCm8apV1nbQ8HxXrs8UL6t",
}

// testKeyLines is set only with -ldflags -X, to build a program for the scenario that trusts a test key and may
// take its release API from the environment. A release build leaves it empty.
var testKeyLines string

// TrustedKeys returns the compiled-in public keys that may sign a release.
func TrustedKeys() []ssh.PublicKey {
	lines := append([]string(nil), trustedKeyLines...)
	for _, line := range strings.Split(testKeyLines, "\n") {
		if strings.TrimSpace(line) != "" {
			lines = append(lines, line)
		}
	}
	keys := make([]ssh.PublicKey, 0, len(lines))
	for _, line := range lines {
		key, _, _, _, err := ssh.ParseAuthorizedKey([]byte(line))
		if err != nil {
			panic("release: invalid compiled-in public key: " + err.Error())
		}
		keys = append(keys, key)
	}
	return keys
}

// API returns the release API base. Only a test build takes it from the environment, so that no production
// program can be pointed at another server.
func API() string {
	if v := os.Getenv(APIEnv); v != "" && testKeyLines != "" {
		return v
	}
	return DefaultAPI
}

// ArchiveName names the archive of a version for this platform, or "" where no release is built.
func ArchiveName(version string) string {
	if runtime.GOARCH != "amd64" && runtime.GOARCH != "arm64" {
		return ""
	}
	ext := ".tar.gz"
	if runtime.GOOS == "windows" {
		ext = ".zip"
	}
	return fmt.Sprintf("%s_%s_%s_%s%s", Program, version, runtime.GOOS, runtime.GOARCH, ext)
}

// versionPattern matches the versions the release workflow publishes: vX.Y.Z and vX.Y.Z-rc.N.
var versionPattern = regexp.MustCompile(`^v(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)(?:-rc\.([1-9][0-9]*))?$`)

// Older reports whether the release archive of this platform with the name holds a version older than running. It
// fails for any other name and for a running program without a release version.
func Older(archiveName, running string) (bool, error) {
	version := strings.TrimPrefix(archiveName, Program+"_")
	version, _, _ = strings.Cut(version, "_")
	offered, ok := parseVersion(version)
	if !ok || ArchiveName(version) != archiveName {
		return false, fmt.Errorf("%q is not a release archive of this platform", archiveName)
	}
	current, ok := parseVersion(running)
	if !ok {
		return false, fmt.Errorf("the running version %q is not a release", running)
	}
	return slices.Compare(offered[:], current[:]) < 0, nil
}

// parseVersion returns major, minor, patch and candidate; a release counts as newer than all its candidates.
func parseVersion(version string) (parts [4]uint64, ok bool) {
	m := versionPattern.FindStringSubmatch(version)
	if m == nil {
		return parts, false
	}
	for i, digits := range m[1:] {
		if digits == "" {
			parts[i] = math.MaxUint64
			continue
		}
		n, err := strconv.ParseUint(digits, 10, 64)
		if err != nil {
			return parts, false
		}
		parts[i] = n
	}
	return parts, true
}
