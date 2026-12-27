# recipe-env: a recipe sees the variables of its run and a temporary directory of its own, two runs at the same
# time get different values, and the directory is gone when the runs have ended. A file a recipe writes into
# QARGUS_FILES stays after a run of a commit, whose checkout is deleted, and is shown with the run.
section_recipe_env() {
	cp -R "$projects/just-demo" "$work/env-demo"
	"$qargus" project add "$work/env-demo" --name env-demo >/dev/null || fail "project add env-demo"
	"$qargus" test budget set --runs 2 >/dev/null || fail "budget set --runs"

	"$qargus" test run env-demo vars >/dev/null 2>"$work/env-1.err" &
	env_1=$!
	"$qargus" test run env-demo vars >/dev/null 2>"$work/env-2.err" &
	env_2=$!
	wait "$env_1" || fail "the first run failed: $(cat "$work/env-1.err")"
	wait "$env_2" || fail "the second run failed: $(cat "$work/env-2.err")"
	for n in 1 2; do
		line=$(grep '^run=' "$work/env-$n.err") || fail "run $n printed no variables: $(cat "$work/env-$n.err")"
		grep -q "tmp exists" "$work/env-$n.err" || fail "run $n found no temporary directory"
		case $line in
		*" project=env-demo recipe=vars commit=[] tmp="?*) ;;
		*) fail "run $n: $line" ;;
		esac
		slug=${line#*slug=}
		slug=${slug%% *}
		case $slug in [a-z]*) ;; *) fail "run $n: bad slug $slug" ;; esac
		case $slug in *[!a-z0-9-]*) fail "run $n: bad slug $slug" ;; esac
		eval "line_$n=\$line; tmp_$n=\${line#*tmp=}"
	done
	[ "$line_1" != "$line_2" ] || fail "both runs got the same values: $line_1"
	[ "$tmp_1" != "$tmp_2" ] || fail "both runs got the same temporary directory: $tmp_1"
	for d in "$tmp_1" "$tmp_2"; do [ ! -e "$d" ] || fail "the temporary directory is left: $d"; done
	"$qargus" test budget set --runs default >/dev/null || fail "budget reset"
	recipe_env_files
}

# recipe_env_files runs the commit of a project of its own, whose recipe writes into QARGUS_FILES.
recipe_env_files() {
	remote=$work/files-remote.git
	dir=$work/files-demo
	url=file://$remote
	# A path with a drive letter needs a third slash in a file URL.
	case $remote in /*) ;; *) url=file:///$remote ;; esac
	git init -q --bare "$remote" || fail "git init --bare"
	mkdir "$dir"
	printf 'shot:\n\t@echo png >"$$QARGUS_FILES/shot.png"\n' >"$dir/Makefile"
	git -C "$dir" init -q -b main || fail "git init"
	git -C "$dir" add Makefile
	git -C "$dir" -c user.name=Example -c user.email=example@example.invalid commit -q -m "demo" || fail "git commit"
	git -C "$dir" remote add origin "$url"
	git -C "$dir" push -q origin main || fail "git push"
	sha=$(git -C "$dir" rev-parse HEAD)
	"$qargus" project add "$dir" --name files-demo >/dev/null || fail "project add files-demo"

	out=$("$qargus" --output json test run files-demo shot --commit "$sha" 2>/dev/null) || fail "test run --commit: $out"
	id=$(printf '%s' "$out" | sed -n 's/.*"id":"\([0-9a-f]*\)".*/\1/p')
	out=$("$qargus" --output json test result "$id") || fail "test result $id"
	case $out in *'"name":"shot.png"'*) ;; *) fail "the file is not shown with the run: $out" ;; esac
	# Windows paths come with doubled backslashes in JSON.
	files=$(printf '%s' "$out" | sed -n 's/.*"files_dir":"\([^"]*\)".*/\1/p' | sed 's/\\\\/\//g')
	[ -f "$files/shot.png" ] || fail "the file is gone after the run of a commit: $files"
}
