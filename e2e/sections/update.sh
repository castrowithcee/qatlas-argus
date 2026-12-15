# update: a development build refuses to update; a release build installs a newer signed release from a local
# fake release server, and the installed program is the new one.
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

	fake "$old" update --yes >/dev/null || fail "update failed"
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
