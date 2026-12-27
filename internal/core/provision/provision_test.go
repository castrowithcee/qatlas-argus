package provision

import (
	"context"
	"errors"
	"fmt"
	"os"
	"slices"
	"strings"
	"testing"
)

// exit is the failure of a program with this exit code.
type exit int

func (e exit) Error() string { return fmt.Sprintf("exit status %d", int(e)) }
func (e exit) ExitCode() int { return int(e) }

// fake notes the commands and answers them from errs and outs; one it does not know from allowed is refused.
type fake struct {
	allowed []string
	errs    map[string]error
	outs    map[string]string
	ask     bool
	did     []string
}

func (f *fake) do(argv []string) ([]byte, error) {
	line := strings.Join(argv, " ")
	f.did = append(f.did, line)
	if !slices.Contains(f.allowed, line) {
		return nil, errors.New("refused by the test: " + line)
	}
	return []byte(f.outs[line]), f.errs[line]
}

func (f *fake) runner() Runner {
	return Runner{
		Query:  func(_ context.Context, argv []string) ([]byte, error) { return f.do(argv) },
		Change: func(_ context.Context, argv []string) error { _, err := f.do(argv); return err },
		Ask:    func() bool { return f.ask },
	}
}

// with is a machine that has only these programs.
func with(goos string, root bool, programs ...string) Machine {
	return Machine{GOOS: goos, Root: root, LookPath: func(name string) (string, error) {
		if slices.Contains(programs, name) {
			return name, nil
		}
		return "", errors.New("not found")
	}}
}

func TestStepsOfEachSystem(t *testing.T) {
	winget := "winget install --source winget --accept-source-agreements --accept-package-agreements --disable-interactivity --exact --id "
	for name, c := range map[string]struct {
		m       Machine
		ask     bool
		program string
		want    string // empty where only a person can
	}{
		"apt at a terminal":        {with("linux", false, "apt-get", "sudo"), true, "just", "sudo apt-get update|sudo apt-get install -y just"},
		"apt without a terminal":   {with("linux", false, "apt-get", "sudo"), false, "git", "sudo -n apt-get update|sudo -n apt-get install -y git"},
		"apt as root":              {with("linux", true, "apt-get"), true, "make", "apt-get update|apt-get install -y make"},
		"apt without sudo":         {with("linux", false, "apt-get"), true, "just", ""},
		"dnf":                      {with("linux", false, "dnf", "sudo"), true, "just", "sudo dnf install -y just"},
		"no known manager":         {with("linux", false, "pacman", "sudo"), true, "just", ""},
		"homebrew without sudo":    {with("darwin", false, "brew", "sudo"), true, "just", "brew install --formula just"},
		"homebrew as root":         {with("darwin", true, "brew"), true, "just", ""},
		"make is not in homebrew":  {with("darwin", false, "brew"), true, "make", ""},
		"macOS without homebrew":   {with("darwin", false), true, "just", ""},
		"winget git":               {with("windows", false, "winget"), true, "git", winget + "Git.Git"},
		"winget just":              {with("windows", false, "winget"), false, "just", winget + "Casey.Just"},
		"winget make":              {with("windows", false, "winget"), true, "make", winget + "ezwinports.make"},
		"Windows without a winget": {with("windows", false), true, "just", ""},
	} {
		t.Run(name, func(t *testing.T) {
			f := &fake{ask: c.ask}
			i, ok := NewInstall(c.m, f.runner(), c.program)
			if ok != (c.want != "") || len(f.did) != 0 {
				t.Fatalf("ok %v, ran %v", ok, f.did)
			}
			if !ok {
				return
			}
			var got []string
			for _, argv := range i.Steps {
				got = append(got, strings.Join(argv, " "))
			}
			if s := strings.Join(got, "|"); s != c.want {
				t.Fatalf("steps %q, want %q", s, c.want)
			}
		})
	}
}

func TestInstallRunsTheStepsItNamed(t *testing.T) {
	const update, show, install = "sudo -n apt-get update", "apt-cache show just", "sudo -n apt-get install -y just"
	const query, dnf = "dnf -q repoquery just", "sudo -n dnf install -y just"
	const winget = "winget install --source winget --accept-source-agreements --accept-package-agreements --disable-interactivity --exact --id Casey.Just"
	apt, fedora, windows := with("linux", false, "apt-get", "sudo"), with("linux", false, "dnf", "sudo"), with("windows", false, "winget")
	for name, c := range map[string]struct {
		m      Machine
		errs   map[string]error
		outs   map[string]string
		ran    []string
		byHand string
		err    error
	}{
		"apt":                      {m: apt, ran: []string{update, show, install}},
		"apt with a broken source": {m: apt, errs: map[string]error{update: exit(100)}, ran: []string{update, show, install}},
		"apt without the package":  {m: apt, errs: map[string]error{show: exit(100)}, ran: []string{update, show}, err: ErrNotCarried},
		"sudo refuses": {m: apt, errs: map[string]error{update: exit(1)}, ran: []string{update},
			byHand: "sudo apt-get update && sudo apt-get install -y just"},
		"apt fails": {m: apt, errs: map[string]error{install: exit(100)}, ran: []string{update, show, install},
			byHand: "sudo apt-get update && sudo apt-get install -y just"},
		"dnf":                     {m: fedora, outs: map[string]string{query: "just-0:1.40-1.x86_64\n"}, ran: []string{query, dnf}},
		"dnf without the package": {m: fedora, ran: []string{query}, err: ErrNotCarried},
		"dnf fails": {m: fedora, errs: map[string]error{query: exit(1), dnf: exit(1)}, ran: []string{query, dnf},
			byHand: "sudo dnf install -y just"},
		"winget":                     {m: windows, ran: []string{winget}},
		"winget without the package": {m: windows, errs: map[string]error{winget: exit(wingetNotFound)}, ran: []string{winget}, err: ErrNotCarried},
		"winget has it already":      {m: windows, errs: map[string]error{winget: exit(wingetNoNewVersion)}, ran: []string{winget}},
		"winget fails":               {m: windows, errs: map[string]error{winget: exit(1)}, ran: []string{winget}, byHand: winget},
	} {
		t.Run(name, func(t *testing.T) {
			f := &fake{allowed: []string{update, show, install, query, dnf, winget}, errs: c.errs, outs: c.outs}
			i, ok := NewInstall(c.m, f.runner(), "just")
			if !ok {
				t.Fatal("no plan")
			}
			err := i.Run(context.Background())
			if !slices.Equal(f.did, c.ran) {
				t.Errorf("ran %q, want %q", f.did, c.ran)
			}
			var failed *Failed
			switch {
			case c.byHand != "":
				if !errors.As(err, &failed) || failed.ByHand != c.byHand {
					t.Errorf("error %v, want one that names %q", err, c.byHand)
				}
			case !errors.Is(err, c.err) || c.err == nil && err != nil:
				t.Errorf("error %v, want %v", err, c.err)
			}
		})
	}
}

func TestTheZeroRunnerChangesNothing(t *testing.T) {
	i, ok := NewInstall(with("windows", false, "winget"), Runner{}, "just")
	if !ok {
		t.Fatal("no plan")
	}
	var failed *Failed
	if err := i.Run(context.Background()); !errors.As(err, &failed) {
		t.Fatalf("error %v", err)
	}
}

// The program is this test binary, which runs no test.
func TestLocalNamesTheReasonOfAFailure(t *testing.T) {
	r := Local(func() bool { return false })
	if err := r.Change(context.Background(), []string{os.Args[0], "-test.run=^$"}); err != nil {
		t.Fatal(err)
	}
	err := r.Change(context.Background(), []string{os.Args[0], "-test.run=("})
	if exitCode(err) <= 0 || !strings.Contains(err.Error(), "exit status") {
		t.Fatalf("error %v", err)
	}
	if got := lastLine([]byte("first\nsudo: a password\x1b[31m is required\r\n \n")); got != ": sudo: a password[31m is required" {
		t.Fatalf("last line %q", got)
	}
}
