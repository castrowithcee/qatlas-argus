# results: the JUnit XML files a run wrote and the go test -json events in its log become counts and the names of
# the failed tests; a pattern that leaves the project is refused, and a stale file is not read again. project show
# names the last run of each recipe.
section_results() {
	dir=$work/results-demo
	mkdir -p "$dir"
	cat >"$dir/justfile" <<'JUST'
junit:
    @mkdir -p out
    @printf '%s' '<testsuite name="demo"><testcase classname="demo.Cart" name="adds"/><testcase classname="demo.Cart" name="pays"><failure message="short"/></testcase><testcase name="later"><skipped/></testcase></testsuite>' > out/report.xml
    @exit 1

events:
    @rm -rf out
    @echo '{"Action":"pass","Package":"example.test/demo","Test":"TestAdd"}'
    @echo '{"Action":"pass","Package":"example.test/demo","Test":"TestPay"}'
    @echo '{"Action":"skip","Package":"example.test/demo","Test":"TestLater"}'
JUST
	"$qargus" project add "$dir" --name results-demo >/dev/null || fail "project add results-demo"
	expect_fail "$qargus" project set results-demo --junit '../elsewhere/*.xml'
	out=$("$qargus" --output json project set results-demo --junit 'out/*.xml') || fail "project set exited non-zero"
	case $out in *'"junit":"out/*.xml"'*) ;; *) fail "project set: $out" ;; esac

	code=0
	out=$("$qargus" --output json test run results-demo junit 2>/dev/null) || code=$?
	[ "$code" -ne 0 ] || fail "the junit recipe exited zero"
	case $out in *'"passed":1,"failed":1,"skipped":1,"format":"junit"'*) ;; *) fail "junit summary: $out" ;; esac
	run_id=$(printf '%s' "$out" | sed -n 's/.*"id":"\([0-9a-f]*\)".*/\1/p')
	out=$("$qargus" --output json test result --failures "$run_id") || fail "result --failures exited non-zero"
	case $out in *'"suite":"demo.Cart"'*'"name":"pays"'*) ;; *) fail "failures: $out" ;; esac

	out=$("$qargus" --output json project show results-demo) || fail "project show exited non-zero"
	case $out in *'{"name":"events","source":"just"}'*'"last_run":{"args":[],"id":"'"$run_id"'","started":"'*'","state":"failed"},"name":"junit","open_failures":[{"args":[],"id":"'"$run_id"'"'*) ;; *) fail "project show: the last runs: $out" ;; esac
	out=$("$qargus" --output table project show results-demo) || fail "project show as a table exited non-zero"
	case $out in *'just events never run'*'just junit failed '*" $run_id"*) ;; *) fail "project show as a table: $out" ;; esac

	out=$("$qargus" --output json test run results-demo events 2>/dev/null) || fail "the events recipe exited non-zero"
	case $out in *'"passed":2,"failed":0,"skipped":1,"format":"gotest"'*) ;; *) fail "go test summary: $out" ;; esac
}
