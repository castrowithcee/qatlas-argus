package vault

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/castrowithcee/qatlas-kit/vaultproc"

	"github.com/castrowithcee/qatlas-argus/internal/core"
)

// The tokens of Git accesses are a part of the document of their own: no function for the entries reads, lists or
// changes one, and no run gets one.

// The limits of the Git tokens, which share vaultproc.MaxState with the entries.
const (
	MaxGitTokens     = 200
	MaxGitTokenBytes = 4 << 10
)

// gitTokenInfo is a token without its value.
type gitTokenInfo struct {
	// Access is the ID of the Git access, Server the only one the token is for, as core.GitAccess.Origin has it.
	Access string `json:"access"`
	Server string `json:"server"`
}

type gitToken struct {
	gitTokenInfo
	Value []byte `json:"value"`
}

var errNoGitToken = errors.New("the vault has no token for it. Enter one")

func (d *document) gitTokens() []gitTokenInfo {
	var out []gitTokenInfo
	for _, t := range d.GitTokens {
		out = append(out, t.gitTokenInfo)
	}
	return out
}

func (d *document) findGitToken(access string) int {
	return slices.IndexFunc(d.GitTokens, func(t gitToken) bool { return t.Access == access })
}

// setGitToken puts the token in, in place of an earlier one of its access.
func (d *document) setGitToken(t gitToken) error {
	if i := d.findGitToken(t.Access); i >= 0 {
		clear(d.GitTokens[i].Value)
		d.GitTokens[i] = t
		return nil
	}
	if len(d.GitTokens) >= MaxGitTokens {
		return invalid("the vault holds at most %d Git tokens", MaxGitTokens)
	}
	d.GitTokens = append(d.GitTokens, t)
	return nil
}

// CheckGitToken refuses what cannot be a token, before a person types the passphrase. The error never quotes it.
func CheckGitToken(token []byte) error {
	switch token = bytes.TrimSpace(token); {
	case len(token) == 0:
		return invalid("the token is empty")
	case len(token) > MaxGitTokenBytes:
		return invalid("the token has more than %d bytes", MaxGitTokenBytes)
	case !utf8.Valid(token) || bytes.ContainsFunc(token, unicode.IsControl):
		return invalid("the token must be one line of text")
	}
	return nil
}

// GitTokenServer returns the server the token of the Git access with the ID was entered for, empty without a token. It
// works while the vault is locked.
func (v *Vault) GitTokenServer(access string) (string, error) {
	there, err := v.exists()
	if err != nil || !there {
		return "", err
	}
	l, err := v.readList()
	return l.gitTokenServer(access), err
}

func (l list) gitTokenServer(access string) string {
	for _, t := range l.GitTokens {
		if t.Access == access {
			return t.Server
		}
	}
	return ""
}

// gitTokenAnswer has no token where there is none for the access, or one for another server.
type gitTokenAnswer struct {
	Server string `json:"server"`
	Token  []byte `json:"token"`
}

// GitToken returns the token of the Git access with the ID for the server, for one fetch. Like every use, it opens a
// vault that is kept unlocked, and it restarts the time until the vault locks. The vault process compares the server with
// the one in the encrypted document, so a changed database gets no token for another one. The error of a locked vault
// wraps ErrLocked.
func (v *Vault) GitToken(ctx context.Context, access, server string) ([]byte, error) {
	if there, err := v.exists(); err != nil {
		return nil, err
	} else if !there {
		return nil, errNoGitToken
	}
	request, err := json.Marshal(gitTokenInfo{Access: access, Server: server})
	if err != nil {
		return nil, err
	}
	var answer gitTokenAnswer
	open, err := v.ask(ctx, opGitToken, request, &answer)
	switch {
	case ctx.Err() != nil:
		clear(answer.Token)
		return nil, ctx.Err()
	case open && err != nil:
		return nil, err
	case open && answer.Server == "":
		return nil, errNoGitToken
	case open && answer.Server != server:
		return nil, fmt.Errorf("its token in the vault is only for %s. Enter it again for the present address", strings.TrimPrefix(answer.Server, "https://"))
	case open:
		return answer.Token, nil
	}
	l, listErr := v.readList()
	if listErr == nil && l.gitTokenServer(access) == "" {
		return nil, errNoGitToken
	}
	return nil, lockedBy(err, listErr)
}

// sendGitToken answers opGitToken in the vault process.
func sendGitToken(_ context.Context, session *vaultproc.LongSession, request []byte) error {
	var asked gitTokenInfo
	if json.Unmarshal(request, &asked) != nil {
		return errors.New("the request cannot be read")
	}
	return sendAnswer(session, func(doc *document) any {
		i := doc.findGitToken(asked.Access)
		if i < 0 {
			return gitTokenAnswer{}
		}
		answer := gitTokenAnswer{Server: doc.GitTokens[i].Server}
		if answer.Server == asked.Server {
			answer.Token = doc.GitTokens[i].Value
		}
		return answer
	})
}

// GitSecrets are what a person types to give a Git access its token.
type GitSecrets struct {
	// Token is the token; nil leaves the one in the vault.
	Token []byte
	// Passphrase opens the vault, also one that is open.
	Passphrase []byte
	// Create makes the vault with the token as its first content, and Passphrase becomes its passphrase. KeepUnlocked
	// then has the meaning it has for Vault.Create.
	Create, KeepUnlocked bool
}

func (in GitSecrets) wipe() {
	clear(in.Token)
	clear(in.Passphrase)
}

func (v *Vault) putGitToken(ctx context.Context, in GitSecrets, a core.GitAccess) (Created, error) {
	if err := CheckGitToken(in.Token); err != nil {
		return Created{}, err
	}
	t := gitToken{gitTokenInfo: gitTokenInfo{Access: a.ID, Server: a.Origin()}, Value: bytes.TrimSpace(in.Token)}
	if in.Create {
		return v.createWith(ctx, in.Passphrase, &document{GitTokens: []gitToken{t}}, in.KeepUnlocked)
	}
	return Created{}, v.change(ctx, in.Passphrase, func(doc *document) error { return doc.setGitToken(t) })
}

// RemoveGitToken takes the token of the Git access with the ID out of the vault, which works while the vault is locked.
// The access stays and has no token then. Without a token nothing is changed and no passphrase needed.
func (v *Vault) RemoveGitToken(ctx context.Context, passphrase []byte, access string) error {
	defer clear(passphrase)
	// A list that cannot be read may hide a token; the change reads the document and writes the list anew.
	if server, err := v.GitTokenServer(access); err == nil && server == "" {
		return nil
	}
	return v.change(ctx, passphrase, func(doc *document) error {
		if i := doc.findGitToken(access); i >= 0 {
			clear(doc.GitTokens[i].Value)
			doc.GitTokens = slices.Delete(doc.GitTokens, i, i+1)
		}
		return nil
	})
}
