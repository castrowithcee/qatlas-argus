# update: a development build refuses to update; a release build installs a newer signed release from a local
# fake release server, and the installed program is the new one.
section_update() {
	out=$("$qargus" update --yes 2>&1) && fail "update succeeded in a development build"
	case $out in *"development build"*) ;; *) fail "update in a development build said: $out" ;; esac

	d=$work/update
	exe=$(go env GOEXE)
	pkg=github.com/castrowithcee/qatlas-argus/internal
	mkdir -p "$d/bin"
	(cd "$root" && go build -o "$d/fakerelease$exe" ./e2e/fakerelease)
	pub=$("$d/fakerelease$exe" key "$d/keys") || fail "no test key"
	# The test key and the API from the environment exist only in a build made with these flags.
	build() { (cd "$root" && go build -ldflags "-X $pkg/cli.version=$1 -X '$pkg/release.testKeyLines=$pub'" -o "$2" .); }
	build v0.1.1 "$d/new$exe"
	build v0.1.0 "$d/bin/qargus$exe"

	old=$d/bin/qargus$exe
	fake() { "$d/fakerelease$exe" serve "$d/keys" "$d/new$exe" v0.1.1 -- "$@"; }
	out=$(fake "$old" --output json update --check) || fail "update --check failed"
	case $out in *'"version":"v0.1.1"'* | *'"version": "v0.1.1"'*) ;; *) fail "update --check said: $out" ;; esac
	[ "$("$old" version)" = "qargus v0.1.0" ] || fail "update --check changed the installed program"

	fake "$old" update --yes >/dev/null || fail "update failed"
	[ "$("$old" version)" = "qargus v0.1.1" ] || fail "the installed program is not the new release"
	out=$(fake "$old" update --yes) || fail "second update failed"
	case $out in *"up to date"*) ;; *) fail "second update said: $out" ;; esac
}
