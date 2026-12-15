# release-update: the release v0.3.0 records runs and updates itself to this version. Their arguments are unknown then,
# not none: its open failure stays until the recipe passes without arguments, and what it showed as passed stays so.
section_release_update() {
	d=$work/release-update
	mkdir -p "$d/data" "$d/demo"
	update_build_release "$d" v0.3.0
	old=$d/qargus$exe
	printf 'open part="":\n    @test -n "{{part}}" || test -f ok\n\nfixed part="":\n    @test -n "{{part}}" || test -f ok\n' >"$d/demo/justfile"
	rel() { QARGUS_DATA_DIR=$d/data "$old" "$@"; }

	rel project add "$d/demo" --name release-demo >/dev/null || fail "project add release-demo"
	for recipe in open fixed; do
		expect_fail rel test run release-demo "$recipe"
	done
	rel test run release-demo fixed -- one >/dev/null 2>&1 || fail "fixed of a part failed in v0.3.0"
	(export QARGUS_DATA_DIR="$d/data"; "$d/fakerelease$exe" serve "$d/keys" "$d/new$exe" v0.1.1 -- "$old" update --yes) >/dev/null ||
		fail "the update of v0.3.0 failed"
	[ "$(rel version)" = "qargus v0.1.1" ] || fail "the installed program is not the new version"

	out=$(rel --output json test history release-demo) || fail "history exited non-zero"
	case $out in *'"args":['*) fail "the runs of v0.3.0 have arguments: $out" ;; *'"args":null'*) ;; *) fail "history without arguments: $out" ;; esac
	release_failed '"recipe":"open","args":null,"state":"failed"'
	release_failed '!"recipe":"fixed"'
	rel test run release-demo open -- one >/dev/null 2>&1 || fail "open of a part failed"
	release_failed '"recipe":"open","args":null,"state":"failed"'
	: >"$d/demo/ok"
	rel test run release-demo open >/dev/null 2>&1 || fail "open failed"
	release_failed '!"recipe":"open"'
}

# release_failed checks that the overview has $1, or with a leading ! that it has not.
release_failed() {
	out=$(rel --output json overview) || fail "overview exited non-zero"
	case $1 in
	'!'*) case $out in *"${1#!}"*) fail "the overview has ${1#!}: $out" ;; esac ;;
	*) case $out in *"$1"*) ;; *) fail "the overview lacks $1: $out" ;; esac ;;
	esac
}
