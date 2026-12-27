package runs

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"hash"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"

	"github.com/castrowithcee/qatlas-kit/fileretry"

	"github.com/castrowithcee/qatlas-argus/internal/core"
)

// HostFile is a file as a host names it: its path below the folder of the run with "/", and its size.
type HostFile struct {
	Name  string
	Bytes int64
}

// The reasons why a file of a host is not fetched.
const (
	OmitTooLarge       = "too-large"       // it does not fit within the size limit of the files of a run here
	OmitUnsafeName     = "unsafe-name"     // its name cannot be written safely on every system
	OmitCollision      = "collision"       // its name is the same as another on some system, or names a folder too
	OmitTooMany        = "too-many"        // the host named more files than are taken from one run
	OmitUnreadableName = "unreadable-name" // the host cannot send its name
)

// Omission is the files left out for one reason.
type Omission struct {
	Reason string
	Count  int
	Bytes  int64
}

// FilesFetched is the outcome of a fetch of the files of a run on a host.
type FilesFetched struct {
	// Dir is the folder of the files here, empty where there is none.
	Dir string
	// Fetched and FetchedBytes are the files written now, Present and PresentBytes those that were here already.
	Fetched      int
	FetchedBytes int64
	Present      int
	PresentBytes int64
	Omitted      []Omission
	// Limit is the size limit of the files of a run of this machine.
	Limit int64
	// HostRemoved is how many files the size limit of the host had removed.
	HostRemoved int
	// Gone is set when the host no longer has the files it had, or no longer knows the run.
	Gone bool
}

// OmissionText says why files are left out, for a person; limit is the size limit of the files of a run here.
func OmissionText(o Omission, limit int64) string {
	why := o.Reason
	switch o.Reason {
	case OmitTooLarge:
		why = "not fitting within the limit of " + core.FormatBytes(limit) + " for the files of a run on this machine (see `qargus retention set --files`)"
	case OmitUnsafeName:
		why = "a name that cannot be written safely on every system"
	case OmitCollision:
		why = "a name that is the same as another on some system"
	case OmitTooMany:
		why = "more files than are taken from one run"
	case OmitUnreadableName:
		why = "a name the host cannot send"
	}
	files := "files"
	if o.Count == 1 {
		files = "file"
	}
	return fmt.Sprintf("%d %s (%s): %s", o.Count, files, core.FormatBytes(o.Bytes), why)
}

// Omit adds count files of bytes to those left out for reason.
func (f *FilesFetched) Omit(reason string, count int, bytes int64) {
	if count <= 0 {
		return
	}
	for i := range f.Omitted {
		if f.Omitted[i].Reason == reason {
			f.Omitted[i].Count += count
			f.Omitted[i].Bytes += bytes
			return
		}
	}
	f.Omitted = append(f.Omitted, Omission{reason, count, bytes})
}

// HostFetch writes the file a host names to w and returns the SHA-256 in hex the host gives for it.
type HostFetch func(name string, w io.Writer) (sum string, err error)

var (
	// ErrFilesBusy is returned while another process fetches the files of the run.
	ErrFilesBusy  = errors.New("another qargus process fetches the files of this run")
	errWrongBytes = errors.New("what the host sent does not match the file it announced")
)

// FetchableRun refuses a run whose files cannot be fetched: one of this machine, whose files are here, and one that
// has not ended.
func FetchableRun(r Run) error {
	switch {
	case r.Host == "":
		return fmt.Errorf("%w: run %s ran on this machine, so its files are here already", core.ErrInvalid, r.ID)
	case r.State == Queued || r.State == Running || r.State == Pending:
		return fmt.Errorf("%w: run %s has not ended here yet, so there are no files to fetch", core.ErrInvalid, r.ID)
	}
	return nil
}

// HostFilesMissing is the outcome for a run its host no longer knows.
func HostFilesMissing(ctx context.Context, s *core.Store, r Run) (FilesFetched, error) {
	entry, err := getHostRun(ctx, s, r.ID)
	if err != nil {
		return FilesFetched{}, err
	}
	state := entry.HostFiles
	state.Gone = true
	out := FilesFetched{Limit: s.FilesLimit(ctx), HostRemoved: state.Removed, Gone: true}
	if s.HasRunFiles(r.ID) {
		out.Dir = s.RunFilesDir(r.ID)
	}
	_, err = saveHostFiles(ctx, s, r.ID, state)
	return out, err
}

// FetchHostFiles writes the files listed of the run r on a host into its folder here, with fetch for each file that is
// not there yet. unnamed is what the host could not list. Every name is checked before anything is written, the
// folder keeps within the size limit, the largest files left out first, and a file appears under its name only once
// it is complete and matches its checksum. Files that were fetched before are kept, so a broken fetch can be repeated.
func FetchHostFiles(ctx context.Context, s *core.Store, r Run, listed []HostFile, unnamed Omission, fetch HostFetch) (FilesFetched, error) {
	out := FilesFetched{Limit: s.FilesLimit(ctx)}
	if err := FetchableRun(r); err != nil {
		return out, err
	}
	release, err := lockHostFiles(s, r.ID)
	if err != nil {
		return out, err
	}
	defer release()
	entry, err := getHostRun(ctx, s, r.ID)
	if err != nil {
		return out, err
	}
	state := entry.HostFiles
	out.HostRemoved = state.Removed
	out.Omit(OmitUnreadableName, unnamed.Count, unnamed.Bytes)
	local, err := s.RunFileList(ctx, r.ID)
	if err != nil {
		return out, err
	}
	chosen := choose(listed, local, &out)
	if err := writeHostFiles(ctx, s, r.ID, chosen, fetch, &out); err != nil {
		return out, err
	}
	noteFetched(s, r.ID, listed, unnamed, &state, &out)
	found, err := saveHostFiles(ctx, s, r.ID, state)
	// A run deleted meanwhile takes its files with it.
	if err == nil && !found {
		return out, errors.Join(fmt.Errorf("%w: no run %q", ErrNoRun, r.ID), s.RemoveRunFiles(r.ID))
	}
	return out, err
}

// writeHostFiles brings the chosen files into the folder of the run and counts them in out.
func writeHostFiles(ctx context.Context, s *core.Store, id string, chosen []HostFile, fetch HostFetch, out *FilesFetched) error {
	if len(chosen) == 0 {
		return nil
	}
	w := &hostWriter{s: s, id: id}
	if err := w.open(); err != nil {
		return err
	}
	defer w.close()
	out.Dir = s.RunFilesDir(id)
	for _, f := range chosen {
		if err := ctx.Err(); err != nil {
			return err
		}
		present, err := w.put(f, fetch)
		switch {
		case errors.Is(err, errSameFile):
			out.Omit(OmitCollision, 1, f.Bytes)
		case err != nil:
			return fmt.Errorf("the file %q of run %s: %w", CleanName(f.Name), id, err)
		case present:
			out.Present, out.PresentBytes = out.Present+1, out.PresentBytes+f.Bytes
		default:
			out.Fetched, out.FetchedBytes = out.Fetched+1, out.FetchedBytes+f.Bytes
		}
	}
	return nil
}

// noteFetched brings the state of the run up to date after a complete fetch.
func noteFetched(s *core.Store, id string, listed []HostFile, unnamed Omission, state *HostFilesState, out *FilesFetched) {
	omitted := 0
	for _, o := range out.Omitted {
		omitted += o.Count
	}
	count, size := len(listed)+unnamed.Count, unnamed.Bytes
	for _, f := range listed {
		size += max(f.Bytes, 0)
	}
	if count == 0 && state.Count > 0 {
		out.Gone, state.Gone = true, true
		if s.HasRunFiles(id) {
			out.Dir = s.RunFilesDir(id)
		}
		return
	}
	state.Count, state.Bytes, state.Gone, state.Fetched, state.Omitted = count, size, false, true, omitted
}

// lockHostFiles keeps a second process from writing the files of the run at the same time.
func lockHostFiles(s *core.Store, id string) (release func(), err error) {
	p := hostFilesPath(s, id, ".files.lock")
	if err := os.MkdirAll(filepath.Dir(p), 0o700); err != nil {
		return nil, err
	}
	f, err := os.OpenFile(p, os.O_RDWR|os.O_CREATE, 0o600)
	if err != nil {
		return nil, err
	}
	if free, err := tryLock(f); err != nil || !free {
		_ = f.Close()
		return nil, errors.Join(ErrFilesBusy, err)
	}
	return func() { _ = unlock(f); _ = f.Close() }, nil
}

var errSameFile = errors.New("the name leads to a file that another name of this run has")

// hostWriter writes the files of one run through a root of the data directory, so no name can lead out of it.
type hostWriter struct {
	s    *core.Store
	id   string
	root *os.Root
	// seen are the files of the names that are not plain ASCII, which a system may fold in its own way.
	seen []fs.FileInfo
}

func (w *hostWriter) open() error {
	if err := w.s.MakeRunFiles(w.id); err != nil && !errors.Is(err, fs.ErrExist) {
		return err
	}
	if !w.s.HasRunFiles(w.id) {
		return errors.New("the folder of the files of the run is not a directory")
	}
	var err error
	w.root, err = os.OpenRoot(w.s.Dir())
	return err
}

func (w *hostWriter) close() {
	_ = w.root.Remove(w.part())
	_ = w.root.Close()
}

// part is where a file is written before it has its name: outside the folder, so it never shows as a file of the run.
func (w *hostWriter) part() string { return filepath.Join("host-runs", w.id+".part") }

// put brings one file into the folder and reports whether it was there already.
func (w *hostWriter) put(f HostFile, fetch HostFetch) (present bool, err error) {
	dir := filepath.Join("files", w.id)
	parent, base := path.Split(f.Name)
	for _, p := range splitPath(parent) {
		dir = filepath.Join(dir, p)
		if err := w.root.Mkdir(dir, 0o700); err != nil && !errors.Is(err, fs.ErrExist) {
			return false, err
		}
		if info, err := w.root.Lstat(dir); err != nil || !info.IsDir() {
			return false, errors.Join(fmt.Errorf("%s is not a directory", dir), err)
		}
	}
	target := filepath.Join(dir, base)
	if info, err := w.root.Lstat(target); err == nil {
		if w.another(f.Name, info) {
			return false, errSameFile
		}
		// A file only gets its name once it is complete.
		if info.Mode().IsRegular() && info.Size() == f.Bytes {
			w.note(f.Name, info)
			return true, nil
		}
	}
	if err := w.receive(f, fetch); err != nil {
		return false, err
	}
	err = fileretry.Do(func() error { return w.root.Rename(w.part(), target) }, fileretry.Options{Transient: fileretry.Transient})
	if err != nil {
		return false, err
	}
	if info, err := w.root.Lstat(target); err == nil {
		w.note(f.Name, info)
	}
	return false, nil
}

func (w *hostWriter) another(name string, info fs.FileInfo) bool {
	if isASCII(name) {
		return false
	}
	for _, s := range w.seen {
		if os.SameFile(s, info) {
			return true
		}
	}
	return false
}

func (w *hostWriter) note(name string, info fs.FileInfo) {
	if !isASCII(name) {
		w.seen = append(w.seen, info)
	}
}

// receive writes the file to the part, never more than announced, and checks its size and checksum.
func (w *hostWriter) receive(f HostFile, fetch HostFetch) error {
	_ = w.root.Remove(w.part()) // left by a fetch that was killed
	out, err := w.root.OpenFile(w.part(), os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return err
	}
	c := &checkedWriter{w: out, left: f.Bytes, sum: sha256.New()}
	sum, err := fetch(f.Name, c)
	if err == nil && (c.left != 0 || sum != hex.EncodeToString(c.sum.Sum(nil))) {
		err = errWrongBytes
	}
	return errors.Join(err, out.Close())
}

type checkedWriter struct {
	w    io.Writer
	left int64
	sum  hash.Hash
}

func (c *checkedWriter) Write(p []byte) (int, error) {
	if int64(len(p)) > c.left {
		return 0, errWrongBytes
	}
	c.left -= int64(len(p))
	_, _ = c.sum.Write(p)
	return c.w.Write(p)
}
