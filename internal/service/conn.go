package service

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"slices"
	"unicode/utf8"

	"github.com/castrowithcee/qatlas-kit/output"

	"github.com/castrowithcee/qatlas-argus/internal/protocol"
)

// fields are the fields each command takes besides "command"; any other field is refused.
var fields = map[string][]string{
	protocol.CmdHello:  {"protocol"},
	protocol.CmdRun:    {"project", "recipe", "args", "commit", "target_branch", "repeat"},
	protocol.CmdCancel: {"run"},
	protocol.CmdStatus: nil,
	protocol.CmdQueue:  nil,
	protocol.CmdLog:    {"run", "tail", "follow"},
	protocol.CmdShow:   {"run"},
	protocol.CmdFind:   {"project"},
	protocol.CmdFiles:  {"run"},
	protocol.CmdFetch:  {"run", "file"},
}

// handle speaks the protocol on one connection: the handshake first, then one request after the other. A
// request it refuses gets an error and the connection goes on, except before the handshake and for a line
// that is too long.
func (sv *server) handle(ctx context.Context, c net.Conn) {
	defer sv.untrack(c)
	in := bufio.NewReaderSize(c, protocol.MaxRequest)
	out := sender{c}
	version, ok := sv.handshake(ctx, in, out)
	if !ok {
		return
	}
	for {
		req, err := next(in, out)
		if err != nil {
			return
		}
		if req == nil {
			continue
		}
		if err := sv.do(ctx, *req, version, out); err != nil {
			return
		}
	}
}

// handshake returns the protocol version the client opened with, which the connection speaks.
func (sv *server) handshake(ctx context.Context, in *bufio.Reader, out sender) (int, bool) {
	req, err := next(in, out)
	if err != nil || req == nil {
		return 0, false
	}
	if req.Command != protocol.CmdHello {
		_ = out.fail(invalid("the first request must be %s with the protocol version of the client", protocol.CmdHello))
		return 0, false
	}
	hello := protocol.Message{Type: protocol.TypeHello, Min: protocol.MinVersion, Max: protocol.MaxVersion, Version: sv.version,
		Restarting: sv.isDraining()}
	if req.Protocol < protocol.MinVersion || req.Protocol > protocol.MaxVersion {
		hello.Type, hello.Error = protocol.TypeError, incompatible(req.Protocol)
		_ = out.send(hello)
		return 0, false
	}
	if req.Protocol >= 5 {
		// Without it a client only cannot fetch results later.
		hello.Instance, _ = sv.store.Instance(ctx)
	}
	return req.Protocol, out.send(hello) == nil
}

func incompatible(version int) *protocol.Error {
	e := &protocol.Error{Code: protocol.CodeIncompatible,
		Message: fmt.Sprintf("the service speaks protocol %d to %d, not %d", protocol.MinVersion, protocol.MaxVersion, version),
		NextStep: "Update qargus on the host of the service with `qargus update` and restart the service, " +
			"then connect again."}
	if version > 0 && version < protocol.MinVersion {
		e.NextStep = "Update the qargus you connect with, with `qargus update`, then connect again."
	}
	return e
}

// next reads the next request. A request it refuses it answers with an error and returns nil; an error ends
// the connection.
func next(in *bufio.Reader, out sender) (*protocol.Request, error) {
	line, err := in.ReadSlice('\n')
	if errors.Is(err, bufio.ErrBufferFull) {
		_ = out.fail(invalid("a request is longer than %d bytes", protocol.MaxRequest))
		return nil, err
	}
	if err != nil {
		return nil, err
	}
	req, perr := parse(line)
	if perr != nil {
		return nil, out.fail(perr)
	}
	return &req, nil
}

func parse(line []byte) (protocol.Request, *protocol.Error) {
	var req protocol.Request
	var raw map[string]json.RawMessage
	if err := json.Unmarshal(line, &raw); err != nil {
		return req, invalid("a request must be one JSON object on one line: %v", err)
	}
	if err := json.Unmarshal(line, &req); err != nil {
		return req, invalid("%v", err)
	}
	allowed, ok := fields[req.Command]
	if !ok {
		return req, invalid("unknown command %q", req.Command)
	}
	for k := range raw {
		if k != "command" && !slices.Contains(allowed, k) {
			return req, invalid("unknown field %q for %s", k, req.Command)
		}
	}
	return req, nil
}

func invalid(format string, args ...any) *protocol.Error {
	return &protocol.Error{Code: string(output.CodeInvalidRequest), Message: fmt.Sprintf(format, args...),
		NextStep: "Correct the request and repeat it."}
}

type sender struct{ w io.Writer }

func (s sender) send(m protocol.Message) error {
	b, err := json.Marshal(m)
	if err != nil {
		return err
	}
	_, err = s.w.Write(append(b, '\n'))
	return err
}

func (s sender) fail(e *protocol.Error) error {
	return s.send(protocol.Message{Type: protocol.TypeError, Error: e})
}

// logChunk bounds the text of one log message; a longer line goes out in parts.
const logChunk = 16 << 10

// logWriter sends what is written to it as log messages, a line each. It keeps a line without its newline
// until the newline comes or flush.
type logWriter struct {
	out sender
	buf []byte
	err error
}

func (w *logWriter) Write(p []byte) (int, error) {
	if w.err != nil {
		return 0, w.err
	}
	w.buf = append(w.buf, p...)
	for {
		n := bytes.IndexByte(w.buf, '\n') + 1
		if n == 0 || n > logChunk {
			if len(w.buf) <= logChunk {
				return len(p), nil
			}
			n = logChunk
			for n > logChunk-utf8.UTFMax && !utf8.RuneStart(w.buf[n]) {
				n--
			}
		}
		if err := w.emit(w.buf[:n]); err != nil {
			return 0, err
		}
		w.buf = w.buf[n:]
	}
}

func (w *logWriter) emit(b []byte) error {
	if w.err == nil {
		w.err = w.out.send(protocol.Message{Type: protocol.TypeLog, Text: string(b)})
	}
	return w.err
}

func (w *logWriter) flush() error {
	if len(w.buf) == 0 {
		return w.err
	}
	err := w.emit(w.buf)
	w.buf = nil
	return err
}
