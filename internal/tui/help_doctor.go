package tui

import (
	"io/fs"
	"slices"
	"strings"

	"github.com/castrowithcee/qatlas-kit/doctor/doctorview"
)

// helpTree adds the topic of the findings from the kit to the pages of the interface. Its page about repairs
// stays out, as the interface offers none.
type helpTree struct{ own, view fs.FS }

const doctorTopic = "doctor"

func newHelpTree(own fs.FS) helpTree { return helpTree{own, doctorview.HelpPages()} }

func (t helpTree) side(name string) fs.FS {
	if name == doctorTopic || strings.HasPrefix(name, doctorTopic+"/") {
		return t.view
	}
	return t.own
}

func (t helpTree) Open(name string) (fs.File, error) { return t.side(name).Open(name) }

func (t helpTree) ReadDir(name string) ([]fs.DirEntry, error) {
	entries, err := fs.ReadDir(t.side(name), name)
	switch {
	case err != nil:
		return nil, err
	case name == doctorTopic:
		entries = slices.DeleteFunc(entries, func(e fs.DirEntry) bool { return strings.HasPrefix(e.Name(), "repair.") })
	case name == ".":
		view, err := fs.ReadDir(t.view, name)
		if err != nil {
			return nil, err
		}
		entries = append(entries, view...)
		slices.SortFunc(entries, func(a, b fs.DirEntry) int { return strings.Compare(a.Name(), b.Name()) })
	}
	return entries, nil
}
