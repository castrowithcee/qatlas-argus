# commit: a run of a commit pushed to the remote of the project runs in its own directory, shows the commit in
# JSON and leaves the project as it was, and a commit that only a foreign clone holds is refused as invalid.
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
}
