# testrun: green and red recipes of just and make end in their state and exit code, and a cancel through the
# command and, outside Windows, through Ctrl+C ends every process of the run.
section_testrun() {
	"$qargus" project add "$projects/just-demo" >/dev/null || fail "project add just-demo"
	"$qargus" project add "$projects/make-demo" >/dev/null || fail "project add make-demo"
	for p in just-demo make-demo; do
		out=$("$qargus" --output json test run "$p" green 2>/dev/null) || fail "$p: green exited non-zero"
		case $out in *'"state":"passed"'*'"duration_ms":'*) ;; *) fail "$p: green: $out" ;; esac
		code=0
		out=$("$qargus" --output json test run "$p" red 2>/dev/null) || code=$?
		[ "$code" -ne 0 ] || fail "$p: red exited zero"
		case $out in *'"state":"failed","exit_code":'"$code,"*) ;; *) fail "$p: red (exit $code): $out" ;; esac
	done

	testrun_hang cmd
	out=$("$qargus" --output json test cancel "$hang_id") || fail "test cancel exited non-zero"
	case $out in *'"state":"cancelled"'*) ;; *) fail "test cancel: $out" ;; esac
	testrun_exit 130
	case $(uname -s) in
	MINGW* | MSYS* | CYGWIN*) ;;
	*)
		testrun_hang int
		kill -INT "$hang_pid"
		testrun_exit 130
		;;
	esac
	# The grandchildren would leave their marks after five seconds.
	sleep 7
	for m in "$work"/mark-*; do [ ! -e "$m" ] || fail "a process of a cancelled run lived on: $m"; done
}

# testrun_hang starts the hanging recipe in the background and waits until its grandchild runs.
testrun_hang() {
	err=$work/hang-$1.err
	QARGUS_E2E_MARK=$work/mark-$1 "$qargus" test run just-demo hang >/dev/null 2>"$err" &
	hang_pid=$!
	i=0
	until grep -q "hang started" "$err" 2>/dev/null; do
		i=$((i + 1))
		[ "$i" -lt $((300 * ${TEST_TIME_SCALE:-1})) ] || fail "the hanging recipe did not start: $(cat "$err")"
		sleep 0.1
	done
	hang_id=$(sed -n 's/^qargus: run \([0-9a-f]*\) started.*/\1/p' "$err")
	[ -n "$hang_id" ] || fail "no run id in: $(cat "$err")"
}

testrun_exit() {
	code=0
	wait "$hang_pid" || code=$?
	[ "$code" -eq "$1" ] || fail "the cancelled run exited $code, want $1"
}
