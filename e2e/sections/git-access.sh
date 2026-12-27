# git-access: without a terminal no one adds, changes or removes a Git access, with or without --agent. A project can
# be told to take none, and project show and the overview say what applies. Adding one needs a terminal, so the
# choice and the fetch are covered by the Go tests.
section_git_access() {
	d=$work/git-access
	mkdir -p "$d/data" "$d/demo"
	printf 'show:\n\t@echo ok\n' >"$d/demo/Makefile"
	acc() { QARGUS_DATA_DIR=$d/data "$qargus" "$@" </dev/null; }

	acc project add "$d/demo" --name access-demo >/dev/null || fail "project add access-demo"
	for flags in "" --agent; do
		out=$(acc $flags git-access add --name work --server git.example.com --helper store 2>&1) && fail "added without a terminal ($flags)"
		case $out in *admin-required*) ;; *) fail "add without a terminal ($flags) said: $out" ;; esac
		out=$(acc $flags git-access set work --comment x 2>&1) && fail "changed without a terminal ($flags)"
		case $out in *admin-required*) ;; *) fail "set without a terminal ($flags) said: $out" ;; esac
		out=$(acc $flags git-access remove work --yes 2>&1) && fail "removed without a terminal ($flags)"
		case $out in *admin-required*) ;; *) fail "remove without a terminal ($flags) said: $out" ;; esac
	done
	out=$(acc --output json git-access list) || fail "git-access list"
	[ "$out" = "[]" ] || fail "the list is not empty: $out"
	out=$(acc --agent --output json project set access-demo --git-access "") || fail "project set --git-access"
	case $out in *'"git_access_state":"none"'*) ;; *) fail "project set --git-access said: $out" ;; esac
	out=$(acc --output json project show access-demo) || fail "project show"
	case $out in *'"git_access_state":"none"'*) ;; *) fail "project show said: $out" ;; esac
	out=$(acc --agent project set access-demo --git-access work 2>&1) && fail "assigned an unknown access"
	case $out in *"git-access list"*) ;; *) fail "assigning an unknown access said: $out" ;; esac
}
