# cleanup: the cleanup recipe of a project runs after a run that passed, failed, was cancelled or ran over its time
# limit, with the slug of that run. Each run leaves a file named after its slug, the cleanup recipe removes it and
# leaves a second file as proof that it ran.
section_cleanup() {
	dir=$work/cleanup-demo
	cleanup_out=$work/cleanup-out
	mkdir -p "$dir" "$cleanup_out"
	mark='@echo made >"$$QARGUS_E2E_DIR/mark-$$QARGUS_RUN_SLUG"'
	{
		printf 'pass:\n\t%s\n' "$mark"
		printf 'fail:\n\t%s; exit 1\n' "$mark"
		printf 'hang:\n\t%s; echo "hang started"; sleep 300\n' "$mark"
		printf 'tidy:\n\t@test -f "$$QARGUS_E2E_DIR/mark-$$QARGUS_RUN_SLUG" && rm "$$QARGUS_E2E_DIR/mark-$$QARGUS_RUN_SLUG" && : >"$$QARGUS_E2E_DIR/done-$$QARGUS_RUN_SLUG"\n'
	} >"$dir/Makefile"
	export QARGUS_E2E_DIR=$cleanup_out
	"$qargus" project add "$dir" --name cleanup-demo >/dev/null || fail "project add cleanup-demo"
	expect_fail "$qargus" project set cleanup-demo --cleanup-recipe missing
	out=$("$qargus" --output json project set cleanup-demo --cleanup-recipe tidy) || fail "project set --cleanup-recipe"
	case $out in *'"cleanup_recipe":"tidy"'*) ;; *) fail "project set --cleanup-recipe: $out" ;; esac
	out=$("$qargus" --output json project show cleanup-demo) || fail "project show"
	case $out in *'"cleanup_recipe":"tidy"'*) ;; *) fail "project show does not show the cleanup recipe: $out" ;; esac

	out=$("$qargus" --output json test run cleanup-demo pass 2>/dev/null) || fail "pass exited non-zero"
	case $out in *'"state":"passed"'*) ;; *) fail "pass: $out" ;; esac
	cleanup_check 1

	code=0
	out=$("$qargus" --output json test run cleanup-demo fail 2>/dev/null) || code=$?
	[ "$code" -ne 0 ] || fail "fail exited zero"
	case $out in *'"state":"failed"'*) ;; *) fail "fail: $out" ;; esac
	cleanup_check 2

	"$qargus" test run cleanup-demo hang >/dev/null 2>"$work/cleanup-hang.err" &
	cleanup_pid=$!
	queue_wait "$work/cleanup-hang.err" "hang started"
	cleanup_id=$(sed -n 's/^qargus: run \([0-9a-f]*\) started.*/\1/p' "$work/cleanup-hang.err")
	[ -n "$cleanup_id" ] || fail "no run id in: $(cat "$work/cleanup-hang.err")"
	"$qargus" test cancel "$cleanup_id" >/dev/null || fail "test cancel exited non-zero"
	wait "$cleanup_pid" || true
	cleanup_check 3

	"$qargus" test budget set --timeout 3s >/dev/null || fail "budget set --timeout"
	code=0
	out=$("$qargus" --output json test run cleanup-demo hang 2>/dev/null) || code=$?
	[ "$code" -ne 0 ] || fail "a run over its time limit exited zero"
	case $out in *'"state":"failed"'*'"reason":"timeout"'*) ;; *) fail "timeout: $out" ;; esac
	"$qargus" test budget set --timeout default >/dev/null || fail "budget reset"
	cleanup_check 4
	unset QARGUS_E2E_DIR
}

# cleanup_check waits until the cleanup recipe has left $1 proofs, then expects that no run left its file.
cleanup_check() {
	i=0
	until [ "$(ls "$cleanup_out" | grep -c '^done-')" -ge "$1" ]; do
		i=$((i + 1))
		[ "$i" -lt $((300 * ${TEST_TIME_SCALE:-1})) ] || fail "the cleanup recipe did not run $1 times: $(ls "$cleanup_out")"
		sleep 0.1
	done
	[ "$(ls "$cleanup_out" | grep -c '^done-')" -eq "$1" ] || fail "expected $1 cleanups: $(ls "$cleanup_out")"
	[ "$(ls "$cleanup_out" | grep -c '^mark-')" -eq 0 ] || fail "a run left its file: $(ls "$cleanup_out")"
}
