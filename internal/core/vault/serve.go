package vault

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"golang.org/x/crypto/ssh"

	"github.com/castrowithcee/qatlas-kit/localipc"
	kitvault "github.com/castrowithcee/qatlas-kit/vault"
	"github.com/castrowithcee/qatlas-kit/vaultproc"

	"github.com/castrowithcee/qatlas-argus/internal/release"
)

// The arguments of the hidden command that calls Serve. The vault process of an older release starts its successor from
// a newer program with them, so they never change.
const (
	ServeCommand  = "vault"
	ServeVerb     = "serve"
	SuccessorFlag = "successor"
)

func serveArgs(successor bool) []string {
	args := []string{ServeCommand, ServeVerb}
	if successor {
		args = append(args, "--"+SuccessorFlag)
	}
	return args
}

// keptOpen stands for no limit, because a vault process needs a time after which it locks.
const keptOpen = 100 * 365 * 24 * time.Hour

// ServeOptions configure Serve.
type ServeOptions struct {
	// Version is the version of the running program. A release that is older does not get the open vault.
	Version string
	// Keys are the public keys that may sign a release; see release.TrustedKeys.
	Keys []ssh.PublicKey
	// Successor is set with SuccessorFlag.
	Successor bool
}

// Serve is the vault process, which the hidden command only calls. It takes the open vault from the process that
// started it, holds it until it locks and then returns; the program must end then. Called by hand it fails and changes
// nothing.
func (v *Vault) Serve(ctx context.Context, opts ServeOptions) error {
	return vaultproc.Run(ctx, vaultproc.RunOptions{Successor: opts.Successor,
		Configure: func(key *kitvault.Key, _ vaultproc.Config, _ *localipc.Endpoint) (vaultproc.Config, *localipc.Endpoint, error) {
			config, err := v.processConfig(key, opts)
			return config, nil, err
		}})
}

// processConfig reads the settings with the key of the vault from its encrypted document.
func (v *Vault) processConfig(key *kitvault.Key, opts ServeOptions) (vaultproc.Config, error) {
	endpoint, err := v.endpoint()
	if err != nil {
		return vaultproc.Config{}, err
	}
	kv, err := kitvault.OpenWithIdentity(v.kitOptions(), key)
	if err != nil {
		return vaultproc.Config{}, err
	}
	defer kv.Forget()
	doc, err := documentOf(kv)
	if err != nil {
		return vaultproc.Config{}, err
	}
	defer doc.wipe()
	idle := doc.lockAfter()
	if doc.KeepUnlocked {
		idle = keptOpen
	}
	return vaultproc.Config{Endpoint: endpoint, Version: protocolVersion, ProofLabel: proofLabel, IdleTimeout: idle,
		Handlers: map[string]vaultproc.HandlerFunc{opReload: v.reload},
		LongOperations: map[string]vaultproc.LongOperation{opValues: {Group: opValues, Handler: sendValues},
			opGitToken: {Group: opValues, Handler: sendGitToken}},
		LongGroups: map[string]vaultproc.LongGroup{opValues: {Drain: valuesDrain}},
		Handover: &vaultproc.HandoverConfig{Namespace: release.Namespace, TrustedKeys: opts.Keys,
			ProgramName: release.Program, SuccessorArgs: serveArgs(true),
			HandsOver: func(*kitvault.Key) bool { return true },
			Older:     func(archive string) (bool, error) { return release.Older(archive, opts.Version) }}}, nil
}

// reload answers opReload.
func (v *Vault) reload(_ context.Context, held *vaultproc.Held, _ json.RawMessage) (any, error) {
	kv, err := kitvault.OpenWithIdentity(v.kitOptions(), held.Identity())
	if err != nil {
		return nil, err
	}
	defer kv.Forget()
	data, err := kv.Document()
	if err != nil || data == nil {
		return nil, errors.Join(errDocument, err)
	}
	defer clear(data)
	held.Replace(data)
	held.Touch()
	return nil, nil
}
