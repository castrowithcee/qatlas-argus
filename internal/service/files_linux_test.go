package service_test

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"

	"github.com/castrowithcee/qatlas-argus/internal/client"
	"github.com/castrowithcee/qatlas-argus/internal/core"
	"github.com/castrowithcee/qatlas-argus/internal/core/runs"
	"github.com/castrowithcee/qatlas-argus/internal/protocol"
)

// raw is a connection that speaks the protocol by hand.
type raw struct {
	t  *testing.T
	c  net.Conn
	in *bufio.Reader
}

func rawDial(t *testing.T, version int) *raw {
	t.Helper()
	path, err := protocol.SocketPath()
	if err != nil {
		t.Fatal(err)
	}
	c, err := net.Dial("unix", path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = c.Close() })
	r := &raw{t: t, c: c, in: bufio.NewReaderSize(c, protocol.MaxMessage)}
	r.send(protocol.Request{Command: protocol.CmdHello, Protocol: version})
	r.read()
	return r
}

func (r *raw) send(req protocol.Request) {
	r.t.Helper()
	b, _ := json.Marshal(req)
	if _, err := r.c.Write(append(b, '\n')); err != nil {
		r.t.Fatal(err)
	}
}

func (r *raw) read() protocol.Message {
	r.t.Helper()
	line, err := r.in.ReadSlice('\n')
	if err != nil {
		r.t.Fatal(err)
	}
	var m protocol.Message
	if err := json.Unmarshal(line, &m); err != nil {
		r.t.Fatal(err)
	}
	return m
}

// last reads up to the message that ends an answer.
func (r *raw) last() (protocol.Message, []protocol.File, []byte) {
	var files []protocol.File
	var data []byte
	for {
		m := r.read()
		files, data = append(files, m.Files...), append(data, m.Data...)
		if m.Type == protocol.TypeDone || m.Type == protocol.TypeError {
			return m, files, data
		}
	}
}

func ranWithFiles(t *testing.T) (*core.Store, string) {
	t.Helper()
	s := setup(t)
	serve(t)
	out, err := dial(t).Run(context.Background(), runs.Request{Project: "shop", Recipe: "green"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	id := field(out, "id")
	if err := os.MkdirAll(filepath.Join(s.RunFilesDir(id), "sub"), 0o700); err != nil {
		t.Fatal(err)
	}
	return s, id
}

func put(t *testing.T, s *core.Store, id, name string, data []byte) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(s.RunFilesDir(id), name), data, 0o600); err != nil {
		t.Fatal(err)
	}
}

func TestServiceSendsTheFilesOfARunAndNothingElse(t *testing.T) {
	s, id := ranWithFiles(t)
	big := bytes.Repeat([]byte{0, 1, 2, 0xff}, 1<<20)
	put(t, s, id, "sub/big", big)
	dir := s.RunFilesDir(id)
	secret := filepath.Join(t.TempDir(), "secret")
	if err := os.WriteFile(secret, []byte("s"), 0o600); err != nil {
		t.Fatal(err)
	}
	for _, err := range []error{os.Symlink(secret, filepath.Join(dir, "link")), os.Symlink(filepath.Dir(secret), filepath.Join(dir, "away")),
		os.Symlink("sub", filepath.Join(dir, "inner")), syscall.Mkfifo(filepath.Join(dir, "fifo"), 0o600)} {
		if err != nil {
			t.Fatal(err)
		}
	}
	// Names that are long and need escaping make a list of more than one message.
	long := strings.Repeat("\x01", 250)
	for i := range 800 {
		put(t, s, id, long+string(rune('a'+i%26))+string(rune('a'+i/26)), nil)
	}
	r := rawDial(t, 7)
	r.send(protocol.Request{Command: protocol.CmdFiles, Run: id})
	if m, files, _ := r.last(); m.Type != protocol.TypeDone || len(files) != 801 {
		t.Fatalf("%+v, %d files", m, len(files))
	}
	r.send(protocol.Request{Command: protocol.CmdFetch, Run: id, File: "sub/big"})
	if m, _, data := r.last(); m.Type != protocol.TypeDone || !bytes.Equal(data, big) || m.Size != int64(len(big)) {
		t.Fatalf("%+v, %d bytes", m, len(data))
	}
	refusesNames(t, r, id, secret)
	old := rawDial(t, 6)
	old.send(protocol.Request{Command: protocol.CmdFiles, Run: id})
	if m, _, _ := old.last(); m.Type != protocol.TypeError || !strings.Contains(m.Error.Message, "protocol 7") {
		t.Fatalf("%+v", m)
	}
}

// refusesNames asks for what is no file of the folder of the run with the id.
func refusesNames(t *testing.T, r *raw, id, secret string) {
	t.Helper()
	for _, name := range []string{"", "link", "away/secret", "inner/big", "fifo", "sub", ".", "..", "../x", "sub/../sub/big", secret, "gone"} {
		r.send(protocol.Request{Command: protocol.CmdFetch, Run: id, File: name})
		if m, _, data := r.last(); m.Type != protocol.TypeError || len(data) != 0 {
			t.Fatalf("%q: %+v", name, m)
		}
	}
	for _, run := range []string{"000000000000", "..", ""} {
		r.send(protocol.Request{Command: protocol.CmdFetch, Run: run, File: "sub/big"})
		if m, _, _ := r.last(); m.Type != protocol.TypeError {
			t.Fatalf("run %q: %+v", run, m)
		}
	}
}

func TestTransferBlocksNothingAndNoticesAChange(t *testing.T) {
	s, id := ranWithFiles(t)
	for _, change := range []func(path string) error{
		func(p string) error { return os.Truncate(p, 100) },
		os.Remove,
		func(p string) error { return os.WriteFile(p, bytes.Repeat([]byte("y"), 9<<20), 0o600) },
	} {
		put(t, s, id, "big", bytes.Repeat([]byte("x"), 8<<20))
		r := rawDial(t, 7)
		r.send(protocol.Request{Command: protocol.CmdFetch, Run: id, File: "big"})
		if m := r.read(); m.Type != protocol.TypeData {
			t.Fatalf("%+v", m)
		}
		// The rest waits in the service, as nobody reads it; other requests and runs go on.
		c := dial(t)
		if _, err := c.Run(context.Background(), runs.Request{Project: "shop", Recipe: "green"}, nil); err != nil {
			t.Fatal(err)
		}
		if err := change(filepath.Join(s.RunFilesDir(id), "big")); err != nil {
			t.Fatal(err)
		}
		if m, _, _ := r.last(); m.Type != protocol.TypeError {
			t.Fatalf("a changed file passed: %+v", m)
		}
	}
}

// The service here works on the data directory of the client, so there is nothing to fetch.
func TestOwnDataDirectoryHasNothingToFetch(t *testing.T) {
	s, id := ranWithFiles(t)
	r, err := runs.Get(context.Background(), s, id)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := client.FetchFiles(context.Background(), s, r); !errors.Is(err, core.ErrInvalid) {
		t.Fatalf("%v", err)
	}
}
