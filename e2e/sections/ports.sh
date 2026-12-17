# ports: a project that asks for two ports gets them as QARGUS_PORT_1 and QARGUS_PORT_2, and two runs that are
# active at the same time get four different ports. The recipe waits for a file, so both runs are active together.
section_ports() {
	dir=$work/ports-demo
	mkdir -p "$dir"
	printf 'show:\n\t@echo "ports $$QARGUS_PORT_1 $$QARGUS_PORT_2"\n\t@i=0; while test ! -e "$$QARGUS_E2E_GO"; do i=$$((i+1)); test $$i -lt 3000 || exit 1; sleep 0.1; done\n' >"$dir/Makefile"
	"$qargus" project add "$dir" --name ports-demo >/dev/null || fail "project add ports-demo"
	expect_fail "$qargus" project set ports-demo --ports 11
	out=$("$qargus" --output json project set ports-demo --ports 2) || fail "project set --ports"
	case $out in *'"ports":2'*) ;; *) fail "project set --ports: $out" ;; esac
	out=$("$qargus" --output json project show ports-demo) || fail "project show"
	case $out in *'"ports":2'*) ;; *) fail "project show does not show the ports: $out" ;; esac
	"$qargus" test budget set --runs 2 >/dev/null || fail "budget set --runs 2"

	go_file=$work/ports-go
	for n in 1 2; do
		QARGUS_E2E_GO=$go_file "$qargus" test run ports-demo show >/dev/null 2>"$work/ports-$n.err" &
		eval "ports_$n=\$!"
		queue_wait "$work/ports-$n.err" "ports "
	done
	: >"$go_file"
	wait "$ports_1" || fail "the first run failed"
	wait "$ports_2" || fail "the second run failed"
	ports=$(sed -n 's/^ports //p' "$work/ports-1.err" "$work/ports-2.err" | tr ' ' '\n' | grep '^[0-9][0-9]*$' | sort -u)
	[ "$(printf '%s\n' "$ports" | wc -l)" -eq 4 ] || fail "expected four different ports: $(cat "$work/ports-1.err" "$work/ports-2.err")"
	# Later sections share the data folder and must not inherit two places.
	"$qargus" test budget set --runs default >/dev/null || fail "budget reset"
}
