package client

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"net"
	"strings"
	"testing"

	"github.com/castrowithcee/qatlas-argus/internal/core/runs"
	"github.com/castrowithcee/qatlas-argus/internal/protocol"
)

// olderService speaks the protocol up to max as a former release does: it refuses a newer client and closes, else
// it answers a run with its end. It returns its address and the requests after a handshake.
func olderService(t *testing.T, max int) (string, <-chan string) {
	t.Helper()
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = l.Close() })
	requests := make(chan string, 10)
	go func() {
		for {
			c, err := l.Accept()
			if err != nil {
				return
			}
			go answerAsOlder(c, max, requests)
		}
	}()
	return l.Addr().String(), requests
}

func answerAsOlder(c net.Conn, max int, requests chan<- string) {
	defer c.Close()
	in, out := bufio.NewScanner(c), json.NewEncoder(c)
	for in.Scan() {
		var req protocol.Request
		_ = json.Unmarshal(in.Bytes(), &req)
		hello := protocol.Message{Type: protocol.TypeHello, Min: 1, Max: max, Version: "0.0.1"}
		switch {
		case req.Command == protocol.CmdHello && req.Protocol > max:
			hello.Type, hello.Error = protocol.TypeError, &protocol.Error{Code: protocol.CodeIncompatible, Message: "too new"}
			_ = out.Encode(hello)
			return
		case req.Command == protocol.CmdHello:
			_ = out.Encode(hello)
		default:
			requests <- in.Text()
			_ = out.Encode(protocol.Message{Type: protocol.TypeEnded, Run: json.RawMessage(`{"id":"a1"}`)})
		}
	}
}

func TestOlderServiceStaysUsableAndRefusesTheTarget(t *testing.T) {
	address, requests := olderService(t, 2)
	ctx := context.Background()
	c, err := DialAddress(ctx, address)
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	if c.Hello.Version != "0.0.1" || c.Hello.Max != 2 {
		t.Fatalf("hello %+v", c.Hello)
	}
	id := strings.Repeat("a", 40)
	var perr *protocol.Error
	if _, err := c.Run(ctx, runs.Request{Project: "shop", Recipe: "check", Commit: id, TargetBranch: "main"}, nil); !errors.As(err, &perr) || perr.Code != "invalid-request" ||
		!strings.Contains(perr.Message, "protocol 2") || !strings.Contains(perr.Message, "target branch needs protocol 3") || !strings.Contains(perr.NextStep, "qargus update") {
		t.Fatalf("a target on an older service: %v", err)
	}
	if raw, err := c.Run(ctx, runs.Request{Project: "shop", Recipe: "check", Commit: id}, nil); err != nil || string(raw) != `{"id":"a1"}` {
		t.Fatalf("a run without the option: %s, %v", raw, err)
	}
	if got := <-requests; !strings.Contains(got, id) || strings.Contains(got, "target_branch") {
		t.Fatalf("the service got %s first", got)
	}
}

func TestOldestServiceRefusesACommit(t *testing.T) {
	address, _ := olderService(t, 1)
	c, err := DialAddress(context.Background(), address)
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	if _, err := c.Run(context.Background(), runs.Request{Project: "shop", Recipe: "check", Commit: strings.Repeat("a", 40)}, nil); err == nil || !strings.Contains(err.Error(), "needs protocol 2") {
		t.Fatalf("a commit on protocol 1: %v", err)
	}
}

func TestServiceWithoutACommonProtocolStaysIncompatible(t *testing.T) {
	address, _ := olderService(t, 0)
	var perr *protocol.Error
	if _, err := DialAddress(context.Background(), address); !errors.As(err, &perr) || perr.Code != protocol.CodeIncompatible {
		t.Fatalf("err %v", err)
	}
}

func TestOlderServiceRefusesOnlyTheRepeat(t *testing.T) {
	address, requests := olderService(t, 3)
	ctx := context.Background()
	c, err := DialAddress(ctx, address)
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	req := runs.Request{Project: "shop", Recipe: "check", Commit: strings.Repeat("a", 40), TargetBranch: "main"}
	for _, on := range []bool{true, false} {
		req.Repeat = &on
		var perr *protocol.Error
		if _, err := c.Run(ctx, req, nil); !errors.As(err, &perr) || perr.Code != "invalid-request" ||
			!strings.Contains(perr.Message, "repeat a failed run needs protocol 4") || !strings.Contains(perr.NextStep, "qargus update") {
			t.Fatalf("repeat %v on an older service: %v", on, err)
		}
	}
	req.Repeat = nil
	if _, err := c.Run(ctx, req, nil); err != nil {
		t.Fatal(err)
	}
	if got := <-requests; strings.Contains(got, "repeat") {
		t.Fatalf("the service got %s first", got)
	}
}
