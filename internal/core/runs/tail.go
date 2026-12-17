package runs

import (
	"io"
	"os"
	"strings"
	"time"
)

// tailBytes bounds what Tail reads from the end of a log.
const tailBytes = 64 << 10

// Tail returns at most n of the last lines of the log at path. A carriage return starts the line again, as a
// terminal shows a progress line. The lines are output of the project: the caller makes them safe to show.
func Tail(path string, n int) ([]string, error) {
	lines, _, err := TailAt(path, n)
	return lines, err
}

// TailAt is Tail that also returns the offset the lines end at, so a Follow can continue from there without a
// gap or a repeat.
func TailAt(path string, n int) ([]string, int64, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, 0, err
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil {
		return nil, 0, err
	}
	size := info.Size()
	from := max(size-tailBytes, 0)
	b, err := io.ReadAll(io.NewSectionReader(f, from, size-from))
	if err != nil {
		return nil, 0, err
	}
	lines := strings.Split(strings.TrimRight(string(b), "\n"), "\n")
	if from > 0 && len(lines) > 1 {
		lines = lines[1:] // the first line is cut
	}
	if len(lines) == 1 && lines[0] == "" {
		return nil, size, nil
	}
	for i, l := range lines {
		l = strings.TrimRight(l, "\r")
		lines[i] = l[strings.LastIndex(l, "\r")+1:]
	}
	return lines[max(len(lines)-n, 0):], size, nil
}

// Follow writes the log to w as it grows and returns once the run has ended and the whole log is written.
func (h *Handle) Follow(w io.Writer) error {
	f, err := os.Open(h.run.Log)
	if err != nil {
		return err
	}
	defer f.Close()
	for {
		if _, err := io.Copy(w, f); err != nil {
			return err
		}
		select {
		case <-h.done:
			_, err := io.Copy(w, f)
			return err
		case <-time.After(pollEvery):
		}
	}
}
