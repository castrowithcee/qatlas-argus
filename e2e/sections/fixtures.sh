# fixtures: the example projects behave as later sections expect (one green and one red recipe each), and the
# tools they need exist.
section_fixtures() {
	(cd "$projects/just-demo" && just green >/dev/null) || fail "just-demo: green recipe failed"
	(cd "$projects/just-demo" && expect_fail just red) || fail "just-demo: red recipe passed"
	(cd "$projects/make-demo" && make green >/dev/null) || fail "make-demo: green recipe failed"
	(cd "$projects/make-demo" && expect_fail make red) || fail "make-demo: red recipe passed"
}
