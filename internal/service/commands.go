package service

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/castrowithcee/qatlas-kit/output"

	"github.com/castrowithcee/qatlas-argus/internal/core"
	"github.com/castrowithcee/qatlas-argus/internal/core/results"
	"github.com/castrowithcee/qatlas-argus/internal/core/runs"
	"github.com/castrowithcee/qatlas-argus/internal/core/vault"
	"github.com/castrowithcee/qatlas-argus/internal/protocol"
)

// do answers a request; an error ends the connection.
func (sv *server) do(ctx context.Context, req protocol.Request, version int, out sender) error {
	switch req.Command {
	case protocol.CmdRun:
		return sv.testRun(ctx, req, version, out)
	case protocol.CmdCancel:
		if req.Run == "" {
			return out.fail(invalid("%s needs the run", req.Command))
		}
		// The cancel of the last run may end a service that waits for a restart; the client still gets its answer.
		ctx := context.WithoutCancel(ctx)
		r, err := runs.Cancel(ctx, sv.store, req.Run)
		if err != nil {
			return out.fail(failure(err))
		}
		return sv.sendEnded(ctx, out, protocol.TypeRun, r, version)
	case protocol.CmdFind:
		return sv.projectFind(ctx, req, version, out)
	case protocol.CmdShow:
		return sv.testShow(ctx, req, version, out)
	case protocol.CmdFiles:
		return sv.testFiles(ctx, req, version, out)
	case protocol.CmdFetch:
		return sv.testFetch(ctx, req, version, out)
	case protocol.CmdStatus:
		list, err := runs.Active(ctx, sv.store)
		return sendList(out, runs.List(list, time.Now(), false), err)
	case protocol.CmdQueue:
		list, err := runs.Queue(ctx, sv.store)
		return sendList(out, runs.QueueList(list, false), err)
	case protocol.CmdLog:
		return sv.testLog(ctx, req, out)
	}
	return out.fail(invalid("the handshake is done"))
}

// checkRun refuses a test.run without what it needs or with a field the protocol version of the client lacks.
func checkRun(req protocol.Request, version int) *protocol.Error {
	switch {
	case req.Project == "" || req.Recipe == "":
		return invalid("%s needs the project and the recipe", req.Command)
	case req.Commit != "" && version < 2:
		return invalid("unknown field %q for %s in protocol %d; a commit needs protocol 2", "commit", req.Command, version)
	case req.TargetBranch != "" && version < 3:
		return invalid("unknown field %q for %s in protocol %d; a target branch needs protocol 3", "target_branch", req.Command, version)
	case req.Repeat != nil && version < 4:
		return invalid("unknown field %q for %s in protocol %d; a repeat needs protocol 4", "repeat", req.Command, version)
	}
	return nil
}

// testRun starts the run and sends its place in the queue, its start, its log and its end, for a failed run that is
// repeated after the repeat. A client that goes away ends only the sending; the run goes on.
func (sv *server) testRun(ctx context.Context, req protocol.Request, version int, out sender) error {
	if err := checkRun(req, version); err != nil {
		return out.fail(err)
	}
	h, err := sv.start(ctx, runs.Request{Project: req.Project, Recipe: req.Recipe, Args: req.Args, Commit: req.Commit,
		TargetBranch: req.TargetBranch, Repeat: req.Repeat})
	if err != nil {
		return out.fail(failure(err))
	}
	if r := h.Run(); r.State == runs.Queued {
		if err := sendRun(out, protocol.TypeQueued, r); err != nil {
			return err
		}
		select {
		case <-h.Begun():
		case <-h.Done():
		}
	}
	select {
	case <-h.Begun():
		if err := sendRun(out, protocol.TypeStarted, h.Run()); err != nil {
			return err
		}
	default:
	}
	lw := &logWriter{out: out}
	if err := h.Follow(lw); err != nil {
		return err
	}
	if err := lw.flush(); err != nil {
		return err
	}
	r, err := h.Wait()
	if err != nil {
		return out.fail(failure(err))
	}
	// The end is sent also while the service stops, which ends ctx.
	return sv.sendEnded(context.WithoutCancel(ctx), out, protocol.TypeEnded, r, version)
}

// projectFind tells whether this machine has the project, and nothing else about it.
func (sv *server) projectFind(ctx context.Context, req protocol.Request, version int, out sender) error {
	if version < 6 {
		return out.fail(invalid("unknown command %q in protocol %d; it needs protocol 6", req.Command, version))
	}
	if req.Project == "" {
		return out.fail(invalid("%s needs the project", req.Command))
	}
	if _, err := sv.store.FindProject(ctx, req.Project); err != nil {
		return out.fail(failure(err))
	}
	return out.send(protocol.Message{Type: protocol.TypeDone})
}

// testShow sends a run of this machine in whatever state, also one that ended long ago.
func (sv *server) testShow(ctx context.Context, req protocol.Request, version int, out sender) error {
	if version < 5 {
		return out.fail(invalid("unknown command %q in protocol %d; it needs protocol 5", req.Command, version))
	}
	r, err := runs.GetOwn(ctx, sv.store, req.Run)
	if err != nil {
		return out.fail(failure(err))
	}
	if !runs.Settled(sv.store, r) {
		m, err := runMessage(protocol.TypeRun, r, nil, runs.FileList{})
		if err != nil {
			return out.fail(failure(err))
		}
		m.Open = true
		return out.send(m)
	}
	return sv.sendEnded(ctx, out, protocol.TypeRun, r, version)
}

func (sv *server) testLog(ctx context.Context, req protocol.Request, out sender) error {
	if req.Run == "" || req.Tail < 0 {
		return out.fail(invalid("%s needs the run and a tail that is not negative", req.Command))
	}
	// A run this machine started on a host is none of its own.
	if _, err := runs.GetOwn(ctx, sv.store, req.Run); err != nil {
		return out.fail(failure(err))
	}
	lw := &logWriter{out: out}
	err := runs.WriteLog(ctx, sv.store, req.Run, req.Tail, req.Follow, lw)
	if ferr := lw.flush(); ferr != nil {
		return ferr
	}
	switch {
	case errors.Is(err, context.Canceled):
		return out.fail(failure(errStopping))
	case err != nil:
		return out.fail(failure(err))
	}
	return out.send(protocol.Message{Type: protocol.TypeDone})
}

// sendEnded sends a run with its result, for a client of the protocol version.
func (sv *server) sendEnded(ctx context.Context, out sender, typ string, r runs.Run, version int) error {
	res, err := runs.Result(ctx, sv.store, r.ID)
	if err != nil {
		return out.fail(failure(err))
	}
	files, _ := runs.Files(ctx, sv.store, r.ID)
	m, err := runMessage(typ, r, res, files)
	if err != nil {
		return out.fail(failure(err))
	}
	if version >= 5 && res != nil {
		m.Failures = res.Failures
	}
	return out.send(m)
}

func runMessage(typ string, r runs.Run, res *results.Result, files runs.FileList) (protocol.Message, error) {
	b, err := encode(runs.Summary(r, res, files, time.Now(), false))
	return protocol.Message{Type: typ, Run: b}, err
}

func sendRun(out sender, typ string, r runs.Run) error {
	m, err := runMessage(typ, r, nil, runs.FileList{})
	if err != nil {
		return out.fail(failure(err))
	}
	return out.send(m)
}

func sendList(out sender, list output.Collection, err error) error {
	var b json.RawMessage
	if err == nil {
		b, err = encode(list)
	}
	if err != nil {
		return out.fail(failure(err))
	}
	return out.send(protocol.Message{Type: protocol.TypeRuns, Runs: b})
}

// encode gives a result the JSON of the command line.
func encode(r output.Result) (json.RawMessage, error) {
	var b bytes.Buffer
	if err := output.Encode(&b, output.FormatJSON, r); err != nil {
		return nil, err
	}
	return bytes.TrimSuffix(b.Bytes(), []byte("\n")), nil
}

// failure gives an error of the core its code and next step, as the command line does.
func failure(err error) *protocol.Error {
	e := &protocol.Error{Code: string(output.CodeRuntime), Message: err.Error()}
	switch {
	case errors.Is(err, vault.ErrLocked):
		e.Code, e.NextStep = string(output.CodeVaultLocked), "Run `qargus vault unlock` on the machine of the service, then repeat the request."
	case errors.Is(err, runs.ErrNoRecipe):
		e.Code, e.NextStep = string(output.CodeNotFound), "List the recipes of the project and repeat the request with one of them."
	case errors.Is(err, runs.ErrNotRunning):
		e.Code, e.NextStep = string(output.CodeInvalidRequest), "Nothing to cancel: the run has ended."
	case errors.Is(err, runs.ErrNoRun):
		e.Code, e.NextStep = string(output.CodeNotFound), "Use the id of a run as test.run, test.status or test.queue send it."
	case errors.Is(err, core.ErrNotFound):
		e.Code, e.NextStep = string(output.CodeNotFound), "List the projects and repeat the request with one of them."
	case errors.Is(err, core.ErrInvalid):
		e.Code, e.NextStep = string(output.CodeInvalidRequest), "Correct the request and repeat it."
	case errors.Is(err, errRestarting):
		e.NextStep = "Repeat the request after the restart; `qargus service status` on the machine of the service shows when it is done."
	case errors.Is(err, errStopping):
		e.NextStep = "Start the service again and repeat the request."
	}
	return e
}
