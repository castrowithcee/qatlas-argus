# overview: a recipe whose last run failed shows under failed in the overview with its run id, project and recipe,
# and is gone once a later run of the same recipe has passed without arguments, but not after the pass of a part. On Linux,
# where the service runs, a watched project whose remote cannot be read shows under watch until a query succeeds.
section_overview() {
	mkdir "$work/overview-demo"
	printf 'flip part="":\n    @echo "flip ran"; test -n "{{part}}" || test -f ok\n' >"$work/overview-demo/justfile"
	"$qargus" project add "$work/overview-demo" --name overview-demo >/dev/null || fail "project add overview-demo"
	code=0
	out=$("$qargus" --output json test run overview-demo flip 2>/dev/null) || code=$?
	[ "$code" -ne 0 ] || fail "flip without its file exited zero"
	flip_id=$(printf '%s' "$out" | sed -n 's/.*"id":"\([0-9a-f]*\)".*/\1/p')
	[ -n "$flip_id" ] || fail "no run id in: $out"
	out=$("$qargus" --output json overview) || fail "overview exited non-zero"
	case $out in
	*'"section":"failed","id":"'"$flip_id"'","project":"overview-demo","recipe":"flip","args":[],"state":"failed"'*) ;;
	*) fail "the failed run is not in the overview: $out" ;;
	esac
	case $out in *'"section":"service"'*) ;; *) fail "no service in the overview: $out" ;; esac

	"$qargus" test run overview-demo flip -- one >/dev/null 2>&1 || fail "flip of a part failed"
	out=$("$qargus" --output json overview) || fail "overview exited non-zero"
	case $out in *'"id":"'"$flip_id"'"'*) ;; *) fail "the pass of a part hid the failure of the whole: $out" ;; esac
	out=$("$qargus" --output json project show overview-demo) || fail "project show exited non-zero"
	case $out in *'"last_run":{"args":["one"],'*) ;; *) fail "project show does not name the part: $out" ;; esac
	case $out in *'"open_failures":[{"args":[],"id":"'"$flip_id"'"'*) ;; *) fail "project show hides the failure: $out" ;; esac

	: >"$work/overview-demo/ok"
	"$qargus" test run overview-demo flip >/dev/null 2>&1 || fail "flip with its file failed"
	out=$("$qargus" --output json overview) || fail "overview exited non-zero"
	case $out in *'"project":"overview-demo","recipe":"flip"'*) fail "a recipe that passed since is still failed: $out" ;; esac

	[ "$(uname -s)" != Linux ] || overview_watch
}

# overview_watch lets the service query a remote that is missing at first.
overview_watch() {
	remote=$work/overview-remote.git
	watch_run=$work/overview-run
	mkdir -p "$watch_run"
	git -C "$work/overview-demo" init -q -b main || fail "git init"
	git -C "$work/overview-demo" remote add origin "file://$remote"
	"$qargus" project set overview-demo --watch-branches main --watch-recipe flip >/dev/null || fail "project set --watch"
	watch_start
	overview_wait_watch yes "a remote that cannot be read is not in the overview"
	git init -q --bare "$remote" || fail "git init --bare"
	overview_wait_watch no "a query that succeeded leaves the row in the overview"
	watch_stop
}

# overview_wait_watch waits with a limit until the overview names the project under watch, or no longer does.
overview_wait_watch() {
	i=0
	while :; do
		out=$("$qargus" --output json overview) || fail "overview exited non-zero"
		case $out in *'"section":"watch","id":null,"project":"overview-demo"'*) seen=yes ;; *) seen=no ;; esac
		[ "$seen" != "$1" ] || return 0
		i=$((i + 1))
		[ "$i" -lt $((100 * ${TEST_TIME_SCALE:-1})) ] || fail "$2: $out"
		sleep 0.1
	done
}
