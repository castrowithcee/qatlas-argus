package core

import (
	"bufio"
	"context"
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/castrowithcee/qatlas-kit/localipc"
)

// GitCredentialCommand is the hidden command Git starts as the credential helper of an access whose token is in the
// vault. It calls AnswerGitCredential.
const GitCredentialCommand = "git-credential"

// handoverEnv tells the hidden command which fetch started it. It never holds a token.
const handoverEnv = "QARGUS_GIT_HANDOVER"

const (
	// handoverWait bounds one question of the hidden command, in both processes.
	handoverWait = 10 * time.Second
	// maxHandovers is how many channels of this user may be open at once.
	maxHandovers = 200
	// maxCredentialText bounds what either side reads.
	maxCredentialText = 64 << 10
)

// handoverAddress is the value of handoverEnv.
type handoverAddress struct {
	Channel string `json:"channel"`
	Dir     string `json:"dir"`
	// Proof is random for each fetch, so a command that was started for another one gets nothing.
	Proof string `json:"proof"`
}

// encode avoids every character that the shell of Git for Windows takes for a part of a path and rewrites.
func (h handoverAddress) encode() string {
	data, _ := json.Marshal(h) // strings only, so it never fails
	return base64.RawURLEncoding.EncodeToString(data)
}

func (h handoverAddress) endpoint() localipc.Endpoint {
	return localipc.Endpoint{RuntimeDirName: "qatlas-argus", SocketBase: h.Channel, FallbackDir: h.Dir, FallbackDirName: "run",
		RuntimeAccess: localipc.RuntimeReadable, PipePrefix: "qatlas-argus-", ErrorName: "the channel for a Git token"}
}

// tokenHandover gives the token of one access to the credential helper of one Git command, over a channel that only
// this user and this program reach. It answers once, and only for the server of the access.
type tokenHandover struct {
	address    handoverAddress
	listener   net.Listener
	ctx        context.Context
	cancel     context.CancelFunc
	host, user string
	token      []byte
	done       chan struct{}
	refused    error // why a peer was refused; read it after close
}

// offerToken opens the handover of the token for the access. The caller closes it once Git has ended.
func (s *Store) offerToken(ctx context.Context, a GitAccess) (*tokenHandover, error) {
	token, err := s.token(ctx, a)
	if err != nil {
		return nil, err
	}
	h := &tokenHandover{address: handoverAddress{Dir: s.dir, Proof: rand.Text()}, host: strings.TrimPrefix(a.Origin(), "https://"),
		user: a.User, token: token, done: make(chan struct{})}
	// The names are used again, so what a crash left behind does not pile up.
	for i := range maxHandovers {
		h.address.Channel = "git-" + strconv.Itoa(i)
		if h.listener, err = h.address.endpoint().Listen(); !errors.Is(err, localipc.ErrRunning) {
			break
		}
	}
	if err != nil {
		clear(token)
		return nil, fmt.Errorf("its token cannot be handed to Git: %w", err)
	}
	h.ctx, h.cancel = context.WithCancel(ctx)
	go h.serve()
	return h, nil
}

func (h *tokenHandover) close() {
	h.cancel()
	_ = h.listener.Close()
	<-h.done
	clear(h.token)
}

func (h *tokenHandover) serve() {
	defer close(h.done)
	for {
		conn, err := h.listener.Accept()
		var peer *localipc.PeerError
		if errors.As(err, &peer) {
			h.refused = peer
			continue
		}
		if err != nil {
			return
		}
		h.answer(conn)
	}
}

// answer sends the token if the question comes from the running fetch, is for the server of the access and is the
// first one; otherwise it sends nothing.
func (h *tokenHandover) answer(conn net.Conn) {
	defer conn.Close()
	defer context.AfterFunc(h.ctx, func() { _ = conn.Close() })()
	_ = conn.SetDeadline(time.Now().Add(handoverWait))
	asked := readCredential(conn)
	if len(h.token) == 0 || subtle.ConstantTimeCompare([]byte(asked["proof"]), []byte(h.address.Proof)) != 1 ||
		asked["protocol"] != "https" || asked["host"] != h.host || asked["username"] != h.user {
		return
	}
	reply := []byte("username=" + h.user + "\npassword=")
	reply = append(append(reply, h.token...), '\n')
	clear(h.token)
	h.token = nil
	_, _ = conn.Write(reply)
	clear(reply)
}

// readCredential reads the attributes of a question in the form Git gives them to a helper, up to an empty line.
func readCredential(r io.Reader) map[string]string {
	out := map[string]string{}
	lines := bufio.NewScanner(io.LimitReader(r, maxCredentialText))
	for lines.Scan() && lines.Text() != "" {
		name, value, _ := strings.Cut(lines.Text(), "=")
		out[name] = value
	}
	return out
}

// tokenHelper is the value of credential.helper that starts the hidden command of this program. Git runs it in a shell,
// also on Windows, where that shell takes slashes.
func tokenHelper() (string, error) {
	program, err := os.Executable()
	if err != nil {
		return "", err
	}
	return "!'" + strings.ReplaceAll(filepath.ToSlash(program), "'", `'\''`) + "' " + GitCredentialCommand, nil
}

// AnswerGitCredential is the hidden command: it asks the fetch of qargus that started Git for the token and writes it to
// out, which Git reads. Git also names the actions store and erase, which it does nothing for. Outside of a running
// fetch, for another server and after the first answer it writes nothing.
func AnswerGitCredential(ctx context.Context, action string, in io.Reader, out io.Writer) error {
	if action != "get" {
		return nil
	}
	var h handoverAddress
	data, err := base64.RawURLEncoding.DecodeString(os.Getenv(handoverEnv))
	if err != nil || json.Unmarshal(data, &h) != nil || h.Proof == "" {
		return errors.New("only Git gets an answer, while qargus fetches with a token of the vault")
	}
	asked := readCredential(in)
	ctx, cancel := context.WithTimeout(ctx, handoverWait)
	defer cancel()
	conn, err := h.endpoint().Dial(ctx)
	if err != nil {
		return fmt.Errorf("no fetch of qargus answers: %w", err)
	}
	defer conn.Close()
	_ = conn.SetDeadline(time.Now().Add(handoverWait))
	if _, err := fmt.Fprintf(conn, "proof=%s\nprotocol=%s\nhost=%s\nusername=%s\n\n", h.Proof, asked["protocol"], asked["host"], asked["username"]); err != nil {
		return err
	}
	_, err = io.Copy(out, io.LimitReader(conn, maxCredentialText))
	return err
}
