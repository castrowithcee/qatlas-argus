package cli

import "testing"

// terminal makes the run look like one of a person at a terminal, or not.
func terminal(t *testing.T, on bool) {
	t.Helper()
	old := atTerminal
	t.Cleanup(func() { atTerminal = old })
	atTerminal = func() bool { return on }
}
