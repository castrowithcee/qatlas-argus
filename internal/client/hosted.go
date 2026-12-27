package client

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/castrowithcee/qatlas-argus/internal/core"
	"github.com/castrowithcee/qatlas-argus/internal/core/results"
	"github.com/castrowithcee/qatlas-argus/internal/core/runs"
	"github.com/castrowithcee/qatlas-argus/internal/protocol"
)

// HostedRun is what RunOnHost brings back.
type HostedRun struct {
	// Raw is the ended run as the service sent it, with the ID and the log path of the host; nil for a failed request.
	Raw json.RawMessage
	// Local is the run in the history of this machine, without an ID where it has none. Where the host works on the data
	// directory of this machine it is the run itself, with an empty Host.
	Local runs.Run
	// HistoryErr is why the run is not, or not completely, in that history. The run on the host is not touched by it.
	HistoryErr error
}

// maxEarlyLog bounds the log kept in memory until the service has told which run it is of.
const maxEarlyLog = 1 << 20

// catchUpGrace is how long the end of a run waits for the results of earlier runs that are being fetched.
const catchUpGrace = time.Second

// RunOnHost runs req on the host and keeps the run in the history of s from the moment it is queued there: its log as
// it comes, its start and its end with the test result. on, when set, gets every message before the end together with
// the run in the history, which is empty before the first message that names the run. Results that are still due from the
// host are fetched beside it.
//
// The request ends early with ctx or with the connection; the run then goes on on the host, its entry is runs.Pending
// and the next CatchUp or Settle completes it.
func RunOnHost(ctx context.Context, s *core.Store, h core.Host, req runs.Request, on func(protocol.Message, runs.Run)) (HostedRun, error) {
	c, err := DialAddress(ctx, h.Address)
	if err != nil {
		return HostedRun{}, err
	}
	defer c.Close()
	return c.follow(ctx, s, h, req, on)
}

// follow is RunOnHost over the connection c to h.
func (c *Client) follow(ctx context.Context, s *core.Store, h core.Host, req runs.Request, on func(protocol.Message, runs.Run)) (HostedRun, error) {
	defer c.catchUpBeside(ctx, s)()
	f := &follower{ctx: context.WithoutCancel(ctx), s: s, req: req, asked: time.Now(),
		target: runs.HostTarget{Name: h.Name, Address: h.Address, Instance: c.instance()}}
	m, err := c.run(ctx, req, func(m protocol.Message) {
		f.take(m)
		if on != nil {
			on(m, f.local())
		}
	})
	if err != nil {
		f.leave()
		return HostedRun{Local: f.local(), HistoryErr: f.err}, err
	}
	f.end(m)
	return HostedRun{Raw: m.Run, Local: f.local(), HistoryErr: f.err}, nil
}

// follower keeps the entry of one run while its messages come. The first failure stays in err and ends the entry.
type follower struct {
	ctx    context.Context
	s      *core.Store
	req    runs.Request
	target runs.HostTarget
	asked  time.Time
	rec    *runs.HostRecord
	err    error
	// early is the log that came before the run had a name, as that of a commit that does not merge does.
	early  strings.Builder
	missed bool
}

func (f *follower) local() runs.Run {
	if f.rec == nil {
		return runs.Run{}
	}
	return f.rec.Run()
}

func (f *follower) take(m protocol.Message) {
	switch {
	case m.Type == protocol.TypeLog && f.rec != nil:
		f.rec.WriteLog(m.Text)
	case m.Type == protocol.TypeLog:
		if f.missed = f.missed || f.early.Len()+len(m.Text) > maxEarlyLog; !f.missed {
			f.early.WriteString(m.Text)
		}
	case len(m.Run) > 0:
		f.record(m.Run)
	}
}

// record creates the entry with the first run of a message, and notes its start with a later one.
func (f *follower) record(raw json.RawMessage) {
	if f.err != nil {
		return
	}
	sent, err := DecodeRun(raw)
	switch {
	case err != nil:
	case f.rec != nil:
		err = f.rec.Update(f.ctx, sent)
	default:
		if f.rec, err = runs.RecordHostRun(f.ctx, f.s, f.target, f.req, sent, f.asked); err == nil {
			f.rec.WriteLog(f.early.String())
			if f.missed {
				f.rec.LogMissed()
			}
		}
	}
	f.err = err
}

func (f *follower) end(m protocol.Message) {
	if f.rec == nil {
		f.record(m.Run)
	}
	if f.rec == nil {
		return
	}
	sent, res, err := decodeEnd(m)
	if err == nil {
		_, err = f.rec.End(f.ctx, sent, res)
	}
	f.err = errors.Join(f.err, err)
	f.leave()
}

func (f *follower) leave() {
	if f.rec != nil {
		_, err := f.rec.Leave(f.ctx)
		f.err = errors.Join(f.err, err)
	}
}

// decodeEnd reads an ended run of a message with its test result, nil for none. The core checks the values.
func decodeEnd(m protocol.Message) (runs.Run, *results.Result, error) {
	r, err := DecodeRun(m.Run)
	if err != nil {
		return r, nil, err
	}
	var j struct {
		Passed   int    `json:"passed"`
		Failed   int    `json:"failed"`
		Skipped  int    `json:"skipped"`
		Format   string `json:"format"`
		Duration int64  `json:"duration_ms"`
	}
	if err := json.Unmarshal(m.Run, &j); err != nil {
		return r, nil, fmt.Errorf("the service sent a result that is not readable: %w", err)
	}
	const maxDuration = 10 * 365 * 24 * time.Hour
	if d := j.Duration; !r.Ended.IsZero() && d >= 0 && d <= maxDuration.Milliseconds() {
		r.Ended = r.Started.Add(time.Duration(d) * time.Millisecond) // the times are sent in whole seconds
	}
	return r, results.Checked(results.Result{Passed: j.Passed, Failed: j.Failed, Skipped: j.Skipped, Format: j.Format,
		Failures: m.Failures}), nil
}
