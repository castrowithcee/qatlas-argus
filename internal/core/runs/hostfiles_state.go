package runs

import (
	"context"
	"path/filepath"

	"github.com/castrowithcee/qatlas-argus/internal/core"
)

// HostFilesState is what this machine knows of the files of a run on a host, without asking the host.
type HostFilesState struct {
	// Count and Bytes are the files the host last said it has; Removed and RemovedBytes those its size limit removed.
	Count        int
	Bytes        int64
	Removed      int
	RemovedBytes int64
	// Fetched is set once a fetch has completed, as long as the folder here exists; Omitted counts the files it left out.
	Fetched bool
	Omitted int
	// Gone is set when the host no longer had the files at the last fetch.
	Gone bool
}

// Known reports whether the host ever said the run has or had files.
func (h HostFilesState) Known() bool { return h != HostFilesState{} }

func hostFilesPath(s *core.Store, id, ext string) string {
	return filepath.Join(s.Dir(), "host-runs", id+ext)
}

// saveHostFiles stores the state of the entry; found is false where the entry is gone.
func saveHostFiles(ctx context.Context, s *core.Store, id string, h HostFilesState) (found bool, err error) {
	return changeHostRun(context.WithoutCancel(ctx), s, `UPDATE host_runs SET host_files = ?, host_bytes = ?, host_removed = ?,
		host_removed_bytes = ?, files_fetched = ?, files_omitted = ?, files_gone = ? WHERE id = ?`,
		h.Count, h.Bytes, h.Removed, h.RemovedBytes, h.Fetched, h.Omitted, h.Gone, id)
}

// checkSentFiles takes over what a host said about the files of a run, as far as it can be true.
func checkSentFiles(r *Run, sent Run) {
	if sent.SentFiles > 0 && sent.SentBytes >= 0 {
		r.SentFiles, r.SentBytes = sent.SentFiles, sent.SentBytes
	}
	if sent.FilesRemoved > 0 && sent.FilesRemovedBytes >= 0 {
		r.FilesRemoved, r.FilesRemovedBytes = sent.FilesRemoved, sent.FilesRemovedBytes
	}
}

// RemoveHostFetchFiles removes the lock and the part that fetching the files of a deleted run on a host may have left.
func RemoveHostFetchFiles(s *core.Store, id string) {
	for _, ext := range []string{".files.lock", ".part"} {
		_ = s.RemoveOwn(hostFilesPath(s, id, ext))
	}
}
