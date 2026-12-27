package service

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"unicode/utf8"

	"github.com/castrowithcee/qatlas-kit/output"

	"github.com/castrowithcee/qatlas-argus/internal/core/runs"
	"github.com/castrowithcee/qatlas-argus/internal/protocol"
)

const (
	// listBytes bounds the encoded entries of one files message, fileChunk the bytes of one data message; both stay
	// far below protocol.MaxMessage, also after the base64 of the data.
	listBytes = 256 << 10
	fileChunk = 256 << 10
)

// filesRun refuses a request for files the client or the run does not allow. It returns the ID of the run.
func (sv *server) filesRun(ctx context.Context, req protocol.Request, version int) (string, *protocol.Error) {
	if version < 7 {
		return "", invalid("unknown command %q in protocol %d; it needs protocol 7", req.Command, version)
	}
	if req.Run == "" {
		return "", invalid("%s needs the run", req.Command)
	}
	r, err := runs.GetOwn(ctx, sv.store, req.Run)
	if err != nil {
		return "", failure(err)
	}
	if r.State == runs.Queued || r.State == runs.Running {
		return "", invalid("run %s has not ended, so its files are not final", r.ID)
	}
	return r.ID, nil
}

// testFiles sends the regular files of the folder of a run. It holds no lock and no transaction while it sends.
func (sv *server) testFiles(ctx context.Context, req protocol.Request, version int, out sender) error {
	id, perr := sv.filesRun(ctx, req, version)
	if perr != nil {
		return out.fail(perr)
	}
	files, err := sv.store.RunFileList(ctx, id)
	if err != nil {
		return out.fail(failure(err))
	}
	done := protocol.Message{Type: protocol.TypeDone}
	var part []protocol.File
	size := 0
	for _, f := range files {
		// JSON would replace invalid bytes, and the changed name would not be found again.
		if !utf8.ValidString(f.Name) {
			done.Count, done.Size = done.Count+1, done.Size+f.Bytes
			continue
		}
		e := protocol.File{Name: filepath.ToSlash(f.Name), Bytes: f.Bytes}
		b, err := json.Marshal(e)
		if err != nil {
			return err
		}
		if size+len(b) > listBytes && len(part) > 0 {
			if err := out.send(protocol.Message{Type: protocol.TypeFiles, Files: part}); err != nil {
				return err
			}
			part, size = nil, 0
		}
		part, size = append(part, e), size+len(b)+1
	}
	if len(part) > 0 {
		if err := out.send(protocol.Message{Type: protocol.TypeFiles, Files: part}); err != nil {
			return err
		}
	}
	return out.send(done)
}

// testFetch sends one file of a run in parts, then its size and checksum. A file that changes meanwhile ends in an
// error instead.
func (sv *server) testFetch(ctx context.Context, req protocol.Request, version int, out sender) error {
	id, perr := sv.filesRun(ctx, req, version)
	if perr != nil {
		return out.fail(perr)
	}
	f, before, err := sv.store.OpenRunFile(id, req.File)
	if errors.Is(err, fs.ErrNotExist) {
		return out.fail(&protocol.Error{Code: string(output.CodeNotFound), Message: fmt.Sprintf("run %s has no file %q", id, req.File),
			NextStep: "List the files of the run again."})
	}
	if err != nil {
		return out.fail(failure(err))
	}
	defer f.Close()
	sum := sha256.New()
	buf := make([]byte, fileChunk)
	var sent int64
	// One byte more than the size shows a file that grew.
	in := io.LimitReader(f, before.Size()+1)
	for {
		n, err := io.ReadFull(in, buf)
		if n > 0 && sent+int64(n) <= before.Size() {
			_, _ = sum.Write(buf[:n])
			if err := out.send(protocol.Message{Type: protocol.TypeData, Data: buf[:n]}); err != nil {
				return err
			}
		}
		sent += int64(n)
		if errors.Is(err, io.EOF) || errors.Is(err, io.ErrUnexpectedEOF) {
			break
		}
		if err != nil {
			return out.fail(failure(err))
		}
	}
	if sent != before.Size() || !sv.unchanged(id, req.File, f, before) {
		return out.fail(&protocol.Error{Code: string(output.CodeRuntime),
			Message:  fmt.Sprintf("the file %q of run %s changed or was removed while it was sent", req.File, id),
			NextStep: "Fetch the files of the run again."})
	}
	return out.send(protocol.Message{Type: protocol.TypeDone, Size: sent, Sum: hex.EncodeToString(sum.Sum(nil))})
}

// unchanged reports whether the name still leads to the open file, with the size and time it had.
func (sv *server) unchanged(id, name string, f *os.File, before fs.FileInfo) bool {
	now, err := f.Stat()
	if err != nil || now.Size() != before.Size() || !now.ModTime().Equal(before.ModTime()) {
		return false
	}
	again, info, err := sv.store.OpenRunFile(id, name)
	if err != nil {
		return false
	}
	_ = again.Close()
	return os.SameFile(info, before)
}
