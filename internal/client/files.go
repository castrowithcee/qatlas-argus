package client

import (
	"context"
	"errors"
	"fmt"
	"io"

	"github.com/castrowithcee/qatlas-kit/output"

	"github.com/castrowithcee/qatlas-argus/internal/core"
	"github.com/castrowithcee/qatlas-argus/internal/core/runs"
	"github.com/castrowithcee/qatlas-argus/internal/protocol"
)

// maxHostFiles bounds the names taken from one run of a host.
const maxHostFiles = 20000

// FetchFiles brings the files of a run this machine started on a host, as runs.Get returned it, into the folder of
// the run here. Only the service the run was started on is asked, and nothing is transferred but on this call. A host
// that works on the data directory of this machine has nothing to fetch, as for a run of this machine.
func FetchFiles(ctx context.Context, s *core.Store, r runs.Run) (runs.FilesFetched, error) {
	var none runs.FilesFetched
	if err := runs.FetchableRun(r); err != nil {
		return none, err
	}
	own, err := s.Instance(ctx)
	if err != nil {
		return none, err
	}
	if r.HostInstance == own {
		return none, fmt.Errorf("%w: the host of run %s works on the data directory of this machine, so there is nothing to fetch", core.ErrInvalid, r.ID)
	}
	if r.HostInstance == "" {
		return none, needsFiles(fmt.Sprintf("the host of run %s spoke a protocol before 5 when the run started, so its files cannot be fetched", r.ID))
	}
	c, err := reach(ctx, s, r)
	if err != nil {
		return none, err
	}
	defer c.Close()
	if c.version < 7 {
		return none, needsFiles(fmt.Sprintf("the qargus service speaks protocol %d, but fetching files needs protocol 7", c.version))
	}
	listed, unnamed, extra, err := c.listFiles(ctx, r.HostRun)
	if isNotFound(err) {
		return runs.HostFilesMissing(ctx, s, r)
	}
	if err != nil {
		return none, err
	}
	out, err := runs.FetchHostFiles(ctx, s, r, listed, unnamed, func(name string, w io.Writer) (string, error) {
		return c.fetchFile(ctx, r.HostRun, name, w)
	})
	out.Omit(extra.Reason, extra.Count, extra.Bytes)
	return out, err
}

// ErrHostTooOld is why the files of a run cannot be fetched from a host that runs an older qargus.
var ErrHostTooOld = errors.New("the qargus on the host is too old to send files")

func needsFiles(message string) error {
	return oldHostError{&protocol.Error{Code: string(output.CodeInvalidRequest), Message: message,
		NextStep: "Update qargus on the host with `qargus update` and restart the service."}}
}

// oldHostError is the refusal of the protocol that is also ErrHostTooOld.
type oldHostError struct{ cause *protocol.Error }

func (e oldHostError) Error() string   { return e.cause.Error() }
func (e oldHostError) Unwrap() []error { return []error{e.cause, ErrHostTooOld} }

// listFiles returns the files of a run, what the host could not name, and what is beyond maxHostFiles.
func (c *Client) listFiles(ctx context.Context, id string) (listed []runs.HostFile, unnamed, extra runs.Omission, err error) {
	extra.Reason = runs.OmitTooMany
	err = c.exchange(ctx, protocol.Request{Command: protocol.CmdFiles, Run: id}, func(m protocol.Message) (bool, error) {
		if m.Type == protocol.TypeDone {
			unnamed.Count, unnamed.Bytes = max(m.Count, 0), max(m.Size, 0)
			return true, nil
		}
		for _, f := range m.Files {
			if len(listed) < maxHostFiles {
				listed = append(listed, runs.HostFile{Name: f.Name, Bytes: f.Bytes})
			} else {
				extra.Count, extra.Bytes = extra.Count+1, extra.Bytes+max(f.Bytes, 0)
			}
		}
		err := expect(m, protocol.TypeFiles)
		return err != nil, err
	})
	return listed, unnamed, extra, err
}

// fetchFile writes one file of a run to w and returns the checksum of the host. A failure of w leaves parts of the
// answer unread, so the connection is of no use after any error but one the service sent.
func (c *Client) fetchFile(ctx context.Context, id, name string, w io.Writer) (sum string, err error) {
	var n int64
	err = c.exchange(ctx, protocol.Request{Command: protocol.CmdFetch, Run: id, File: name}, func(m protocol.Message) (bool, error) {
		if m.Type == protocol.TypeDone {
			sum = m.Sum
			if m.Size != n {
				return true, errors.New("the host sent less or more of the file than it says")
			}
			return true, nil
		}
		if err := expect(m, protocol.TypeData); err != nil {
			return true, err
		}
		n += int64(len(m.Data))
		_, err := w.Write(m.Data)
		return err != nil, err
	})
	return sum, err
}
