// Command fakerelease is the release server of the scenario: it keeps a test signing key in a directory, prints its
// public key, and runs a command while a local fake release server serves signed releases.
//
//	fakerelease key <dir>
//	fakerelease serve <dir> <program> <tag>... -- <command> [args...]
//
// serve gives the command the server in QARGUS_RELEASE_API, and ends with the exit code of the command.
package main

import (
	"crypto/ed25519"
	"crypto/rand"
	"encoding/pem"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"

	"golang.org/x/crypto/ssh"

	"github.com/castrowithcee/qatlas-argus/internal/release"
	"github.com/castrowithcee/qatlas-argus/internal/releasefake"
)

func main() {
	code, err := run(os.Args[1:])
	if err != nil {
		fmt.Fprintln(os.Stderr, "fakerelease:", err)
		code = 1
	}
	os.Exit(code)
}

func run(args []string) (int, error) {
	switch {
	case len(args) == 2 && args[0] == "key":
		signer, err := loadSigner(args[1])
		if err != nil {
			return 0, err
		}
		fmt.Println(releasefake.AuthorizedKey(signer))
		return 0, nil
	case len(args) >= 6 && args[0] == "serve":
		return serve(args[1:])
	}
	return 0, errors.New("usage: fakerelease key <dir> | serve <dir> <program> <tag>... -- <command> [args...]")
}

func serve(args []string) (int, error) {
	sep := slices.Index(args, "--")
	if sep < 3 || sep == len(args)-1 {
		return 0, errors.New("serve needs a directory, a program, at least one tag, -- and a command")
	}
	signer, err := loadSigner(args[0])
	if err != nil {
		return 0, err
	}
	program, err := os.ReadFile(args[1])
	if err != nil {
		return 0, err
	}
	srv := releasefake.New(releasefake.Outside(), signer, program, args[2:sep]...)
	defer srv.Close()
	cmd := exec.Command(args[sep+1], args[sep+2:]...)
	cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr
	cmd.Env = append(os.Environ(), release.APIEnv+"="+srv.API())
	err = cmd.Run()
	if exit, ok := errors.AsType[*exec.ExitError](err); ok {
		return exit.ExitCode(), nil
	}
	return 0, err
}

// loadSigner reads the test key of dir, or makes it on the first call.
func loadSigner(dir string) (ssh.Signer, error) {
	path := filepath.Join(dir, "key")
	raw, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		_, private, gerr := ed25519.GenerateKey(rand.Reader)
		if gerr != nil {
			return nil, gerr
		}
		block, gerr := ssh.MarshalPrivateKey(private, "")
		if gerr != nil {
			return nil, gerr
		}
		raw = pem.EncodeToMemory(block)
		if gerr := os.MkdirAll(dir, 0o700); gerr != nil {
			return nil, gerr
		}
		err = os.WriteFile(path, raw, 0o600)
	}
	if err != nil {
		return nil, err
	}
	return ssh.ParsePrivateKey(raw)
}
