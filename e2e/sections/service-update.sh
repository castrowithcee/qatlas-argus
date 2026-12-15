# service-update: `qargus update` lets the service that systemd runs finish its running and its waiting test before it
# restarts with the new version, also back to an older one. Meanwhile it refuses new tests; a commit that comes then
# is tested after the restart. A service started by hand is only named. Runs where the section service runs.
section_service_update() {
	service_prepare service-update || return 0
	d=$work/service-update
	mkdir -p "$d"
	update_build "$d" "$d/old"
	cp "$d/old" "$service_exe"
	printf 'slow:\n\t@echo slow started; until [ -e %s ]; do sleep 0.2; done\n\ngreen:\n\t@echo all good\n' "$d/go" >"$work/service-demo/Makefile"
	svc project add "$work/service-demo" --name update-demo >/dev/null || fail "project add update-demo"
	svc test budget set --runs 1 >/dev/null || fail "budget set"
	service_update_watched

	service_ctl set-environment QARGUS_TEST_WATCH_INTERVAL=200
	svc service install >/dev/null || fail "service install"
	svc service start >/dev/null || fail "service start: $(service_journal)"
	svc host add own "$service_sock" >/dev/null || fail "host add own"
	sleep $((1 * ${TEST_TIME_SCALE:-1}))
	svc --output json --host own test run update-demo slow >"$d/slow.out" 2>"$d/slow.err" &
	slow=$!
	service_until "the running test" grep -q "slow started" "$d/slow.err"
	svc --output json --host own test run update-demo green >"$d/green.out" 2>"$d/green.err" &
	green=$!
	service_until "the waiting test" service_status_has '"tests":2'

	# The running test ends only once the file exists, so the update did not wait for it.
	service_has "$(service_update new v0.1.1)" '"service":"restarts"'
	service_until "the pending restart" service_status_has '"restart_pending":true'
	service_status_has '"version":"v0.1.0"' || fail "the service restarted before its tests were done"
	code=0
	out=$(svc --host own test run update-demo green 2>&1) || code=$?
	[ "$code" -ne 0 ] || fail "the service took a new test while it waits for its restart"
	service_has "$out" "restarts after an update"
	service_has "$(svc --output json --host own test status)" '"recipe":"slow"'
	git -C "$d/clone" $service_git commit -q --allow-empty -m "second" || fail "git commit"
	git -C "$d/clone" push -q origin main || fail "git push"
	sleep $((1 * ${TEST_TIME_SCALE:-1}))
	[ "$(svc --output json test history update-watch)" = "[]" ] || fail "the service asked a remote while it waits for its restart"

	touch "$d/go"
	wait "$slow" || fail "the running test did not pass: $(cat "$d/slow.out" "$d/slow.err")"
	wait "$green" || fail "the waiting test did not pass: $(cat "$d/green.out" "$d/green.err")"
	service_has "$(cat "$d/slow.out")" '"state":"passed"'
	service_has "$(cat "$d/green.out")" '"state":"passed"'
	service_until "the new version" service_status_has '"version":"v0.1.1"'
	service_status_has '"restart_pending":false' || fail "the new service still waits for a restart"
	service_until "the test of the commit" service_update_tested

	service_has "$(service_update old v0.1.0)" '"service":"restarts"'
	service_until "the older version, at once without tests" service_status_has '"version":"v0.1.0"'

	svc service remove >/dev/null || fail "service remove"
	svc_exec serve >/dev/null 2>"$d/hand.err" &
	service_hand=$!
	service_until "qargus serve to answer" service_status_has '"by_hand":true'
	service_has "$(service_update new v0.1.1)" '"service":"by-hand"'
	sleep 1
	service_status_has '"version":"v0.1.0"' || fail "the service by hand did not go on: $(cat "$d/hand.err")"
	kill "$service_hand"
	wait "$service_hand" || fail "qargus serve did not end cleanly"
	service_hand=
	service_cleanup
}

# service_update installs the release $2 from the program $1 with the installed qargus.
service_update() {
	(svc_env "$d/fakerelease" serve "$d/keys" "$d/$1" "$2" -- "$service_exe" --output json update --version "$2" --yes) ||
		fail "update to $2"
}

service_status_has() {
	case $(svc --output json service status) in *"$1"*) ;; *) return 1 ;; esac
}

# service_update_watched adds the project update-watch with a local remote whose branch main is watched.
service_update_watched() {
	service_git="-c user.name=Example -c user.email=example@example.invalid"
	git init -q --bare "$d/remote.git" || fail "git init --bare"
	git init -q -b main "$d/clone" || fail "git init"
	printf 'show:\n\t@echo from-watch\n' >"$d/clone/Makefile"
	git -C "$d/clone" add Makefile
	git -C "$d/clone" $service_git commit -q -m "first" || fail "git commit"
	git -C "$d/clone" remote add origin "file://$d/remote.git"
	git -C "$d/clone" push -q origin main || fail "git push"
	git clone -q -b main "file://$d/remote.git" "$d/watched" || fail "git clone"
	svc project add "$d/watched" --name update-watch >/dev/null || fail "project add update-watch"
	svc project set update-watch --watch-branches main --watch-recipe show >/dev/null || fail "project set"
}

service_update_tested() {
	case $(svc --output json test history update-watch) in *'"state":"passed"'*) ;; *) return 1 ;; esac
}
