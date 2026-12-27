# commit: a run of a commit pushed to the remote of the project runs in its own directory, shows the commit in
# JSON and leaves the project as it was, and a commit that only a foreign clone holds is refused as invalid. A status command set
# for the project is called for the run of a commit. With a target branch a commit that passes on its own but breaks
# with that branch fails.
section_commit() {
	remote=$work/commit-remote.git
	dir=$work/commit-demo
	clone=$work/commit-clone
	url=file://$remote
	# A path with a drive letter needs a third slash in a file URL.
	case $remote in /*) ;; *) url=file:///$remote ;; esac
	git_user="-c user.name=Example -c user.email=example@example.invalid"

	git init -q --bare "$remote" || fail "git init --bare"
	mkdir "$dir"
	printf 'show:\n\t@echo from-commit\n' >"$dir/Makefile"
	git -C "$dir" init -q -b main || fail "git init"
	git -C "$dir" add Makefile
	git -C "$dir" $git_user commit -q -m "demo" || fail "git commit"
	git -C "$dir" remote add origin "$url"
	git -C "$dir" push -q origin main || fail "git push"
	sha=$(git -C "$dir" rev-parse HEAD)
	"$qargus" project add "$dir" --name commit-demo >/dev/null || fail "project add commit-demo"

	(cd "$dir" && find . | sort) >"$work/commit-before.txt"
	out=$("$qargus" --output json test run commit-demo show --commit "$sha" 2>/dev/null) || fail "test run --commit exited non-zero: $out"
	case $out in *'"state":"passed"'*'"commit":"'"$sha"'"'*) ;; *) fail "test run --commit: $out" ;; esac
	(cd "$dir" && find . | sort) >"$work/commit-after.txt"
	cmp -s "$work/commit-before.txt" "$work/commit-after.txt" || fail "the project changed: $(diff "$work/commit-before.txt" "$work/commit-after.txt")"
	[ -z "$(git -C "$dir" status --porcelain)" ] || fail "the project is not clean after the run"

	git clone -q -b main "$url" "$clone" || fail "git clone"
	printf 'show:\n\t@echo foreign\n' >"$clone/Makefile"
	git -C "$clone" $git_user commit -q -a -m "foreign" || fail "git commit in the clone"
	foreign=$(git -C "$clone" rev-parse HEAD)
	code=0
	out=$("$qargus" --output json test run commit-demo show --commit "$foreign" 2>&1) || code=$?
	[ "$code" -ne 0 ] || fail "a commit of a foreign clone ran: $out"
	case $out in *invalid*) ;; *) fail "a commit of a foreign clone was not refused as invalid: $out" ;; esac
	commit_target
	commit_status
	commit_repeat
}

# commit_target: feature adds a.txt and main adds b.txt, and the recipe check fails only where both are. The run of
# the commit of feature passes on its own and fails merged with main; the project and the remote stay as they are.
commit_target() {
	work_clone=$work/commit-target
	git clone -q -b main "$url" "$work_clone" || fail "git clone"
	printf 'show:\n\t@echo from-commit\ncheck:\n\t@test ! -e a.txt || test ! -e b.txt\n' >"$work_clone/Makefile"
	git -C "$work_clone" $git_user commit -q -a -m "check" || fail "git commit check"
	git -C "$work_clone" push -q origin main || fail "git push check"
	git -C "$work_clone" checkout -q -b feature || fail "git checkout feature"
	: >"$work_clone/a.txt"
	git -C "$work_clone" add a.txt
	git -C "$work_clone" $git_user commit -q -m "a" || fail "git commit a"
	git -C "$work_clone" push -q origin feature || fail "git push feature"
	feature=$(git -C "$work_clone" rev-parse HEAD)
	git -C "$work_clone" checkout -q main || fail "git checkout main"
	: >"$work_clone/b.txt"
	git -C "$work_clone" add b.txt
	git -C "$work_clone" $git_user commit -q -m "b" || fail "git commit b"
	git -C "$work_clone" push -q origin main || fail "git push b"
	tip=$(git -C "$work_clone" rev-parse HEAD)

	before=$(git ls-remote "$url")
	out=$("$qargus" --output json test run commit-demo check --commit "$feature" 2>/dev/null) || fail "the commit on its own failed: $out"
	code=0
	out=$("$qargus" --output json test run commit-demo check --commit "$feature" --target main 2>/dev/null) || code=$?
	[ "$code" -ne 0 ] || fail "the merged commit passed: $out"
	case $out in *'"state":"failed"'*'"target_branch":"main","target_commit":"'"$tip"'"'*) ;; *) fail "test run --target: $out" ;; esac
	[ "$(git ls-remote "$url")" = "$before" ] || fail "the remote changed"
	[ -z "$(git -C "$dir" status --porcelain)" ] || fail "the project is not clean after the merged run"
	[ "$(git -C "$dir" rev-parse HEAD)" = "$sha" ] || fail "the branch of the project moved"
}

# commit_status: a status command set with project set is called with running at the start and with passed and the
# commit at the end of a run of a commit, and a run without a commit does not call it. The command is a small Go
# program, because a script does not start without a shell on Windows.
commit_status() {
	exe=$(go env GOEXE)
	hook=$work/statushook$exe
	(cd "$root" && go build -o "$hook" ./e2e/statushook) || fail "go build statushook"
	"$qargus" project set commit-demo --status-command "$hook" >/dev/null || fail "project set --status-command"
	out=$("$qargus" --output json project show commit-demo) || fail "project show"
	case $out in *'"status_command":'*statushook*) ;; *) fail "project show does not show the status command: $out" ;; esac

	export QARGUS_E2E_STATUS_FILE=$work/commit-status.txt
	rm -f "$QARGUS_E2E_STATUS_FILE"
	"$qargus" test run commit-demo show >/dev/null 2>&1 || fail "test run without a commit"
	[ ! -e "$QARGUS_E2E_STATUS_FILE" ] || fail "a run without a commit called the status command"

	"$qargus" test run commit-demo show --commit "$sha" >/dev/null 2>&1 || fail "test run --commit with a status command"
	[ "$(grep -c . "$QARGUS_E2E_STATUS_FILE")" -eq 2 ] || fail "expected two calls: $(cat "$QARGUS_E2E_STATUS_FILE")"
	grep -q "QARGUS_STATE=running" "$QARGUS_E2E_STATUS_FILE" || fail "no call with running: $(cat "$QARGUS_E2E_STATUS_FILE")"
	grep "QARGUS_STATE=passed" "$QARGUS_E2E_STATUS_FILE" | grep -q "QARGUS_COMMIT=$sha" || fail "no call with passed and the commit: $(cat "$QARGUS_E2E_STATUS_FILE")"

	# With --status-queued the run is also reported as queued, before running; without it nothing changes.
	"$qargus" project set commit-demo --status-queued >/dev/null || fail "project set --status-queued"
	case $("$qargus" --output json project show commit-demo) in *'"status_queued":true'*) ;; *) fail "project show does not show status_queued" ;; esac
	rm -f "$QARGUS_E2E_STATUS_FILE"
	"$qargus" test run commit-demo show --commit "$sha" >/dev/null 2>&1 || fail "test run --commit with --status-queued"
	[ "$(grep -c . "$QARGUS_E2E_STATUS_FILE")" -eq 3 ] || fail "expected three calls: $(cat "$QARGUS_E2E_STATUS_FILE")"
	[ "$(sed -n '1s/.*QARGUS_STATE=\([a-z]*\).*/\1/p;2s/.*QARGUS_STATE=\([a-z]*\).*/\1/p' "$QARGUS_E2E_STATUS_FILE" | tr '\n' ' ')" = "queued running " ] ||
		fail "the first calls are not queued, running: $(cat "$QARGUS_E2E_STATUS_FILE")"
	"$qargus" project set commit-demo --status-queued=false >/dev/null || fail "project set --status-queued=false"
	unset QARGUS_E2E_STATUS_FILE
}

# commit_repeat: recipes that fail the first time only. Without the setting and with --repeat=false a failed run
# stays alone; with the setting it is run once more, the result stays red, the status command is told once after the
# repeat, and the recipe is listed as flaky.
commit_repeat() {
	# Each recipe leaves its own mark in the cache of the project, so a second run of it passes.
	for r in once off again; do
		printf '%s:\n\t@if [ -f "$$QARGUS_CACHE/%s-seen" ]; then echo ok; else : >"$$QARGUS_CACHE/%s-seen"; exit 1; fi\n' "$r" "$r" "$r"
	done >>"$work_clone/Makefile"
	git -C "$work_clone" $git_user commit -q -a -m "flaky" || fail "git commit flaky"
	git -C "$work_clone" push -q origin main || fail "git push flaky"
	flaky=$(git -C "$work_clone" rev-parse HEAD)

	commit_red once
	[ "$(commit_runs once)" -eq 1 ] || fail "without the setting the run was repeated"

	"$qargus" project set commit-demo --repeat-failed >/dev/null || fail "project set --repeat-failed"
	commit_red off --repeat=false
	[ "$(commit_runs off)" -eq 1 ] || fail "--repeat=false was repeated"

	export QARGUS_E2E_STATUS_FILE=$work/commit-repeat.txt
	rm -f "$QARGUS_E2E_STATUS_FILE"
	commit_red again
	case $out in *'"state":"failed"'*'"repeat_state":"passed"'*) ;; *) fail "the summary does not name the passed repeat: $out" ;; esac
	[ "$(commit_runs again)" -eq 2 ] || fail "expected the run and one repeat: $("$qargus" test history commit-demo --recipe again)"
	[ "$(grep -c QARGUS_STATE=failed "$QARGUS_E2E_STATUS_FILE")" -eq 1 ] || fail "expected one failed status: $(cat "$QARGUS_E2E_STATUS_FILE")"
	grep QARGUS_STATE=failed "$QARGUS_E2E_STATUS_FILE" | grep -q 'probably flaky' || fail "the status does not say probably flaky"
	unset QARGUS_E2E_STATUS_FILE

	list=$("$qargus" --output json test flaky commit-demo) || fail "test flaky exited non-zero"
	case $list in *'"recipe":"again"'*) ;; *) fail "the flaky recipe is not listed: $list" ;; esac
	case $list in *'"recipe":"once"'* | *'"recipe":"off"'*) fail "a run without a repeat is listed: $list" ;; esac
	"$qargus" project set commit-demo --repeat-failed=false >/dev/null || fail "project set --repeat-failed=false"
}

# commit_red runs the recipe of the flaky commit with the further options, which must fail, and keeps the summary.
commit_red() {
	r=$1
	shift
	code=0
	out=$("$qargus" --output json test run commit-demo "$r" --commit "$flaky" "$@" 2>/dev/null) || code=$?
	[ "$code" -ne 0 ] || fail "the failing recipe $r exited zero: $out"
}

# commit_runs counts the stored runs of the recipe.
commit_runs() {
	"$qargus" --output json test history commit-demo --recipe "$1" | grep -o '"id":"' | grep -c .
}
