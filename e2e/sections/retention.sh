# retention: `qargus retention prune` deletes the log of an old run and then the run itself, and keeps the latest run
# of a recipe with its log. The runs cannot age in a test, so the clean-up counts from a time far ahead, which
# QARGUS_CLEAN_NOW sets for this one command. The section has a data directory of its own, so the clean-up leaves
# the runs of the other sections alone. It also checks the cache of a project: two runs see the same one, and
# `retention prune --cache` leaves it empty. The files a recipe writes into QARGUS_FILES go with the log of their
# run, and `retention show` names the space the data takes.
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

	# Cache: a file one run leaves in QARGUS_CACHE is there in the next run; once the cache is emptied it is not.
	printf 'put:\n\t@echo cached > "$$QARGUS_CACHE/f"\nget:\n\t@cat "$$QARGUS_CACHE/f" 2>/dev/null || echo empty\n' >>"$dir/Makefile"
	"$qargus" test run retention-demo put >/dev/null 2>&1 || fail "run that fills the cache"
	out=$(retention_cache_log) || fail "run that reads the cache"
	[ "$out" = cached ] || fail "the second run does not see the cache: $out"
	out=$("$qargus" --output json retention prune --cache retention-demo) || fail "retention prune --cache"
	case $out in *'"caches":1,'*) ;; *) fail "emptying the cache: $out" ;; esac
	out=$(retention_cache_log) || fail "run after the cache was emptied"
	[ "$out" = empty ] || fail "the cache is not empty after it was emptied: $out"
	retention_files
	unset QARGUS_DATA_DIR
}

# retention_cache_log runs the recipe get of retention-demo and prints its log.
retention_cache_log() {
	out=$("$qargus" --output json test run retention-demo get 2>/dev/null) || return 1
	id=$(printf '%s' "$out" | sed -n 's/.*"id":"\([0-9a-f]*\)".*/\1/p')
	[ -n "$id" ] || return 1
	"$qargus" test log "$id"
}

# retention_files runs a recipe twice that writes a file, and cleans up far ahead: the folder of the older run
# goes with its log, that of the latest stays.
retention_files() {
	printf 'shot:\n\t@echo png >"$$QARGUS_FILES/shot.png"\n' >>"$dir/Makefile"
	out=$("$qargus" --output json test run retention-demo shot 2>/dev/null) || fail "first run that writes a file"
	shot_old=$(printf '%s' "$out" | sed -n 's/.*"id":"\([0-9a-f]*\)".*/\1/p')
	out=$("$qargus" --output json test run retention-demo shot 2>/dev/null) || fail "second run that writes a file"
	shot_new=$(printf '%s' "$out" | sed -n 's/.*"id":"\([0-9a-f]*\)".*/\1/p')
	[ -f "$QARGUS_DATA_DIR/files/$shot_old/shot.png" ] || fail "no file of the older run: $shot_old"

	out=$("$qargus" --output json retention show) || fail "retention show with files"
	case $out in *'"used_files_bytes":0,'*) fail "retention show counts no files: $out" ;; esac
	case $out in *'"used_logs_bytes":'*'"used_files_bytes":'*'"used_total_bytes":'*) ;; *) fail "retention show names no space: $out" ;; esac

	QARGUS_CLEAN_NOW=2099-01-01T00:00:00Z "$qargus" retention prune >/dev/null || fail "prune of the files"
	[ ! -e "$QARGUS_DATA_DIR/files/$shot_old" ] || fail "the files of the older run are left after its log: $shot_old"
	[ -f "$QARGUS_DATA_DIR/files/$shot_new/shot.png" ] || fail "the files of the latest run are gone: $shot_new"
}
