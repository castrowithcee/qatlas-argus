# commit: a run of a commit pushed to the remote of the project runs in its own directory, shows the commit in
# JSON and leaves the project as it was, and a commit that only a foreign clone holds is refused as invalid. A status command set
# for the project is called for the run of a commit.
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
	commit_status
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
