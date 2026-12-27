package tui

import (
	"context"

	"github.com/castrowithcee/qatlas-argus/internal/core"
	"github.com/castrowithcee/qatlas-argus/internal/core/runs"
)

// maxFileLines is how many files the screen of a run names.
const maxFileLines = 5

// runFiles reads the folder of a run of this device once the run has ended. The screen of a run reads itself
// again and again, so a folder that was read already, as have, is not walked again.
func (m *model) runFiles(r runs.Run, have runs.FileList) runs.FileList {
	if r.State == runs.Queued || r.State == runs.Running {
		return runs.FileList{}
	}
	if have.Dir != "" && m.store.HasRunFiles(r.ID) {
		return have
	}
	list, err := runs.Files(context.Background(), m.store, r.ID)
	if err != nil {
		return runs.FileList{}
	}
	return list
}

// fileLines names the folder of a run with its largest files, and what the size limit removed. Names are data of
// the project: the caller escapes them with the other lines.
func (m *model) fileLines(r runs.Run, list runs.FileList) []string {
	var lines []string
	if list.Dir != "" {
		lines = append(lines, m.text.Lookup(textRunFiles, list.Count, core.FormatBytes(list.Bytes), list.Dir))
		shown := list.Files[:min(len(list.Files), maxFileLines)]
		for _, f := range shown {
			lines = append(lines, m.text.Lookup(textRunFile, f.Name, core.FormatBytes(f.Bytes)))
		}
		if more := list.Count - len(shown); more > 0 {
			lines = append(lines, m.text.Lookup(textRunFilesMore, more))
		}
	}
	if r.FilesRemoved > 0 {
		lines = append(lines, m.text.Lookup(textRunFilesRemoved, r.FilesRemoved, core.FormatBytes(r.FilesRemovedBytes)))
	}
	return lines
}
