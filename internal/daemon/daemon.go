// Package daemon sets up and steers the qargus service as a systemd service of the user. It wraps the service of
// the kit with what qargus needs around it: the search path and the data directory of the person who sets it up,
// the runs a stop would cancel, and a service somebody runs by hand.
package daemon

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"time"

	"github.com/castrowithcee/qatlas-kit/userservice"

	"github.com/castrowithcee/qatlas-argus/internal/client"
	"github.com/castrowithcee/qatlas-argus/internal/core"
	"github.com/castrowithcee/qatlas-argus/internal/core/provision"
	"github.com/castrowithcee/qatlas-argus/internal/core/runs"
	"github.com/castrowithcee/qatlas-argus/internal/protocol"
	"github.com/castrowithcee/qatlas-argus/internal/service"
)

// LingerCommand lets the services of a user run without a login; EnableLinger does the same.
const LingerCommand = "loginctl enable-linger"

// answerTime is how long a started service gets to answer on its socket.
const answerTime = 15 * time.Second

// Status is the state of the service of this user.
type Status struct {
	// Installed says that systemd starts the service at login, Running that it runs now.
	Installed, Running bool
	// Path is the search path the service was set up with, else empty. One that runs uses it from its next start.
	Path string
	// PID is the process of the running service, else 0.
	PID int
	// Version is the qargus version of the service that answers on the socket, else empty.
	Version string
	// ByHand says that a service answers that systemd did not start: somebody runs `qargus serve`.
	ByHand bool
	// Linger says that the service also runs while the user is not logged in.
	Linger bool
	// Tests is the number of running and waiting runs of the running service; stopping it cancels them.
	Tests int
	// Restarting says that the service restarts after an update once its tests are done.
	Restarting bool
}

// Error is a refusal with the next step for the person or agent.
type Error struct{ Message, NextStep string }

func (e *Error) Error() string { return e.Message + ". " + e.NextStep }

// Host is what the service takes from the machine; the zero value is the real one. Tests replace it.
type Host struct {
	// Run runs systemctl and loginctl and returns their standard output.
	Run func(ctx context.Context, name string, args ...string) ([]byte, error)
	// Executable is the path of the running program.
	Executable func() (string, error)
	// Ask returns the answer of the service on the socket to the handshake.
	Ask func(ctx context.Context) (protocol.Message, error)
	// Signal asks the service in the process to restart once its tests are done.
	Signal func(pid int) error
	// Tests counts the runs the process owns.
	Tests func(pid int) (int, error)
	// Runner runs what EnableLinger needs administrator rights for; the zero value refuses it.
	Runner provision.Runner
	// Wait is how long a started service gets to answer.
	Wait time.Duration
}

// Service is the service of this user.
type Service struct{ h Host }

// New returns the service of this user, or service.ErrUnsupported on a system without one.
func New(h Host) (*Service, error) {
	if runtime.GOOS != "linux" {
		return nil, service.ErrUnsupported
	}
	if h.Run == nil {
		h.Run = runCommand
	}
	if h.Executable == nil {
		h.Executable = os.Executable
	}
	if h.Ask == nil {
		h.Ask = ask
	}
	if h.Signal == nil {
		h.Signal = service.SignalRestart
	}
	if h.Tests == nil {
		h.Tests = runs.OwnedBy
	}
	if h.Wait == 0 {
		h.Wait = answerTime
	}
	return &Service{h}, nil
}

// runCommand leaves out the error output: the caller words its own message.
func runCommand(ctx context.Context, name string, args ...string) ([]byte, error) {
	var out bytes.Buffer
	cmd := exec.CommandContext(ctx, name, args...)
	cmd.Stdout = &out
	err := cmd.Run()
	return out.Bytes(), err
}

// ask returns an empty answer for a service that answers but speaks another protocol.
func ask(ctx context.Context) (protocol.Message, error) {
	ctx, cancel := context.WithTimeout(ctx, client.DialTimeout)
	defer cancel()
	c, err := client.Dial(ctx)
	var perr *protocol.Error
	switch {
	case errors.As(err, &perr):
		return protocol.Message{}, nil
	case err != nil:
		return protocol.Message{}, err
	}
	defer c.Close()
	return c.Hello, nil
}

// unit is the service of the kit; args are only needed to install it. It fails without a user manager.
func (s *Service) unit(ctx context.Context, args ...string) (*userservice.Service, error) {
	if _, err := s.h.Run(ctx, "systemctl", "--user", "show", "--property=Version"); err != nil {
		return nil, &Error{"no systemd user manager is reachable, so the service cannot be set up or steered",
			"Log in as this user, not through su or sudo, on a system with systemd, or run `qargus serve` in a terminal."}
	}
	return userservice.New(userservice.Config{Program: runs.ServiceProgram, Args: append([]string{"serve"}, args...)},
		userservice.WithRunner(s.h.Run))
}

// Status reads the state of the service.
func (s *Service) Status(ctx context.Context) (Status, error) {
	u, err := s.unit(ctx)
	if err != nil {
		return Status{}, err
	}
	return s.status(ctx, u)
}

func (s *Service) status(ctx context.Context, u *userservice.Service) (Status, error) {
	k, err := u.Status(ctx)
	if err != nil {
		return Status{}, &Error{fmt.Sprintf("the state of the service is not readable: %v", err),
			"If its unit was changed by hand, run `qargus service install` to write it again."}
	}
	st := Status{Installed: k.Installed, Running: k.Running, PID: k.PID}
	if k.Installed {
		if st.Path, err = unitPath(u.Paths().Definition); err != nil {
			return Status{}, fmt.Errorf("cannot read the search path of the service: %w", err)
		}
	}
	hello, err := s.h.Ask(ctx)
	if err == nil {
		st.Version, st.Restarting, st.ByHand = hello.Version, hello.Restarting, !k.Running
	}
	// A state that is not readable counts as off.
	st.Linger, _ = u.Linger(ctx)
	if k.Running {
		if st.Tests, err = s.h.Tests(k.PID); err != nil {
			return Status{}, fmt.Errorf("cannot read the tests of the service: %w", err)
		}
	}
	return st, nil
}

// Install writes the entry that starts the service at login, with the search path and, where QARGUS_DATA_DIR is
// set, the data directory of the calling process. It does not start the service; one that runs keeps its settings
// until it restarts.
func (s *Service) Install(ctx context.Context) error {
	args, err := serveArgs()
	if err != nil {
		return err
	}
	u, err := s.unit(ctx, args...)
	if err != nil {
		return err
	}
	if err := s.checkProgram(u.Paths().Program); err != nil {
		return err
	}
	return u.Install(ctx)
}

// EnableLinger keeps the service, as every service of this user, running without a login. Ask before calling it. Where
// the system leaves that to an administrator it goes through sudo; a *provision.Failed names the command that failed.
func (s *Service) EnableLinger(ctx context.Context) error {
	u, err := s.unit(ctx)
	if err != nil {
		return err
	}
	return provision.EnableLinger(ctx, u, s.h.Runner, os.Getuid() == 0)
}

// unitSafe is what the kit takes as an argument of a service.
var unitSafe = regexp.MustCompile(`^[A-Za-z0-9_.,:=@/+-]+$`)

// pathOption is the option of `qargus serve` that sets the search path.
const pathOption = "--path="

// serveArgs hands the environment the service needs to `qargus serve` as options, since the unit sets none.
func serveArgs() ([]string, error) {
	path := os.Getenv("PATH")
	if !unitSafe.MatchString(path) {
		var bad []string
		for _, dir := range strings.Split(path, ":") {
			if dir != "" && !unitSafe.MatchString(dir) {
				bad = append(bad, strconv.Quote(dir))
			}
		}
		if len(bad) == 0 {
			return nil, &Error{"PATH is empty, so the service would not find the programs of the tests", "Set PATH, then run the command again."}
		}
		return nil, &Error{"the service cannot take over the search path: systemd allows only letters, digits and _ . , : = @ / + - here, not " +
			strings.Join(bad, ", "), "Set PATH without these directories for this command, then run it again."}
	}
	args := []string{pathOption + path}
	if os.Getenv(core.DataDirEnv) == "" {
		return args, nil
	}
	dir, err := core.DataDir()
	if err != nil {
		return nil, err
	}
	if !unitSafe.MatchString(dir) {
		return nil, &Error{fmt.Sprintf("the service cannot take over the data directory %q of %s: only letters, digits and _ . , : = @ / + - are allowed",
			dir, core.DataDirEnv), "Use a data directory without other characters, or unset " + core.DataDirEnv + ", then run the command again."}
	}
	return append(args, "--data-dir="+dir), nil
}

// unitPath is the search path serveArgs wrote into the unit; empty where a unit changed by hand names none.
func unitPath(unit string) (string, error) {
	b, err := os.ReadFile(unit)
	if err != nil {
		return "", err
	}
	for _, line := range strings.Split(string(b), "\n") {
		start, ok := strings.CutPrefix(line, "ExecStart=")
		if !ok {
			continue
		}
		for _, arg := range strings.Fields(start) {
			if path, ok := strings.CutPrefix(arg, pathOption); ok {
				return path, nil
			}
		}
	}
	return "", nil
}

// checkProgram refuses to set up a service that would run another program than this one.
func (s *Service) checkProgram(want string) error {
	exe, err := s.h.Executable()
	if err != nil {
		return err
	}
	if sameFile(want, exe) {
		return nil
	}
	return &Error{fmt.Sprintf("the service runs the program %s, but this qargus is %s", want, exe),
		"Install qargus at the first place, where its installer puts it, and run `qargus service install` there."}
}

// installed returns the service and its state, or an error when there is nothing to steer.
func (s *Service) installed(ctx context.Context) (*userservice.Service, Status, error) {
	u, err := s.unit(ctx)
	if err != nil {
		return nil, Status{}, err
	}
	st, err := s.status(ctx, u)
	if err == nil && !st.Installed && !st.Running {
		err = &Error{"the service is not set up", "Run `qargus service install` first."}
	}
	return u, st, err
}

// Start starts the service and waits until it answers; one that runs is left alone.
func (s *Service) Start(ctx context.Context) error {
	u, st, err := s.installed(ctx)
	if err != nil || st.Running {
		return err
	}
	return s.begin(ctx, st, u.Start)
}

// Restart cancels the runs of the service, starts it again and waits until it answers.
func (s *Service) Restart(ctx context.Context) error {
	u, st, err := s.installed(ctx)
	if err != nil {
		return err
	}
	return s.begin(ctx, st, u.Restart)
}

// begin refuses to start beside a service somebody runs by hand: the new one would end at once, again and again.
func (s *Service) begin(ctx context.Context, st Status, start func(context.Context) error) error {
	if st.ByHand {
		return &Error{"a service started by hand with `qargus serve` runs already, and only one runs per user",
			"Stop it, for example with Ctrl+C in its terminal, then run the command again."}
	}
	if err := start(ctx); err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(ctx, s.h.Wait)
	defer cancel()
	for {
		if _, err := s.h.Ask(ctx); err == nil {
			return nil
		}
		select {
		case <-ctx.Done():
			return &Error{"the service was started but does not answer",
				"Read why with `journalctl --user -u " + runs.ServiceUnit + "`."}
		case <-time.After(100 * time.Millisecond):
		}
	}
}

// Stop stops the service and cancels its runs. It starts again at the next login.
func (s *Service) Stop(ctx context.Context) error {
	u, _, err := s.installed(ctx)
	if err != nil {
		return err
	}
	return u.Stop(ctx)
}

// Remove stops the service, cancels its runs and removes its entry. Without one it does nothing.
func (s *Service) Remove(ctx context.Context) error {
	u, err := s.unit(ctx)
	if err != nil {
		return err
	}
	return u.Remove(ctx)
}
