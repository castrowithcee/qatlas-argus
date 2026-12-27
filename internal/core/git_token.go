package core

import (
	"context"
	"errors"
	"fmt"
	"strings"
)

// GitSource is where a Git access gets its token.
type GitSource string

// The sources of a token.
const (
	// GitSourceHelper: the credential helper of the access gives it, and qargus never sees it.
	GitSourceHelper GitSource = "helper"
	// GitSourceVault: the vault of qargus keeps it under the ID of the access.
	GitSourceVault GitSource = "vault"
)

// GitTokenUser is the user name sent with a token of the vault when the access names none. GitHub documents it for its
// tokens, and GitLab takes any name that is not empty.
const GitTokenUser = "x-access-token"

// GitTokens are the tokens of the Git accesses in the vault. The package vault implements it, since it is built on this
// one; whoever opens a Store hands it over with UseGitTokens.
type GitTokens interface {
	// GitToken returns the token of the access with the ID for the server, as Origin has it; a token that was entered for
	// another server is refused. The caller overwrites it. The error of a locked vault wraps vault.ErrLocked.
	GitToken(ctx context.Context, access, server string) ([]byte, error)
	// GitTokenServer returns the server the token of the access was entered for, empty without a token. It works while
	// the vault is locked.
	GitTokenServer(access string) (string, error)
}

// UseGitTokens gives the store the tokens in the vault. Without them an access whose token is there fails.
func (s *Store) UseGitTokens(tokens GitTokens) { s.gitTokens = tokens }

var errNoGitTokens = errors.New("this part of qargus was started without the vault and cannot use a token in it; this is a fault of qargus")

// token returns the token of the access, whose source is the vault.
func (s *Store) token(ctx context.Context, a GitAccess) ([]byte, error) {
	if s.gitTokens == nil {
		return nil, errNoGitTokens
	}
	return s.gitTokens.GitToken(ctx, a.ID, a.Origin())
}

// checkTokenChange refuses a change of an access that does not go with its token in the vault: only the passphrase
// takes the token out or lets it go to another server.
func (s *Store) checkTokenChange(before, after GitAccess) error {
	if before.Source != GitSourceVault && after.Source != GitSourceVault {
		return nil
	}
	if s.gitTokens == nil {
		return errNoGitTokens
	}
	server, err := s.gitTokens.GitTokenServer(after.ID)
	switch {
	case err != nil || server == "":
		return err
	case after.Source != GitSourceVault:
		return refuse(GitAccessSource, fmt.Errorf("%w: the token of the Git access %q must be removed from the vault first, which needs the passphrase",
			ErrInvalid, before.Name))
	case server != after.Origin():
		return refuse(GitAccessAddress, fmt.Errorf("%w: the token in the vault is only for %s; enter it again together with the new address",
			ErrInvalid, strings.TrimPrefix(server, "https://")))
	}
	return nil
}

// checkTokenGone refuses to remove an access whose token would stay in the vault.
func (s *Store) checkTokenGone(a GitAccess) error {
	if s.gitTokens == nil {
		if a.Source == GitSourceVault {
			return errNoGitTokens
		}
		return nil
	}
	server, err := s.gitTokens.GitTokenServer(a.ID)
	if err == nil && server != "" {
		err = fmt.Errorf("%w: the token of the Git access %q must be removed from the vault with it, which needs the passphrase", ErrInvalid, a.Name)
	}
	return err
}
