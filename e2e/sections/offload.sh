# offload: two services run as hosts. The same call runs locally without a setting, on the first host once a pattern
# matches, with the commit, and on the second with the first off and the reason named. Skipped outside Linux, where
# the service does not run.
section_offload() {
	case $(uname -s) in
	Linux) ;;
	*)
		printf 'e2e: section offload skipped: the service runs on Linux only\n'
		return 0
		;;
	esac
	dir=$work/offload-demo
	git_user="-c user.name=Example -c user.email=example@example.invalid"
	git init -q --bare "$work/offload-remote.git" || fail "git init --bare"
	mkdir "$dir"
	printf 'green:\n\t@echo ok\n' >"$dir/Makefile"
	git -C "$dir" init -q -b main || fail "git init"
	git -C "$dir" add Makefile
	git -C "$dir" $git_user commit -q -m "demo" || fail "git commit"
	git -C "$dir" remote add origin "file://$work/offload-remote.git"
	git -C "$dir" push -q origin main || fail "git push"
	sha=$(git -C "$dir" rev-parse HEAD)
	"$qargus" project add "$dir" --name offload-demo >/dev/null || fail "project add offload-demo"
	offload_serve 1
	offload1_pid=$served
	offload_serve 2
	offload2_pid=$served

	out=$("$qargus" --output json test run offload-demo green 2>/dev/null) || fail "test run without a setting"
	case $out in *'"host":'*) fail "a run without a setting went to a host: $out" ;; *'"state":"passed"'*) ;; *) fail "test run: $out" ;; esac

	"$qargus" offload set --recipes 'gre*' --order offload1,offload2 >/dev/null || fail "offload set"
	out=$("$qargus" --output json test run offload-demo green 2>"$work/offload.err") || fail "offloaded run: $(cat "$work/offload.err")"
	case $out in *'"state":"passed"'*'"commit":"'"$sha"'"'*'"host":"offload1"'*) ;; *) fail "offloaded run: $out" ;; esac

	kill "$offload1_pid" 2>/dev/null
	wait "$offload1_pid" 2>/dev/null || true
	offload1_pid=
	out=$("$qargus" --output json test run offload-demo green 2>"$work/offload.err") || fail "run past the first host: $(cat "$work/offload.err")"
	case $out in *'"host":"offload2"'*) ;; *) fail "run past the first host: $out" ;; esac
	grep -q 'host offload1 left out: ' "$work/offload.err" || fail "no reason: $(cat "$work/offload.err")"

	offload_stop
	"$qargus" offload set --recipes '' --order '' >/dev/null || fail "offload set back"
	"$qargus" host remove offload1 --yes >/dev/null || fail "host remove offload1"
	"$qargus" host remove offload2 --yes >/dev/null || fail "host remove offload2"
}

# offload_serve starts the service of host number $1 with its own data folder, leaves its process in served and
# registers the project and the host.
offload_serve() {
	data=$work/offload$1-data
	rt=$work/offload$1-run
	mkdir -p "$data" "$rt"
	QARGUS_DATA_DIR=$data XDG_RUNTIME_DIR=$rt "$qargus" serve >/dev/null 2>"$work/offload$1-serve.err" &
	served=$!
	i=0
	until [ -S "$rt/qatlas-argus/serve.sock" ]; do
		i=$((i + 1))
		[ "$i" -lt $((300 * ${TEST_TIME_SCALE:-1})) ] || fail "host $1 did not listen: $(cat "$work/offload$1-serve.err")"
		sleep 0.1
	done
	QARGUS_DATA_DIR=$data "$qargus" project add "$dir" --name offload-demo >/dev/null || fail "project add on host $1"
	"$qargus" host add "offload$1" "$rt/qatlas-argus/serve.sock" >/dev/null || fail "host add $1"
}

# offload_stop ends the services that run; also called from the exit trap of run.sh.
offload_stop() {
	for p in "${offload1_pid:-}" "${offload2_pid:-}"; do
		[ -z "$p" ] || { kill "$p" 2>/dev/null; wait "$p" 2>/dev/null || true; }
	done
	offload1_pid= offload2_pid=
	return 0
}
