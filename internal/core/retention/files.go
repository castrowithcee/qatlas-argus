package retention

import (
	"context"
	"os"
	"path/filepath"
	"time"

	"github.com/castrowithcee/qatlas-argus/internal/core"
)

// grace is how long a file or directory that no run row names stays: a run creates its log, checkout and
// temporary directory before its row is written.
const grace = time.Hour

// remove removes path inside the data directory and adds it to the result as one of kind; a path that is gone
// is not counted, and one that stays, as Windows holds a file, is skipped to be tried again next time.
func (j *job) remove(kind Kind, path string) bool {
	if _, err := os.Lstat(path); err != nil {
		return false
	}
	n, _ := core.TreeSize(context.Background(), path)
	if err := j.s.RemoveOwn(path); err != nil {
		j.res.Skipped++
		return false
	}
	j.res.Deleted[kind]++
	j.res.Bytes += n
	return true
}

// older lists the entries of dir, named by pattern, that were last changed before the cutoff.
func older(dir, pattern string, cutoff time.Time) []string {
	paths, _ := filepath.Glob(filepath.Join(dir, pattern))
	var out []string
	for _, p := range paths {
		if info, err := os.Lstat(p); err == nil && info.ModTime().Before(cutoff) {
			out = append(out, p)
		}
	}
	return out
}

// FormatBytes is core.FormatBytes.
var FormatBytes = core.FormatBytes
