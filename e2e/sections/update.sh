# update: a development build refuses to update; a release build installs a newer signed release from a local
# fake release server, and the installed program is the new one, which names the
# problems it finds.
section_update() {
	out=$("$qargus" update --yes 2>&1) && fail "update succeeded in a development build"
	case $out in *"development build"*) ;; *) fail "update in a development build said: $out" ;; esac

	d=$work/update
	exe=$(go env GOEXE)
	old=$d/bin/qargus$exe
	update_build "$d" "$old"
	fake() { "$d/fakerelease$exe" serve "$d/keys" "$d/new$exe" v0.1.1 -- "$@"; }
	out=$(fake "$old" --output json update --check) || fail "update --check failed"
	case $out in *'"version":"v0.1.1"'* | *'"version": "v0.1.1"'*) ;; *) fail "update --check said: $out" ;; esac
	[ "$("$old" version)" = "qargus v0.1.0" ] || fail "update --check changed the installed program"

	# A status command that is missing is a problem the new release names, without failing the update.
	mkdir -p "$d/data" "$d/demo"
	printf 'green:\n\t@echo ok\n' >"$d/demo/justfile"
	export QARGUS_DATA_DIR=$d/data
	"$old" project add "$d/demo" --name update-demo >/dev/null || fail "project add update-demo"
	"$old" project set update-demo --status-command qargus-e2e-missing >/dev/null || fail "project set --status-command"

	out=$(fake "$old" --output json update --yes 2>"$d/update.err") || fail "update failed: $(cat "$d/update.err")"
	case $out in *status-command*) fail "the self-check changed the output of update: $out" ;; esac
	grep -qF 'status-command.update-demo' "$d/update.err" || fail "update does not name the problem: $(cat "$d/update.err")"
	unset QARGUS_DATA_DIR
	[ "$("$old" version)" = "qargus v0.1.1" ] || fail "the installed program is not the new release"
	out=$(fake "$old" update --yes) || fail "second update failed"
	case $out in *"up to date"*) ;; *) fail "second update said: $out" ;; esac
}

# update_build makes the fake release server and the release v0.1.1 as new in the folder $1 and the release v0.1.0
# as $2. The test key and the API from the environment exist only in a build made with these flags.
update_build() {
	exe=$(go env GOEXE)
	pkg=github.com/castrowithcee/qatlas-argus/internal
	mkdir -p "$1" "$(dirname "$2")"
	(cd "$root" && go build -o "$1/fakerelease$exe" ./e2e/fakerelease) || fail "go build fakerelease"
	pub=$("$1/fakerelease$exe" key "$1/keys") || fail "no test key"
	for v in v0.1.1 v0.1.0; do
		out=$1/new$exe
		[ "$v" = v0.1.1 ] || out=$2
		(cd "$root" && go build -ldflags "-X $pkg/cli.version=$v -X '$pkg/release.testKeyLines=$pub'" -o "$out" .) || fail "go build $v"
	done
}

# update_build_release makes the folder $1 as update_build does, and the program of the release $2 from its tag as
# $1/qargus, which can update itself to the release v0.1.1 of this version.
update_build_release() {
	update_build "$1" "$1/unused"
	git -C "$root" rev-parse -q --verify "refs/tags/$2" >/dev/null || fail "the tag $2 is missing, run: git fetch origin tag $2"
	mkdir -p "$1/src"
	git -C "$root" archive "$2" | (cd "$1/src" && tar -x) || fail "git archive $2"
	# The version number only has to be older than the one the fake release carries.
	(cd "$1/src" && go build -ldflags "-X $pkg/cli.version=v0.0.9 -X '$pkg/release.testKeyLines=$pub'" -o "$1/qargus$exe" .) ||
		fail "go build $2"
}
