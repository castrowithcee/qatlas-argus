# queue: with one place under the budget, two runs started at the same time run one after the other and the
# second shows as waiting with its position; a run that takes longer than the time limit ends as failed with the
# reason timeout.
section_queue() {
	cp -R "$projects/just-demo" "$work/queue-demo"
	"$qargus" project add "$work/queue-demo" --name queue-demo >/dev/null || fail "project add queue-demo"
	out=$("$qargus" --output json test budget set --runs 1) || fail "budget set exited non-zero"
	case $out in *'"max_runs":1,'*) ;; *) fail "budget set: $out" ;; esac

	"$qargus" test run queue-demo nap >/dev/null 2>"$work/nap-1.err" &
	nap_1=$!
	queue_wait "$work/nap-1.err" "nap started"
	"$qargus" test run queue-demo nap >/dev/null 2>"$work/nap-2.err" &
	nap_2=$!
	queue_wait "$work/nap-2.err" "queued at position 1"
	out=$("$qargus" --output json test queue) || fail "queue exited non-zero"
	case $out in
	*'"state":"running"'*'"state":"queued"'*) ;;
	*) fail "queue: $out" ;;
	esac
	case $out in *'"position":1,'*) ;; *) fail "queue shows no position 1: $out" ;; esac
	wait "$nap_1" || fail "the first run failed"
	wait "$nap_2" || fail "the second run failed"
	# The second run only began after the first had ended: its own output starts after the wait.
	grep -q "nap started" "$work/nap-2.err" || fail "the second run did not start: $(cat "$work/nap-2.err")"
	out=$("$qargus" --output json test queue) || fail "queue exited non-zero"
	case $out in '[]') ;; *) fail "queue is not empty after the runs: $out" ;; esac

	"$qargus" test budget set --timeout 1s >/dev/null || fail "budget set --timeout"
	code=0
	out=$("$qargus" --output json test run queue-demo hang 2>/dev/null) || code=$?
	[ "$code" -ne 0 ] || fail "a run over its time limit exited zero"
	case $out in *'"state":"failed"'*'"reason":"timeout"'*) ;; *) fail "timeout: $out" ;; esac
	# Later sections share the data folder and must not inherit one place and a one-second limit.
	"$qargus" test budget set --runs default --timeout default >/dev/null || fail "budget reset"
}

# queue_wait waits until the file holds the text.
queue_wait() {
	i=0
	until grep -q "$2" "$1" 2>/dev/null; do
		i=$((i + 1))
		[ "$i" -lt $((300 * ${TEST_TIME_SCALE:-1})) ] || fail "no \"$2\" in $1: $(cat "$1" 2>/dev/null)"
		sleep 0.1
	done
}
