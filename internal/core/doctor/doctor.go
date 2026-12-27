// Package doctor holds the checks of this machine, the service and the projects, on the registry of the kit.
// The checks change nothing: they read, and run only commands that report. A repair changes the machine; only a surface
// that sets Options.Repair gets any, and it runs them after a yes.
package doctor

import (
	"context"
	"errors"
	"io/fs"
	"os"
	"os/exec"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"time"

	kit "github.com/castrowithcee/qatlas-kit/doctor"

	"github.com/castrowithcee/qatlas-argus/internal/core"
	"github.com/castrowithcee/qatlas-argus/internal/core/provision"
	"github.com/castrowithcee/qatlas-argus/internal/core/runs"
	"github.com/castrowithcee/qatlas-argus/internal/core/vault"
)

// MinFreeBytes is the free space below which the disk of the data directory is reported.
const MinFreeBytes = 1 << 30

// Time limits: of one external command, of one remote and of a whole check.
const (
	commandTimeout = 5 * time.Second
	remoteTimeout  = 20 * time.Second
	checkTimeout   = 2 * time.Minute
)

// Host is what the checks take from the machine; every nil field is the real one.
type Host struct {
	// GOOS is the operating system.
	GOOS     string
	LookPath func(string) (string, error)
	// Output runs a program and returns its standard output.
	Output func(ctx context.Context, name string, args ...string) ([]byte, error)
	// UID is the user ID, 0 for root.
	UID  func() int
	CPUs func() int
	// Memory is the memory of the machine in bytes.
	Memory func() (uint64, error)
	// Free is the free space in bytes of the file system of dir.
	Free func(dir string) (uint64, error)
	// Writable reports whether this user may write at path, without writing.
	Writable func(path string) error
	// UserManager reports whether limits can be enforced through the user manager of systemd.
	UserManager func() bool
	// Installed reports whether the system starts the service at login.
	Installed func(context.Context) (bool, error)
}

func (h Host) withDefaults() Host {
	if h.GOOS == "" {
		h.GOOS = runtime.GOOS
	}
	if h.LookPath == nil {
		h.LookPath = exec.LookPath
	}
	if h.Output == nil {
		h.Output = output
	}
	if h.UID == nil {
		h.UID = os.Getuid
	}
	if h.CPUs == nil {
		h.CPUs = runtime.NumCPU
	}
	if h.Memory == nil {
		h.Memory = totalMemory
	}
	if h.Free == nil {
		h.Free = freeBytes
	}
	if h.Writable == nil {
		h.Writable = writable
	}
	if h.UserManager == nil {
		h.UserManager = runs.UserManagerReachable
	}
	if h.Installed == nil {
		h.Installed = func(ctx context.Context) (bool, error) { return installed(ctx, h.Output) }
	}
	return h
}

func output(ctx context.Context, name string, args ...string) ([]byte, error) {
	ctx, cancel := context.WithTimeout(ctx, commandTimeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, name, args...)
	cmd.WaitDelay = time.Second
	return cmd.Output()
}

// Options configure New. The zero value checks this machine with English texts.
type Options struct {
	// DataDir is the data directory of qargus; empty means core.DataDir.
	DataDir string
	// Text returns the format of a message in the language of the surface; nil means English.
	Text func(MessageID) string
	Host Host
	// Repair runs the steps of the repairs; without it no finding carries one.
	Repair *provision.Runner
}

type checker struct {
	dir string
	// dirErr is why the data directory is unknown; the checks that need it report it.
	dirErr error
	text   func(MessageID) string
	host   Host
	repair *provision.Runner
	// newPath holds the programs a repair installed that this process does not find yet.
	newPath sync.Map
}

// New returns the registry of all checks, the one list the command line and the terminal interface run. It
// touches nothing until it runs.
func New(o Options) (*kit.Registry, error) {
	return newRegistry(o, func(ch kit.Check) kit.Check { return ch })
}

// newRegistry is New with every check passed through wrap.
func newRegistry(o Options, wrap func(kit.Check) kit.Check) (*kit.Registry, error) {
	c := &checker{dir: o.DataDir, text: o.Text, host: o.Host.withDefaults(), repair: o.Repair}
	if c.dir == "" {
		c.dir, c.dirErr = core.DataDir()
	}
	if c.text == nil {
		c.text = func(id MessageID) string { return english[id] }
	}
	reg := kit.New(kit.Options{})
	var errs []error
	for _, ch := range append(append(c.machineChecks(), c.serviceChecks()...), c.projectChecks()...) {
		if ch.Timeout == 0 {
			ch.Timeout = checkTimeout
		}
		errs = append(errs, reg.Register(wrap(ch)))
	}
	return reg, errors.Join(errs...)
}

func (c *checker) check(id string, area, title MessageID, run func(context.Context) ([]kit.Finding, error), requires ...string) kit.Check {
	return kit.Check{ID: id, Area: c.msg(area), Title: c.msg(title), Requires: requires, Run: run}
}

// open opens the database for reading.
func (c *checker) open(ctx context.Context) (*core.Store, error) {
	if c.dirErr != nil {
		return nil, c.dirErr
	}
	s, err := core.OpenStoreReadOnly(ctx, c.dir)
	if err == nil {
		s.UseGitTokens(vault.New(c.dir))
	}
	return s, err
}

// state calls run with the projects and the open database; without a database both are empty.
func (c *checker) state(ctx context.Context, run func(s *core.Store, projects []core.Project) ([]kit.Finding, error)) ([]kit.Finding, error) {
	s, err := c.open(ctx)
	if errors.Is(err, fs.ErrNotExist) {
		return run(nil, nil)
	}
	if err != nil {
		return nil, err
	}
	defer s.Close()
	projects, err := s.Projects(ctx)
	if err != nil {
		return nil, err
	}
	return run(s, projects)
}

// finding is a problem with its subject, cause and next step.
func finding(id string, severity kit.Severity, subject, cause, next string) kit.Finding {
	return kit.Finding{ID: id, Severity: severity, Subject: subject, Cause: cause, NextStep: next}
}

func ok(id, subject, cause string) kit.Finding {
	return kit.Finding{ID: id, Severity: kit.SeverityOK, Subject: subject, Cause: cause}
}

func unchecked(id, subject, reason string) kit.Finding {
	return kit.Finding{ID: id, Severity: kit.SeverityUnchecked, Subject: subject, Reason: reason}
}

// ids makes finding IDs of one check from names, which may hold any character.
type ids struct {
	check string
	seen  map[string]int
}

func newIDs(check string) *ids { return &ids{check, map[string]int{}} }

func (i *ids) id(names ...string) string {
	var b strings.Builder
	for _, r := range strings.ToLower(strings.Join(names, "-")) {
		switch {
		case r >= 'a' && r <= 'z', r >= '0' && r <= '9':
			b.WriteRune(r)
		case b.Len() > 0 && !strings.HasSuffix(b.String(), "-"):
			b.WriteByte('-')
		}
	}
	slug := strings.TrimSuffix(b.String(), "-")
	if slug == "" || slug[0] < 'a' {
		slug = "p" + slug
	}
	i.seen[slug]++
	if n := i.seen[slug]; n > 1 {
		slug += "-" + strconv.Itoa(n)
	}
	return i.check + "." + slug
}
