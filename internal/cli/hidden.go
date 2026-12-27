package cli

import "time"

// After a hidden input, what else was pasted is read away until none arrives for pasteQuiet, at most for pasteLimit.
// Left alone it would answer the next prompt or reach the shell and its history.
const (
	pasteQuiet = 100 * time.Millisecond
	pasteLimit = time.Second
)
