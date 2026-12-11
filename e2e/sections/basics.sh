# basics: the program starts, prints its version and help, and leaves the isolated home untouched.
section_basics() {
	out=$("$qargus" version) || fail "qargus version exited non-zero"
	case $out in "qargus "?*) ;; *) fail "unexpected version output: $out" ;; esac
	out=$("$qargus" help) || fail "qargus help exited non-zero"
	case $out in *Usage:*) ;; *) fail "help has no usage text" ;; esac
	[ -z "$(ls -A "$home")" ] || fail "version and help wrote into the home: $(ls -A "$home")"
}
