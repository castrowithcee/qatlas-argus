package vault

import (
	"context"
	"errors"
	"fmt"
	"os"
	"time"

	"github.com/castrowithcee/qatlas-kit/background"
	"github.com/castrowithcee/qatlas-kit/localipc"
	kitvault "github.com/castrowithcee/qatlas-kit/vault"
	"github.com/castrowithcee/qatlas-kit/vaultproc"

	"github.com/castrowithcee/qatlas-argus/internal/core"
)

const (
	// protocolVersion is the version of this package's own operations of the vault process.
	protocolVersion = 1
	proofLabel      = "qargus vault process v1\n"
	// opReload makes the vault process read the document from disk with the key it holds. It carries no secret.
	opReload = "reload"
	// opValues sends the values of the project whose ID is the request. It is a long operation, because the values of
	// one project may exceed the size of a short answer.
	opValues = "values"
	// opGitToken sends the token of one Git access for one server. It is a long operation too, so that it
	// holds up no other request.
	opGitToken = "git-token"
	// valuesDrain is how long an answer under way may go on when the vault is handed over to a new program.
	valuesDrain = 5 * time.Second

	startLimit = 30 * time.Second
	endLimit   = 5 * time.Second
)

// startProcess is vaultproc.Start; a test counts its calls.
var startProcess = vaultproc.Start

// endpoint is the channel of the vault process, in the runtime directory the service of qargus uses as well.
func (v *Vault) endpoint() (localipc.Endpoint, error) {
	base, err := vaultproc.SocketBase("vault-", v.Dir())
	if err != nil {
		return localipc.Endpoint{}, err
	}
	return localipc.Endpoint{RuntimeDirName: "qatlas-argus", SocketBase: base, FallbackDir: v.data, FallbackDirName: "run",
		RuntimeAccess: localipc.RuntimeReadable, PipePrefix: "qatlas-argus-", ErrorName: "the vault process channel"}, nil
}

func (v *Vault) client(kv *kitvault.Vault) (*vaultproc.Client, error) {
	endpoint, err := v.endpoint()
	if err != nil {
		return nil, err
	}
	recipient, err := kv.Recipient()
	if err != nil {
		return nil, err
	}
	return &vaultproc.Client{Endpoint: endpoint, Recipient: recipient, Version: protocolVersion, ProofLabel: proofLabel}, nil
}

// processEnv is the whole environment of a vault process: what places its socket, what Windows needs to load its
// libraries, the home directory and the data directory. Nothing else of the environment of a run, a test or a shell
// reaches it.
func (v *Vault) processEnv() []string {
	env := []string{core.DataDirEnv + "=" + v.data}
	for _, name := range []string{"XDG_RUNTIME_DIR", "TMPDIR", "HOME", "USERPROFILE", "SYSTEMROOT"} {
		if value, ok := os.LookupEnv(name); ok {
			env = append(env, name+"="+value)
		}
	}
	return env
}

// start starts the vault process of the unlocked vault. A process that already answers stays and none is started. The
// caller holds exclusive.
func (v *Vault) start(ctx context.Context, kv *kitvault.Vault) (vaultproc.Status, error) {
	client, err := v.client(kv)
	if err != nil {
		return vaultproc.Status{}, err
	}
	snap, err := kv.Snapshot()
	if err != nil {
		return vaultproc.Status{}, err
	}
	defer clear(snap.Document)
	return startProcess(ctx, client, background.Command{Args: serveArgs(false), Env: v.processEnv()}, snap,
		background.Options{Timeout: startLimit})
}

// restart ends the vault process, whatever it is, and starts a new one that reads the settings anew.
func (v *Vault) restart(ctx context.Context, kv *kitvault.Vault) error {
	if err := v.end(ctx, kv); err != nil {
		return err
	}
	_, err := v.start(ctx, kv)
	return err
}

// refresh gives a running vault process the document as it is stored now. A process that cannot take it over is
// replaced, so none goes on with values that were changed.
func (v *Vault) refresh(ctx context.Context, kv *kitvault.Vault) error {
	client, err := v.client(kv)
	if err != nil {
		return err
	}
	err = client.Call(ctx, opReload, nil, nil)
	if err == nil || errors.Is(err, vaultproc.ErrNotRunning) {
		return nil
	}
	return v.restart(ctx, kv)
}

// end ends the vault process and returns nil once none serves the vault. A process that does not take the request, such
// as one of another release or one that holds the key of an earlier vault, is told to end by the system, which locks it
// as well.
func (v *Vault) end(ctx context.Context, kv *kitvault.Vault) error {
	client, err := v.client(kv)
	if err == nil {
		if err = client.Lock(ctx); err == nil || errors.Is(err, vaultproc.ErrNotRunning) {
			return nil
		}
	}
	endpoint, endpointErr := v.endpoint()
	if endpointErr != nil {
		return endpointErr
	}
	_, endErr := endpoint.EndHolder(ctx)
	for deadline := time.Now().Add(endLimit); endErr == nil && time.Now().Before(deadline); time.Sleep(20 * time.Millisecond) {
		_, endErr = endpoint.Holder(ctx)
	}
	switch {
	case errors.Is(endErr, localipc.ErrNotServed):
		return nil
	case endErr == nil:
		endErr = errors.New("it still runs")
	}
	return fmt.Errorf("the vault process could not be ended: %w", errors.Join(err, endErr))
}

// Open opens a vault that is kept unlocked with its machine key where no vault process runs, as after a restart of the
// machine. Of calls at once one starts the process and the others find it. It reports whether the vault is open now;
// false without an error means that it needs the passphrase, or that there is none.
func (v *Vault) Open(ctx context.Context) (bool, error) {
	if there, err := v.exists(); err != nil || !there {
		return false, err
	}
	_, open, err := v.open(ctx)
	return open, err
}

func (v *Vault) open(ctx context.Context) (vaultproc.Status, bool, error) {
	// A process that another call starts right now may refuse until its socket is private, so a failure is asked again
	// once that call is done.
	st, open, err := v.processStatus(ctx)
	if open || err == nil && !v.hasMachineKey() {
		return st, open, err
	}
	release, err := v.exclusive()
	if err != nil {
		return vaultproc.Status{}, false, err
	}
	defer release()
	// Another call may have opened the vault, or locked it, while this one waited.
	if st, open, err := v.processStatus(ctx); open || err != nil || !v.hasMachineKey() {
		return st, open, err
	}
	kv, err := v.kit()
	if err != nil {
		return vaultproc.Status{}, false, err
	}
	defer kv.Forget()
	if ok, err := v.unlockWithMachineKey(kv); err != nil || !ok {
		return vaultproc.Status{}, false, err
	}
	st, err = v.start(ctx, kv)
	return st, err == nil, err
}

// processStatus asks the vault process; false without an error means that none runs.
func (v *Vault) processStatus(ctx context.Context) (vaultproc.Status, bool, error) {
	kv, err := v.kit()
	if err != nil {
		return vaultproc.Status{}, false, err
	}
	client, err := v.client(kv)
	if err != nil {
		return vaultproc.Status{}, false, err
	}
	st, err := client.Status(ctx)
	if errors.Is(err, vaultproc.ErrNotRunning) {
		return st, false, nil
	}
	return st, err == nil, err
}

// Unlock opens the vault with the passphrase and leaves it open in the vault process. A vault that is kept unlocked
// also gets a new machine key, which a lock by hand took away.
func (v *Vault) Unlock(ctx context.Context, passphrase []byte) error {
	defer clear(passphrase)
	return v.unlocked(passphrase, func(kv *kitvault.Vault, doc *document) error {
		if err := v.writeList(doc); err != nil {
			return err
		}
		if err := v.setMachineKey(kv, doc.KeepUnlocked); err != nil {
			return err
		}
		if err := v.refresh(ctx, kv); err != nil {
			return err
		}
		_, err := v.start(ctx, kv)
		return err
	})
}

// Lock locks the vault by hand: it removes the machine key first and then ends the vault process, so no call opens the
// vault in between. It takes a way in away and needs no passphrase. The setting to keep the vault unlocked stays and
// counts again from the next unlock with the passphrase.
func (v *Vault) Lock(ctx context.Context) error {
	there, err := v.exists()
	if err != nil {
		return err
	}
	kv, err := v.kit()
	if err != nil {
		return err
	}
	if !there {
		// The vault may have been deleted by hand while its process ran.
		return errors.Join(removeFile(v.MachineKeyPath()), v.end(ctx, kv))
	}
	release, err := v.exclusive()
	if err != nil {
		return err
	}
	defer release()
	return errors.Join(v.removeMachineKey(kv), v.end(ctx, kv))
}
