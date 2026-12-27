package runs

import (
	"context"
	"fmt"
	"io"
	"path/filepath"
	"strings"
	"unicode"

	"github.com/castrowithcee/qatlas-argus/internal/core"
)

// MaxListedFiles is how many files of a run are listed by name; the count and the size cover all of them.
const MaxListedFiles = 20

// File is a file of a run as it is shown: its path below the folder, with "/" and without control characters.
type File struct {
	Name  string `json:"name"`
	Bytes int64  `json:"bytes"`
}

// FileList is what the folder of a run holds.
type FileList struct {
	// Dir is the folder, empty for a run that has none.
	Dir string
	// Files are the largest files, the largest first, at most MaxListedFiles.
	Files []File
	// Count and Bytes cover all files of the folder.
	Count int
	Bytes int64
}

// Files reads the folder of the run with the id. Links are neither listed nor followed.
func Files(ctx context.Context, s *core.Store, id string) (FileList, error) {
	var list FileList
	if !s.HasRunFiles(id) {
		return list, ctx.Err()
	}
	all, err := s.RunFileList(ctx, id)
	if err != nil {
		return list, err
	}
	list.Dir, list.Count = s.RunFilesDir(id), len(all)
	for i, f := range all {
		list.Bytes += f.Bytes
		if i < MaxListedFiles {
			list.Files = append(list.Files, File{Name: CleanName(filepath.ToSlash(f.Name)), Bytes: f.Bytes})
		}
	}
	return list, nil
}

// CleanName makes a name a recipe chose safe to print: control and format characters and invalid bytes become "?".
func CleanName(name string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsControl(r) || unicode.Is(unicode.Cf, r) || r == unicode.ReplacementChar {
			return '?'
		}
		return r
	}, strings.ToValidUTF8(name, "?"))
}

// settleFiles brings the folder of an ended run within its size limit, notes on the run what went, and removes a
// folder that stayed empty. A failure only goes to the log: it never changes the result of the run.
func settleFiles(ctx context.Context, s *core.Store, id string, log io.Writer) {
	limit := s.FilesLimit(ctx)
	n, freed, err := s.TrimRunFiles(ctx, id, limit)
	if n > 0 {
		_, _ = fmt.Fprintf(log, "qargus: removed %d files (%s), the largest first, to keep the files of the run within %s\n",
			n, core.FormatBytes(freed), core.FormatBytes(limit))
		if _, uerr := s.SQL().ExecContext(ctx, `UPDATE runs SET files_removed = ?, files_removed_bytes = ? WHERE id = ?`, n, freed, id); uerr != nil {
			_, _ = fmt.Fprintf(log, "qargus: the removed files could not be noted on the run: %v\n", uerr)
		}
	}
	if err != nil {
		_, _ = fmt.Fprintf(log, "qargus: the files of the run could not be kept within their size limit: %v\n", err)
	}
	_ = s.RemoveEmptyRunFiles(id)
}
