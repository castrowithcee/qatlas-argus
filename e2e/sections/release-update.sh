# release-update: the release v0.3.0 records runs and updates itself to this version. Their arguments are unknown then,
# not none: its open failure stays until the recipe passes without arguments, and what it showed as passed stays so.
# On Linux the automatic runs go on too: the setting is one rule with the same effect, and no known commit runs again.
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
	release_watch_before
	(export QARGUS_DATA_DIR="$d/data"; "$d/fakerelease$exe" serve "$d/keys" "$d/new$exe" v0.1.1 -- "$old" update --yes) >/dev/null ||
		fail "the update of v0.3.0 failed"
	[ "$(rel version)" = "qargus v0.1.1" ] || fail "the installed program is not the new version"
	out=$(rel --output json git-access list) || fail "git-access list after the update"
	[ "$out" = "[]" ] || fail "Git accesses after the update: $out"

	out=$(rel --output json test history release-demo) || fail "history exited non-zero"
	case $out in *'"args":['*) fail "the runs of v0.3.0 have arguments: $out" ;; *'"args":null'*) ;; *) fail "history without arguments: $out" ;; esac
	release_failed '"recipe":"open","args":null,"state":"failed"'
	release_failed '!"recipe":"fixed"'
	rel test run release-demo open -- one >/dev/null 2>&1 || fail "open of a part failed"
	release_failed '"recipe":"open","args":null,"state":"failed"'
	: >"$d/demo/ok"
	rel test run release-demo open >/dev/null 2>&1 || fail "open failed"
	release_failed '!"recipe":"open"'
	release_watch_after
}

# release_watch_before lets the service of v0.3.0 note the branch main of a local remote.
release_watch_before() {
	[ "$(uname -s)" = Linux ] || return 0
	watch_run=$d/run
	git_user="-c user.name=Example -c user.email=example@example.invalid"
	mkdir -p "$watch_run" "$d/watched"
	git init -q --bare "$d/remote.git" || fail "git init --bare"
	printf 'show:\n\t@echo from-watch\n' >"$d/watched/Makefile"
	git -C "$d/watched" init -q -b main || fail "git init"
	git -C "$d/watched" add Makefile
	git -C "$d/watched" $git_user commit -q -m "first" || fail "git commit"
	git -C "$d/watched" remote add origin "file://$d/remote.git"
	git -C "$d/watched" push -q origin main || fail "git push"
	rel project add "$d/watched" --name watch-demo >/dev/null || fail "project add watch-demo"
	rel project set watch-demo --watch-branches main --watch-recipe show >/dev/null || fail "project set in v0.3.0"
	export QARGUS_DATA_DIR="$d/data"
	watch_start "$old"
	sleep $((1 * ${TEST_TIME_SCALE:-1}))
	watch_stop
	unset QARGUS_DATA_DIR
}

# release_watch_after pushes a commit before the new service first asks: only a service that kept the noted branch
# starts a run for it.
release_watch_after() {
	[ "$(uname -s)" = Linux ] || return 0
	out=$(rel --output json project show watch-demo) || fail "project show exited non-zero"
	case $out in *'"watch_rules":[{"branches":["main"],"recipe":"show"}]'*) ;; *) fail "the setting is not one rule: $out" ;; esac
	case $out in *'"watch_cancel_running":false'*) ;; *) fail "cancelling running runs is not off after the update: $out" ;; esac
	git -C "$d/watched" $git_user commit -q --allow-empty -m "second" || fail "git commit"
	git -C "$d/watched" push -q origin main || fail "git push"
	second=$(git -C "$d/watched" rev-parse HEAD)
	export QARGUS_DATA_DIR="$d/data"
	watch_start "$old"
	watch_wait 1 "the commit after the update"
	sleep $((1 * ${TEST_TIME_SCALE:-1}))
	[ "$(watch_runs)" -eq 1 ] || fail "expected one run after the update: $(watch_history)"
	case $(watch_history) in *'"commit":"'"$second"'"'*) ;; *) fail "the run is not on the new commit: $(watch_history)" ;; esac
	watch_stop
	unset QARGUS_DATA_DIR
}

# release_failed checks that the overview has $1, or with a leading ! that it has not.
release_failed() {
	out=$(rel --output json overview) || fail "overview exited non-zero"
	case $1 in
	'!'*) case $out in *"${1#!}"*) fail "the overview has ${1#!}: $out" ;; esac ;;
	*) case $out in *"$1"*) ;; *) fail "the overview lacks $1: $out" ;; esac ;;
	esac
}
