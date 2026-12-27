// Package provision installs the programs qargus itself needs with the package manager of the system and turns on
// lingering for its service. It asks nobody: a surface shows the steps and calls it only after a yes. Every program,
// argument and package name is fixed here; only the ID of the user is added.
package provision

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/castrowithcee/qatlas-kit/userservice"
)

// limit bounds one installation, which downloads, and the time to type a password.
const limit = 30 * time.Minute

// ErrNotCarried says that the package manager does not know the package.
var ErrNotCarried = errors.New("the package manager does not carry it")

// Failed is a step that failed. ByHand is the command line with which a person does the same in a terminal.
type Failed struct {
	ByHand string
	Err    error
}

func (e *Failed) Error() string {
	return fmt.Sprintf("%v; run it yourself in a terminal: `%s`", e.Err, e.ByHand)
}

func (e *Failed) Unwrap() error { return e.Err }

// Machine is what decides how a program is installed.
type Machine struct {
	GOOS     string
	Root     bool
	LookPath func(string) (string, error)
}

// Runner runs the steps. The zero value changes nothing: a surface that offers a repair hands over its own or Local.
type Runner struct {
	// Query runs a program that changes nothing and returns its standard output.
	Query func(ctx context.Context, argv []string) ([]byte, error)
	// Change runs a program that changes the machine. Where Ask holds, the program gets the terminal itself, as sudo
	// asks for the password there; the runner never sees it. An error of the program has a method ExitCode.
	Change func(ctx context.Context, argv []string) error
	// Ask reports whether a person can type a password at the terminal; nil means no.
	Ask func() bool
}

// elevated is argv with administrator rights: as it is for root, else through sudo, which without a terminal fails
// instead of asking.
func (r Runner) elevated(root bool, argv ...string) []string {
	switch {
	case root:
		return argv
	case r.Ask != nil && r.Ask():
		return append([]string{"sudo"}, argv...)
	}
	return append([]string{"sudo", "-n"}, argv...)
}

// byHand is the command line of steps for a person at a terminal.
func byHand(steps ...[]string) string {
	lines := make([]string, len(steps))
	for i, argv := range steps {
		if len(argv) > 1 && argv[0] == "sudo" && argv[1] == "-n" {
			argv = append([]string{"sudo"}, argv[2:]...)
		}
		lines[i] = strings.Join(argv, " ")
	}
	return strings.Join(lines, " && ")
}

func (r Runner) change(ctx context.Context, argv []string) error {
	if r.Change == nil {
		return errors.New("qargus may not change this machine here")
	}
	return r.Change(ctx, argv)
}

// manager is a package manager. sudo says that it needs administrator rights.
type manager struct {
	program  string
	sudo     bool
	packages map[string]string
	refresh  []string
	install  []string
	// known asks for a package before the installation; nil where the installation itself tells.
	known func(ctx context.Context, r Runner, pkg string) bool
}

// managers are the package managers of each system in the order they are looked for. Homebrew carries make only as
// gmake, which no recipe calls.
var managers = map[string][]manager{
	"linux": {
		{program: "apt-get", sudo: true, packages: sameName, refresh: []string{"apt-get", "update"},
			install: []string{"apt-get", "install", "-y"}, known: knownToApt},
		{program: "dnf", sudo: true, packages: sameName, install: []string{"dnf", "install", "-y"}, known: knownToDnf},
	},
	"darwin": {
		{program: "brew", packages: map[string]string{"git": "git", "just": "just"}, install: []string{"brew", "install", "--formula"}},
	},
	"windows": {
		{program: "winget", packages: map[string]string{"git": "Git.Git", "just": "Casey.Just", "make": "ezwinports.make"},
			install: []string{"winget", "install", "--source", "winget", "--accept-source-agreements", "--accept-package-agreements",
				"--disable-interactivity", "--exact", "--id"}},
	},
}

var sameName = map[string]string{"git": "git", "just": "just", "make": "make"}

func knownToApt(ctx context.Context, r Runner, pkg string) bool {
	_, err := r.Query(ctx, []string{"apt-cache", "show", pkg})
	return exitCode(err) != aptFailed
}

// knownToDnf goes by the output, as the exit code is 0 either way. A failed query leaves the answer to the installation.
func knownToDnf(ctx context.Context, r Runner, pkg string) bool {
	out, err := r.Query(ctx, []string{"dnf", "-q", "repoquery", pkg})
	return err != nil || strings.TrimSpace(string(out)) != ""
}

// Exit codes: of apt, and of winget for an unknown package, one that is installed, and one without a newer version.
const (
	aptFailed          = 100
	wingetNotFound     = 0x8A150014
	wingetInstalled    = 0x8A150061
	wingetNoNewVersion = 0x8A15002B
)

func exitCode(err error) int {
	var e interface{ ExitCode() int }
	if errors.As(err, &e) {
		return e.ExitCode()
	}
	return 0
}

// Install is the installation of one program.
type Install struct {
	// Manager is the program of the package manager.
	Manager string
	// Steps are the exact commands in their order.
	Steps [][]string

	manager manager
	pkg     string
	run     Runner
}

// NewInstall says how program is installed on m. It is false where only a person can: without a known package
// manager or a package for it, without sudo, and for root on macOS, whose Homebrew refuses root.
func NewInstall(m Machine, r Runner, program string) (*Install, bool) {
	for _, man := range managers[m.GOOS] {
		if _, err := m.LookPath(man.program); err != nil {
			continue
		}
		pkg, ok := man.packages[program]
		if !ok || m.GOOS == "darwin" && m.Root {
			return nil, false
		}
		if man.sudo && !m.Root {
			if _, err := m.LookPath("sudo"); err != nil {
				return nil, false
			}
		}
		i := &Install{Manager: man.program, manager: man, pkg: pkg, run: r}
		install := append(append([]string{}, man.install...), pkg)
		for _, argv := range [][]string{man.refresh, install} {
			switch {
			case argv == nil:
			case man.sudo:
				i.Steps = append(i.Steps, r.elevated(m.Root, argv...))
			default:
				i.Steps = append(i.Steps, argv)
			}
		}
		return i, true
	}
	return nil, false
}

// Run installs the program. It returns ErrNotCarried or a Failed.
func (i *Install) Run(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, limit)
	defer cancel()
	last := len(i.Steps) - 1
	for _, argv := range i.Steps[:last] {
		// A broken package source of somebody else fails the refresh and need not stop the installation.
		if err := i.run.change(ctx, argv); err != nil && exitCode(err) != aptFailed {
			return &Failed{byHand(i.Steps...), err}
		}
	}
	if i.manager.known != nil && i.run.Query != nil && !i.manager.known(ctx, i.run, i.pkg) {
		return ErrNotCarried
	}
	err := i.run.change(ctx, i.Steps[last])
	// Windows exit codes have 32 bits without a sign.
	switch uint32(exitCode(err)) {
	case wingetNotFound:
		return ErrNotCarried
	case wingetInstalled, wingetNoNewVersion:
		return nil
	}
	if err != nil {
		return &Failed{byHand(i.Steps...), err}
	}
	return nil
}

// LingerSteps are the commands of EnableLinger for the user: the second runs only where the system refuses the
// first. Root has no second one.
func LingerSteps(r Runner, uid int) [][]string {
	id := strconv.Itoa(uid)
	steps := [][]string{{"loginctl", "--no-ask-password", "enable-linger", id}}
	if uid != 0 {
		steps = append(steps, r.elevated(false, "loginctl", "enable-linger", id))
	}
	return steps
}

// EnableLinger turns on lingering for this user, which affects all services of the user. Where the system leaves that
// to an administrator it goes through sudo; a Failed names the command.
func EnableLinger(ctx context.Context, u *userservice.Service, r Runner, root bool) error {
	ctx, cancel := context.WithTimeout(ctx, limit)
	defer cancel()
	err := u.EnableLinger(ctx)
	var refused *userservice.LingerRefusedError
	if root || !errors.As(err, &refused) {
		return err
	}
	// The command names the ID of this user, as sudo would else mean root.
	argv := r.elevated(false, strings.Fields(refused.Command)...)
	if err := r.change(ctx, argv); err != nil {
		return &Failed{byHand(argv), err}
	}
	return nil
}
