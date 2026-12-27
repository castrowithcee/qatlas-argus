# host: a second data folder runs `qargus serve` as a host, registered by its socket. A run with --host gives the
# same JSON as a local run in that data folder apart from the host, and host list shows the host as reachable. The
# run stays in the history of the starting side with host, result and log, also with the host off. Skipped outside
# Linux, where the service does not run.
section_host() {
	case $(uname -s) in
	Linux) ;;
	*)
		printf 'e2e: section host skipped: the service runs on Linux only\n'
		return 0
		;;
	esac
	host_data=$work/host-data
	host_run=$work/host-run
	sock=$host_run/qatlas-argus/serve.sock
	mkdir -p "$host_data" "$host_run"
	cp -R "$projects/just-demo" "$work/host-demo"

	QARGUS_DATA_DIR=$host_data XDG_RUNTIME_DIR=$host_run "$qargus" serve >/dev/null 2>"$work/host-serve.err" &
	host_pid=$!
	i=0
	until [ -S "$sock" ]; do
		i=$((i + 1))
		[ "$i" -lt $((300 * ${TEST_TIME_SCALE:-1})) ] || fail "the host service did not listen: $(cat "$work/host-serve.err")"
		sleep 0.1
	done
	"$qargus" host add build "$sock" >/dev/null || fail "host add"
	QARGUS_DATA_DIR=$host_data "$qargus" project add "$work/host-demo" --name host-demo >/dev/null || fail "project add host-demo"

	out=$("$qargus" --output json host list) || fail "host list exited non-zero"
	case $out in *'"name":"build"'*'"status":"reachable"'*) ;; *) fail "host list: $out" ;; esac

	for recipe in green red; do
		code=0
		remote=$("$qargus" --output json --host build test run host-demo "$recipe" 2>/dev/null) || code=$?
		lcode=0
		local_out=$(QARGUS_DATA_DIR=$host_data "$qargus" --output json test run host-demo "$recipe" 2>/dev/null) || lcode=$?
		[ "$code" -eq "$lcode" ] || fail "$recipe: exit $code with --host, $lcode locally"
		[ "$(host_mask "$remote")" = "$(host_mask "$local_out")" ] || fail "$recipe: $remote differs from $local_out"
		case $remote in *'"log":"'"$host_data"*) ;; *) fail "$recipe: the run did not happen on the host: $remote" ;; esac
		case $remote in *'"host":"build"'*'"local_id":"'*) ;; *) fail "$recipe: host or local id is missing: $remote" ;; esac
		case $local_out in *'"host":null,"host_run":null'*) ;; *) fail "$recipe: a local run names a host: $local_out" ;; esac
	done
	kept=$(printf '%s' "$remote" | sed -n 's/.*"local_id":"\([0-9a-f]*\)".*/\1/p')
	host_stop

	out=$("$qargus" --output json test history host-demo --recipe red) || fail "history of the run on the host"
	case $out in *'"id":"'"$kept"'"'*'"state":"failed"'*'"host":"build"'*) ;; *) fail "history with the host off: $out" ;; esac
	out=$("$qargus" --output json test result "$kept") || fail "result of the run on the host"
	case $out in *'"state":"failed"'*'"exit_code":1'*'"host":"build"'*) ;; *) fail "result with the host off: $out" ;; esac
	out=$("$qargus" test log "$kept") || fail "log of the run on the host"
	case $out in *'demo build broken'*) ;; *) fail "log with the host off: $out" ;; esac
}

# host_mask hides what differs between two runs: id, times, duration, log path and the host.
host_mask() {
	printf '%s' "$1" | sed -E -e 's/,"(host|host_run|local_id)":(null|"[^"]*")//g' -e 's/"id":"[^"]*"/"id":"X"/' -e 's/"started":"[^"]*"/"started":"X"/' -e 's/"ended":"[^"]*"/"ended":"X"/' \
		-e 's/"duration_ms":[0-9]*/"duration_ms":0/' -e 's/"log":"[^"]*"/"log":"X"/'
}

# host_stop ends the host service if one runs; also called from the exit trap of run.sh.
host_stop() {
	[ -z "${host_pid:-}" ] || { kill "$host_pid" 2>/dev/null; wait "$host_pid" 2>/dev/null; }
	host_pid=
	return 0
}
