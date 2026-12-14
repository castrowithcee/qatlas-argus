# history: status names the running tests, history lists the earlier runs by project and recipe, and the log of a
# run that is still running can be followed until the run ends.
section_history() {
	out=$("$qargus" --output json test status) || fail "status exited non-zero"
	[ "$out" = "[]" ] || fail "status of an idle machine: $out"
	out=$("$qargus" --output json test history just-demo --recipe red) || fail "history exited non-zero"
	case $out in *'"recipe":"red"'*'"state":"failed"'*'"exit_code":1'*) ;; *) fail "history red: $out" ;; esac
	case $out in *'"recipe":"green"'*) fail "history --recipe red lists green: $out" ;; esac
	out=$("$qargus" --output json test history just-demo --recipe green --limit 1) || fail "history green exited non-zero"
	green_id=$(printf '%s' "$out" | sed -n 's/.*"id":"\([0-9a-f]*\)".*/\1/p')
	[ -n "$green_id" ] || fail "no run id in: $out"
	out=$("$qargus" test log "$green_id") || fail "log exited non-zero"
	[ "$out" = "demo build ok" ] || fail "log of the green run: $out"

	testrun_hang cmd
	out=$("$qargus" --output json test status) || fail "status exited non-zero"
	case $out in *'"id":"'"$hang_id"'"'*'"project":"just-demo"'*'"state":"running"'*) ;; *) fail "status of the hanging run: $out" ;; esac
	"$qargus" test log --follow "$hang_id" >"$work/follow.out" 2>&1 &
	follow_pid=$!
	i=0
	until grep -q "hang started" "$work/follow.out" 2>/dev/null; do
		i=$((i + 1))
		[ "$i" -lt $((300 * ${TEST_TIME_SCALE:-1})) ] || fail "the log of the running run was not followed: $(cat "$work/follow.out")"
		sleep 0.1
	done
	"$qargus" test cancel "$hang_id" >/dev/null || fail "test cancel exited non-zero"
	wait "$follow_pid" || fail "log --follow did not end cleanly with the run"
	testrun_exit 130
}
