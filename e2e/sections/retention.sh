# retention: `qargus retention prune` deletes the log of an old run and then the run itself, and keeps the latest run
# of a recipe with its log. The runs cannot age in a test, so the clean-up counts from a time far ahead, which
# QARGUS_CLEAN_NOW sets for this one command. The section has a data directory of its own, so the clean-up leaves
# the runs of the other sections alone.
section_retention() {
	dir=$work/retention-demo
	mkdir -p "$dir"
	export QARGUS_DATA_DIR="$work/retention-data"
	printf 'green:\n\t@echo retention demo ok\n' >"$dir/Makefile"
	"$qargus" project add "$dir" --name retention-demo >/dev/null || fail "project add retention-demo"
	out=$("$qargus" --output json retention show) || fail "retention show"
	case $out in *'"log_days":14'*'"history_days":90'*) ;; *) fail "retention show: $out" ;; esac
	out=$("$qargus" --output json test run retention-demo green 2>/dev/null) || fail "first run"
	retention_old=$(printf '%s' "$out" | sed -n 's/.*"id":"\([0-9a-f]*\)".*/\1/p')
	out=$("$qargus" --output json test run retention-demo green 2>/dev/null) || fail "second run"
	retention_new=$(printf '%s' "$out" | sed -n 's/.*"id":"\([0-9a-f]*\)".*/\1/p')
	[ -n "$retention_new" ] && [ -n "$retention_old" ] && [ "$retention_new" != "$retention_old" ] || fail "no two run ids: $retention_old $retention_new"

	# History kept for a century: past its log period, the old run stays without its log.
	"$qargus" retention set --history 36500 >/dev/null || fail "retention set --history"
	out=$(QARGUS_CLEAN_NOW=2099-01-01T00:00:00Z "$qargus" --output json retention prune) || fail "retention prune"
	case $out in *'"logs":1,"runs":0,'*) ;; *) fail "prune deleted the wrong data: $out" ;; esac
	out=$("$qargus" test log "$retention_new") || fail "the latest run lost its log"
	[ "$out" = "retention demo ok" ] || fail "log of the latest run: $out"
	err=$("$qargus" test log "$retention_old" 2>&1) && fail "log of a run whose log was deleted exited zero"
	case $err in *"deleted after its retention period"*) ;; *) fail "log of a deleted log: $err" ;; esac
	out=$("$qargus" --output json test history retention-demo) || fail "history after the first prune"
	case $out in *"$retention_old"*) ;; *) fail "the old run is gone although the history is kept for a century: $out" ;; esac

	# Back to the default period of the history: the old run goes, the latest stays with its log.
	"$qargus" retention set --history default >/dev/null || fail "retention set --history default"
	out=$(QARGUS_CLEAN_NOW=2099-01-01T00:00:00Z "$qargus" --output json retention prune) || fail "second retention prune"
	case $out in *'"runs":1,'*) ;; *) fail "the second prune deleted the wrong data: $out" ;; esac
	out=$("$qargus" --output json test history retention-demo) || fail "history after the second prune"
	case $out in *"$retention_old"*) fail "the old run is still listed: $out" ;; esac
	case $out in *"$retention_new"*) ;; *) fail "the latest run is gone: $out" ;; esac
	out=$("$qargus" test log "$retention_new") || fail "the latest run lost its log"
	[ "$out" = "retention demo ok" ] || fail "log of the latest run: $out"
	unset QARGUS_DATA_DIR
}
