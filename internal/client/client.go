// Package client speaks the protocol of the qargus service: it connects to the socket of the service, makes the
// handshake and sends the commands. The runs and lists it returns are the JSON the command line prints.
package client

import (
	"bufio"
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"time"

	"github.com/castrowithcee/qatlas-kit/output"

	"github.com/castrowithcee/qatlas-argus/internal/core"
	"github.com/castrowithcee/qatlas-argus/internal/core/runs"
	"github.com/castrowithcee/qatlas-argus/internal/protocol"
)

// Client is one connection to the service. It sends one request at a time and is not safe for concurrent use.
// After a context of a call has ended, the connection is broken; close it.
type Client struct {
	conn net.Conn
	in   *bufio.Reader
	// network and addr are where another connection to the service opens.
	network, addr string
	// version is the protocol version the connection speaks.
	version int
	// Hello is the answer of the service to the handshake: its range of protocol versions and its version.
	Hello protocol.Message
}

// DialTimeout bounds the connection and the handshake of DialAddress.
const DialTimeout = 5 * time.Second

// ErrUnreachable is wrapped by the error of a dial that found no service, or none that answers in time.
var ErrUnreachable = errors.New("the qargus service is not reachable")

// Dial connects to the service of this user and makes the handshake. A service that does not speak the protocol
// of this client returns a *protocol.Error with the code incompatible.
func Dial(ctx context.Context) (*Client, error) {
	path, err := protocol.SocketPath()
	if err != nil {
		return nil, err
	}
	return dial(ctx, "unix", path)
}

// DialAddress connects to the service at a host address (see core.HostNetwork: a Unix socket path or a loopback
// address with a port) and makes the handshake, both within DialTimeout. The version of the service is
// Hello.Version. An error that wraps ErrUnreachable means no service answered; a *protocol.Error with the code
// incompatible means the protocol does not match.
func DialAddress(ctx context.Context, address string) (*Client, error) {
	network, addr, err := core.HostNetwork(address)
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(ctx, DialTimeout)
	defer cancel()
	return dial(ctx, network, addr)
}

// dial opens with the newest version of the protocol. A service that refuses it as newer than its own gets a second
// connection that speaks the newest one it knows.
func dial(ctx context.Context, network, addr string) (*Client, error) {
	c, err := open(ctx, network, addr, protocol.MaxVersion)
	if err != nil && c != nil && c.Hello.Max >= protocol.MinVersion && c.Hello.Max < protocol.MaxVersion {
		c, err = open(ctx, network, addr, c.Hello.Max)
	}
	if err != nil {
		return nil, err
	}
	return c, nil
}

// open connects and makes the handshake with the version. If only the handshake fails, it also returns the client,
// closed, for the answer of the service.
func open(ctx context.Context, network, addr string, version int) (*Client, error) {
	var d net.Dialer
	conn, err := d.DialContext(ctx, network, addr)
	if err != nil {
		return nil, fmt.Errorf("%w at %s: %w", ErrUnreachable, addr, err)
	}
	c := &Client{network: network, addr: addr, conn: conn, in: bufio.NewReaderSize(conn, protocol.MaxMessage), version: version}
	err = c.exchange(ctx, protocol.Request{Command: protocol.CmdHello, Protocol: version}, func(m protocol.Message) (bool, error) {
		return true, expect(m, protocol.TypeHello)
	})
	if err != nil {
		_ = conn.Close()
		var perr *protocol.Error
		if !errors.As(err, &perr) {
			// No answer to the handshake: something listens there that is not a qargus service, or it hangs.
			err = fmt.Errorf("%w at %s: %w", ErrUnreachable, addr, err)
		}
		return c, err
	}
	return c, nil
}

// Close ends the connection. A run the client started goes on.
func (c *Client) Close() error { return c.conn.Close() }

// needs refuses what the service cannot do yet, as the connection speaks an earlier version of the protocol.
func (c *Client) needs(version int, what string) error {
	if c.version >= version {
		return nil
	}
	return &protocol.Error{Code: string(output.CodeInvalidRequest),
		Message:  fmt.Sprintf("the qargus service speaks protocol %d, but %s needs protocol %d", c.version, what, version),
		NextStep: "Update qargus on the host of the service with `qargus update` and restart the service, or leave the option out."}
}

// Run starts what req asks for, of which the protocol carries the project, the recipe, the arguments, the commit, the
// target branch and the repeat, and returns the run as it ended; for a failed run that is repeated this comes after
// the repeat. on, when set, gets the messages before the end: queued with the position, started, and log with each
// line. A service too old for a part of req gets no request; the error is a *protocol.Error.
func (c *Client) Run(ctx context.Context, req runs.Request, on func(protocol.Message)) (json.RawMessage, error) {
	m, err := c.run(ctx, req, on)
	return m.Run, err
}

// run is Run with the whole message of the end.
func (c *Client) run(ctx context.Context, req runs.Request, on func(protocol.Message)) (protocol.Message, error) {
	var ended protocol.Message
	if err := c.carries(req); err != nil {
		return ended, err
	}
	err := c.exchange(ctx, protocol.Request{Command: protocol.CmdRun, Project: req.Project, Recipe: req.Recipe, Args: req.Args,
		Commit: req.Commit, TargetBranch: req.TargetBranch, Repeat: req.Repeat},
		func(m protocol.Message) (bool, error) {
			if m.Type == protocol.TypeEnded {
				ended = m
				return true, nil
			}
			if on != nil {
				on(m)
			}
			return false, nil
		})
	return ended, err
}

// carries refuses a request with a part the protocol of the connection does not know.
func (c *Client) carries(req runs.Request) error {
	var errs []error
	if req.Commit != "" {
		errs = append(errs, c.needs(2, "a test of a commit"))
	}
	if req.TargetBranch != "" {
		errs = append(errs, c.needs(3, "merging a commit with a target branch"))
	}
	if req.Repeat != nil {
		errs = append(errs, c.needs(4, "the choice to repeat a failed run"))
	}
	return cmp.Or(errs...)
}

// Cancel cancels the run, waits until it has ended and returns it.
func (c *Client) Cancel(ctx context.Context, id string) (json.RawMessage, error) {
	m, err := c.one(ctx, protocol.Request{Command: protocol.CmdCancel, Run: id}, protocol.TypeRun)
	return m.Run, err
}

// find fails where the service has no project of the name; it needs protocol 6.
func (c *Client) find(ctx context.Context, project string) error {
	_, err := c.one(ctx, protocol.Request{Command: protocol.CmdFind, Project: project}, protocol.TypeDone)
	return err
}

// show returns the message with a run of the service, also one that has ended.
func (c *Client) show(ctx context.Context, id string) (protocol.Message, error) {
	if err := c.needs(5, "the result of an earlier run"); err != nil {
		return protocol.Message{}, err
	}
	return c.one(ctx, protocol.Request{Command: protocol.CmdShow, Run: id}, protocol.TypeRun)
}

// Status returns the running runs, as the command line lists them.
func (c *Client) Status(ctx context.Context) (json.RawMessage, error) {
	m, err := c.one(ctx, protocol.Request{Command: protocol.CmdStatus}, protocol.TypeRuns)
	return m.Runs, err
}

// Queue returns the running and the waiting runs, as the command line lists them.
func (c *Client) Queue(ctx context.Context) (json.RawMessage, error) {
	m, err := c.one(ctx, protocol.Request{Command: protocol.CmdQueue}, protocol.TypeRuns)
	return m.Runs, err
}

// Log writes the log of the run to w, only its last tail lines with tail > 0, and with follow what the run adds
// until it has ended.
func (c *Client) Log(ctx context.Context, id string, tail int, follow bool, w io.Writer) error {
	return c.exchange(ctx, protocol.Request{Command: protocol.CmdLog, Run: id, Tail: tail, Follow: follow},
		func(m protocol.Message) (bool, error) {
			if m.Type == protocol.TypeDone {
				return true, nil
			}
			if err := expect(m, protocol.TypeLog); err != nil {
				return true, err
			}
			_, err := io.WriteString(w, m.Text)
			return err != nil, err
		})
}

func (c *Client) one(ctx context.Context, req protocol.Request, want string) (protocol.Message, error) {
	var got protocol.Message
	err := c.exchange(ctx, req, func(m protocol.Message) (bool, error) {
		got = m
		return true, expect(m, want)
	})
	return got, err
}

func expect(m protocol.Message, want string) error {
	if m.Type != want {
		return fmt.Errorf("the service sent %q where %q was due", m.Type, want)
	}
	return nil
}

// exchange sends req and hands each message to each until it reports the end of the answer. An error message
// ends the answer as a *protocol.Error.
func (c *Client) exchange(ctx context.Context, req protocol.Request, each func(protocol.Message) (bool, error)) error {
	stop := context.AfterFunc(ctx, func() { _ = c.conn.SetDeadline(time.Now()) })
	defer stop()
	b, err := json.Marshal(req)
	if err != nil {
		return err
	}
	if _, err := c.conn.Write(append(b, '\n')); err != nil {
		return errors.Join(ctx.Err(), err)
	}
	for {
		line, err := c.in.ReadSlice('\n')
		if errors.Is(err, bufio.ErrBufferFull) {
			return fmt.Errorf("a message of the service is longer than %d bytes", protocol.MaxMessage)
		}
		if err != nil {
			return errors.Join(ctx.Err(), err)
		}
		var m protocol.Message
		if err := json.Unmarshal(line, &m); err != nil {
			return fmt.Errorf("the service sent a message that is not JSON: %w", err)
		}
		if req.Command == protocol.CmdHello {
			c.Hello = m
		}
		if m.Type == protocol.TypeError {
			if m.Error == nil {
				return errors.New("the service sent an error without its text")
			}
			return m.Error
		}
		if done, err := each(m); done || err != nil {
			return err
		}
	}
}
