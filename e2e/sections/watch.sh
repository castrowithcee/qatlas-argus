# watch: a service that watches a project starts exactly one run for a new commit of a watched branch and one for
# a new watched tag, both with the origin poll, and starts nothing for the state it first sees or after a
# restart. With two rules a new commit on task/* and one on main start each their own recipe, also where both rules
# match. A newer commit on a branch cancels the older run of it that still runs. The remote is a local bare
# repository. The interval is shortened for the test only. Skipped outside Linux, where the service does not run.
section_watch() {
	case $(uname -s) in
	Linux) ;;
	*)
		printf 'e2e: section watch skipped: the service runs on Linux only\n'
		return 0
		;;
	esac
	watch_data=$work/watch-data
	watch_run=$work/watch-run
	remote=$work/watch-remote.git
	dir=$work/watch-demo
	clone=$work/watch-clone
	git_user="-c user.name=Example -c user.email=example@example.invalid"
	mkdir -p "$watch_data" "$watch_run"

	git init -q --bare "$remote" || fail "git init --bare"
	mkdir "$dir"
	printf 'show:\n\t@echo from-watch\n' >"$dir/Makefile"
	git -C "$dir" init -q -b main || fail "git init"
	git -C "$dir" add Makefile
	git -C "$dir" $git_user commit -q -m "demo" || fail "git commit"
	git -C "$dir" remote add origin "file://$remote"
	git -C "$dir" push -q origin main || fail "git push"
	export QARGUS_DATA_DIR=$watch_data
	"$qargus" project add "$dir" --name watch-demo >/dev/null || fail "project add watch-demo"
	"$qargus" project set watch-demo --watch-branches main --watch-tags 'v*' --watch-recipe show >/dev/null || fail "project set --watch"

	watch_start
	sleep $((1 * ${TEST_TIME_SCALE:-1}))
	[ "$(watch_runs)" -eq 0 ] || fail "the first state started a run: $(watch_history)"

	git clone -q -b main "file://$remote" "$clone" || fail "git clone"
	printf 'show:\n\t@echo second\n' >"$clone/Makefile"
	git -C "$clone" $git_user commit -q -a -m "second" || fail "git commit in the clone"
	git -C "$clone" push -q origin main || fail "git push of the commit"
	watch_wait 1 "the new commit on main"
	git -C "$clone" tag v1
	git -C "$clone" push -q origin v1 || fail "git push of the tag"
	watch_wait 2 "the new tag v1"
	sleep $((1 * ${TEST_TIME_SCALE:-1}))
	[ "$(watch_runs)" -eq 2 ] || fail "expected exactly two runs: $(watch_history)"
	case $(watch_history) in *'"origin":"poll"'*) ;; *) fail "the runs do not have the origin poll: $(watch_history)" ;; esac
	[ "$(watch_history | grep -o '"origin":"poll"' | grep -c .)" -eq 2 ] || fail "both runs need the origin poll: $(watch_history)"

	watch_stop
	watch_start
	sleep $((1 * ${TEST_TIME_SCALE:-1}))
	[ "$(watch_runs)" -eq 2 ] || fail "a restart of the service started a run again: $(watch_history)"
	watch_rules
	watch_superseded
	watch_stop
	unset QARGUS_DATA_DIR
}

# watch_rules gives the project a fast recipe for task/* before the one for every branch, while the service runs.
watch_rules() {
	out=$("$qargus" --output json project set watch-demo --watch-rule 'branches=task/* recipe=fast' --watch-rule 'branches=* recipe=show') ||
		fail "project set --watch-rule"
	case $out in *'"watch_rules":[{"branches":["task/*"],"recipe":"fast"},{"branches":["*"],"recipe":"show"}]'*) ;; *) fail "project set --watch-rule: $out" ;; esac
	sleep $((1 * ${TEST_TIME_SCALE:-1}))
	[ "$(watch_runs)" -eq 2 ] || fail "new rules started a run for a known commit: $(watch_history)"
	git -C "$clone" checkout -q -b task/1
	printf 'show:\n\t@echo third\n\nfast:\n\t@echo fast\n' >"$clone/Makefile"
	git -C "$clone" $git_user commit -q -a -m "third" || fail "git commit on task/1"
	git -C "$clone" push -q origin task/1 || fail "git push of task/1"
	watch_wait 3 "the new commit on task/1"
	case $(watch_history | head -n 1) in *'"recipe":"fast"'*) ;; *) fail "task/1 did not start fast: $(watch_history)" ;; esac
	git -C "$clone" checkout -q main
	git -C "$clone" $git_user commit -q --allow-empty -m "fourth" || fail "git commit on main"
	git -C "$clone" push -q origin main || fail "git push of main"
	watch_wait 4 "the new commit on main"
	case $(watch_history | head -n 1) in *'"recipe":"show"'*) ;; *) fail "main did not start show: $(watch_history)" ;; esac
	sleep $((1 * ${TEST_TIME_SCALE:-1}))
	[ "$(watch_runs)" -eq 4 ] || fail "expected one run for each commit: $(watch_history)"
}

# watch_superseded pushes two commits to one branch in a row: the older run still runs when the newer commit comes,
# so it ends cancelled with the reason superseded and only the newer one runs to its end.
watch_superseded() {
	out=$("$qargus" --output json project show watch-demo) || fail "project show"
	case $out in *'"watch_cancel_running":false'*) ;; *) fail "cancelling running runs is not off by default: $out" ;; esac
	out=$("$qargus" --output json project set watch-demo --watch-cancel-running) || fail "project set --watch-cancel-running"
	case $out in *'"watch_cancel_running":true'*) ;; *) fail "project set --watch-cancel-running: $out" ;; esac
	git -C "$clone" checkout -q -b sup/1 main
	printf 'show:\n\t@sleep 120\n' >"$clone/Makefile"
	git -C "$clone" $git_user commit -q -a -m "slow" || fail "git commit of the slow run"
	git -C "$clone" push -q origin sup/1 || fail "git push of the slow run"
	watch_wait 5 "the slow commit on sup/1"
	printf 'show:\n\t@echo newer\n' >"$clone/Makefile"
	git -C "$clone" $git_user commit -q -a -m "newer" || fail "git commit of the newer run"
	git -C "$clone" push -q origin sup/1 || fail "git push of the newer run"
	watch_wait 6 "the newer commit on sup/1"
	i=0
	until watch_history | grep -q '"state":"cancelled".*"reason":"superseded"'; do
		i=$((i + 1))
		[ "$i" -lt $((300 * ${TEST_TIME_SCALE:-1})) ] || fail "the older run was not cancelled: $(watch_history)"
		sleep 0.1
	done
	i=0
	until watch_history | head -n 1 | grep -q '"state":"passed"'; do
		i=$((i + 1))
		[ "$i" -lt $((300 * ${TEST_TIME_SCALE:-1})) ] || fail "the newer run did not pass: $(watch_history)"
		sleep 0.1
	done
	[ "$(watch_history | grep -c '"state":"cancelled"')" -eq 1 ] || fail "expected one cancelled run: $(watch_history)"
}

# watch_history prints the runs of the project as JSON, one run per line.
watch_history() {
	"$qargus" --output json test history watch-demo --limit 50 | sed 's/},{/},\n{/g'
}

watch_runs() {
	watch_history | grep -c '"recipe"' || true
}

# watch_wait waits with a limit until the project has n runs.
watch_wait() {
	i=0
	until [ "$(watch_runs)" -ge "$1" ]; do
		i=$((i + 1))
		[ "$i" -lt $((300 * ${TEST_TIME_SCALE:-1})) ] || fail "no run for $2: $(cat "$work/watch-serve.err")"
		sleep 0.1
	done
}

# watch_start runs the service, of the program $1 or this version, in the background, with queries every 200 ms, and waits for its socket.
watch_start() {
	QARGUS_TEST_WATCH_INTERVAL=200 XDG_RUNTIME_DIR=$watch_run "${1:-$qargus}" serve >/dev/null 2>>"$work/watch-serve.err" &
	watch_pid=$!
	i=0
	until [ -S "$watch_run/qatlas-argus/serve.sock" ]; do
		i=$((i + 1))
		[ "$i" -lt $((300 * ${TEST_TIME_SCALE:-1})) ] || fail "the service did not listen: $(cat "$work/watch-serve.err")"
		sleep 0.1
	done
}

# watch_stop ends the service if one runs; also called from the exit trap of run.sh.
watch_stop() {
	[ -z "${watch_pid:-}" ] || { kill "$watch_pid" 2>/dev/null; wait "$watch_pid" 2>/dev/null; }
	watch_pid=
	rm -f "${watch_run:-/nonexistent}/qatlas-argus/serve.sock" 2>/dev/null
	return 0
}
