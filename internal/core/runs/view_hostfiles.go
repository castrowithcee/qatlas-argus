package runs

import (
	"github.com/castrowithcee/qatlas-kit/output"

	"github.com/castrowithcee/qatlas-argus/internal/core"
)

// FetchCommand is the command that brings the files of the run with the local ID id from its host.
func FetchCommand(id string) string { return "qargus test fetch " + id }

// HostFileFields are what is known of the files of a run on a host, which lie there; the fields files_* are those of
// this machine. All are null for a run whose host never said it has any, as for a run of this machine. text gives the
// sizes in the form a person reads them.
func HostFileFields(r Run, text bool) []output.Field {
	f := []output.Field{{Name: "host_files"}, {Name: "host_files_bytes"}, {Name: "host_files_removed"},
		{Name: "host_files_removed_bytes"}, {Name: "host_files_fetched"}, {Name: "host_files_omitted"},
		{Name: "host_files_gone"}, {Name: "host_files_command"}}
	h := r.HostFiles
	if r.Host == "" || !h.Known() {
		return f
	}
	size := func(n int64) any {
		if text {
			return core.FormatBytes(n)
		}
		return n
	}
	f[0].Value, f[1].Value, f[4].Value, f[6].Value = int64(h.Count), size(h.Bytes), h.Fetched, h.Gone
	if h.Removed > 0 {
		f[2].Value, f[3].Value = int64(h.Removed), size(h.RemovedBytes)
	}
	if h.Fetched && h.Omitted > 0 {
		f[5].Value = int64(h.Omitted)
	}
	if h.Count > 0 && !h.Gone && (!h.Fetched || h.Omitted > 0) {
		f[7].Value = FetchCommand(r.ID)
	}
	return f
}
