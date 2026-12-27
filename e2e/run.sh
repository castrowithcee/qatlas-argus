#!/bin/sh
# Scenario: runs the built qargus against the example projects in e2e/projects, in sections.
# Usage: e2e/run.sh [section...]   named sections plus the ones they need; none named runs every section.
# Runs with an isolated home and needs no network, ports or privileges. Only the section service uses the real home,
# and only in CI. Intended to run there via `just test-e2e`.
set -eu

here=$(cd "$(dirname "$0")" && pwd)
root=$(cd "$here/.." && pwd)

fail() {
	printf 'e2e: FAIL: %s\n' "$*" >&2
	exit 1
}

# expect_fail runs a command that must exit non-zero.
expect_fail() {
	if "$@" >/dev/null 2>&1; then fail "expected failure: $*"; fi
}

# shellcheck source=sections.sh
. "$here/sections.sh"

# Resolve the selection before building, so a wrong name stops early.
selected=$(sections_select "$@") || exit 1

work=$(mktemp -d "${TMPDIR:-/tmp}/qargus-e2e.XXXXXX")
trap 'host_stop; offload_stop; watch_stop; service_cleanup; vault_stop; rm -rf "$work"' EXIT INT TERM
# The Windows program needs a path it understands.
case $(uname -s) in MINGW* | MSYS* | CYGWIN*) work=$(cygpath -m "$work") ;; esac

mkdir -p "$work/bin"
qargus=$work/bin/qargus$(go env GOEXE)
(cd "$root" && go build -o "$qargus" .)

# Isolated home: nothing of the real one is read or written. Set after the build, which needs the real Go caches;
# sections that build again keep using them, so they neither download modules nor fill the isolated home.
export GOMODCACHE=$(go env GOMODCACHE) GOCACHE=$(go env GOCACHE)
real_home=$HOME
home=$work/home
mkdir -p "$home"
export HOME=$home USERPROFILE=$home APPDATA=$home/appdata LOCALAPPDATA=$home/localappdata \
	XDG_CONFIG_HOME=$home/config XDG_DATA_HOME=$home/data XDG_STATE_HOME=$home/state XDG_CACHE_HOME=$home/cache
projects=$here/projects

for name in $selected; do
	printf 'e2e: section %s\n' "$name"
	"section_$(printf '%s' "$name" | tr - _)"
done
printf 'e2e: ok (%s)\n' "$selected"
