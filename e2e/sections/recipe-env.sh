# recipe-env: a recipe sees the variables of its run and a temporary directory of its own, two runs at the same
# time get different values, and the directory is gone when the runs have ended.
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
}
