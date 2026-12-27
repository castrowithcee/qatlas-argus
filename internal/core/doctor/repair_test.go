package doctor

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"

	kit "github.com/castrowithcee/qatlas-kit/doctor"

	"github.com/castrowithcee/qatlas-argus/internal/core/provision"
)

// noted notes the commands of the repairs and runs none; done is told each one that changes something.
type noted struct {
	did  []string
	fail error
	done func(line string)
}

func (n *noted) runner() *provision.Runner {
	return &provision.Runner{
		Query: func(context.Context, []string) ([]byte, error) { return nil, nil },
		Change: func(_ context.Context, argv []string) error {
			line := strings.Join(argv, " ")
			n.did = append(n.did, line)
			if n.fail == nil && n.done != nil {
				n.done(line)
			}
			return n.fail
		},
	}
}

// repairing is the registry of h with the repairs of n, and its first report.
func repairing(t *testing.T, dir string, h Host, n *noted) (*kit.Registry, kit.Report) {
	t.Helper()
	reg, err := New(Options{DataDir: dir, Host: h, Repair: n.runner()})
	if err != nil {
		t.Fatal(err)
	}
	return reg, rerun(t, reg)
}

func rerun(t *testing.T, reg *kit.Registry) kit.Report {
	t.Helper()
	r, err := reg.Run(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	return r
}

func repairOf(t *testing.T, r kit.Report, id string) *kit.Repair {
	t.Helper()
	f, found := r.Find(id)
	if !found || f.Repair == nil {
		t.Fatalf("%s has no repair: %+v", id, f)
	}
	if f.Repair.Harmless || f.Repair.NeedsRoot {
		t.Fatalf("%s: the repair asks nobody or wants qargus to run as root: %+v", id, f.Repair)
	}
	return f.Repair
}

// twoProjects are two projects with a justfile; no program but those of f.missing is there.
func twoProjects(t *testing.T) string {
	t.Helper()
	home(t)
	data := t.TempDir()
	for _, name := range []string{"one", "two"} {
		s, _ := project(t, data, name, map[string]string{"justfile": "x:\n"})
		s.Close()
	}
	return data
}

func TestAMissingRunnerIsInstalledOnce(t *testing.T) {
	data := twoProjects(t)
	f := &fakeHost{missing: []string{"just", "make"}}
	n := &noted{done: func(line string) {
		if strings.HasSuffix(line, "install -y just") {
			f.missing = []string{"make"}
		}
	}}
	reg, r := repairing(t, data, f.host("linux"), n)
	if len(n.did) != 0 {
		t.Fatalf("the checks ran %v", n.did)
	}
	// No project needs make.
	if m, _ := r.Find("make"); m.Repair != nil {
		t.Errorf("a runner that no project needs has a repair: %+v", m.Repair)
	}
	steps := []string{"sudo -n apt-get update", "sudo -n apt-get install -y just"}
	for _, id := range []string{"just.one", "just.two"} {
		rep := repairOf(t, r, id)
		if !slices.Equal(rep.Display, steps) {
			t.Errorf("%s: plan %q, want %q", id, rep.Display, steps)
		}
		if err := rep.Run(context.Background()); err != nil {
			t.Fatal(err)
		}
	}
	if !slices.Equal(n.did, steps) {
		t.Errorf("ran %q, want the plan once", n.did)
	}
	want(t, rerun(t, reg), map[string]kit.Severity{"just": kit.SeverityOK})
}

func TestAFailedRepairNamesTheCommand(t *testing.T) {
	home(t)
	n := &noted{fail: errors.New("a password is required")}
	_, r := repairing(t, t.TempDir(), (&fakeHost{missing: []string{"git"}}).host("linux"), n)
	err := repairOf(t, r, "git").Run(context.Background())
	if err == nil || !strings.Contains(err.Error(), "`sudo apt-get update && sudo apt-get install -y git`") || len(n.did) != 1 {
		t.Fatalf("error %v, ran %v", err, n.did)
	}
}

func TestWithoutAPackageManagerTheFindingNamesTheWayByHand(t *testing.T) {
	data := twoProjects(t)
	for goos, manager := range map[string]string{"linux": "apt-get", "darwin": "brew", "windows": "winget"} {
		h := (&fakeHost{missing: []string{"just", manager, "dnf"}}).host(goos)
		_, r := repairing(t, data, h, &noted{})
		f, _ := r.Find("just.one")
		if f.Repair != nil || !strings.Contains(f.NextStep, "https://just.systems/") || strings.Contains(f.NextStep, "qargus doctor") {
			t.Errorf("%s: %+v", goos, f)
		}
	}
}

// Windows hands a new search path only to new terminals.
func TestAProgramThatThisProcessDoesNotFindYetIsNoFailure(t *testing.T) {
	data := twoProjects(t)
	n := &noted{}
	reg, r := repairing(t, data, (&fakeHost{missing: []string{"just"}}).host("windows"), n)
	if err := repairOf(t, r, "just.one").Run(context.Background()); err != nil || len(n.did) != 1 {
		t.Fatalf("error %v, ran %v", err, n.did)
	}
	f, _ := rerun(t, reg).Find("just")
	if f.Severity != kit.SeverityInfo || !strings.Contains(f.NextStep, "new terminal") {
		t.Fatalf("finding %+v", f)
	}
}

func TestLingerHasARepairOnlyWithAService(t *testing.T) {
	home(t)
	for _, installed := range []bool{false, true} {
		h := (&fakeHost{}).host("linux")
		h.Installed = func(context.Context) (bool, error) { return installed, nil }
		h.Output = func(context.Context, string, ...string) ([]byte, error) { return []byte("Linger=no\n"), nil }
		_, r := repairing(t, t.TempDir(), h, &noted{})
		if !installed {
			if f, _ := r.Find("linger"); f.Repair != nil {
				t.Errorf("a repair without a service: %+v", f.Repair)
			}
			continue
		}
		steps := repairOf(t, r, "linger").Display
		if len(steps) != 2 || steps[0] != "loginctl --no-ask-password enable-linger 1000" ||
			!strings.HasSuffix(steps[1], ": sudo -n loginctl enable-linger 1000") {
			t.Errorf("plan %q", steps)
		}
	}
}

// The background check of the overview, the update, the service and the interface asks nobody.
func TestProblemsNeverRepair(t *testing.T) {
	data := twoProjects(t)
	h := (&fakeHost{missing: []string{"git", "just"}}).host("linux")
	h.Installed = func(context.Context) (bool, error) { return true, nil }
	h.Output = func(context.Context, string, ...string) ([]byte, error) { return []byte("Linger=no\n"), nil }
	n := &noted{}
	got, err := Problems(context.Background(), Options{DataDir: data, Host: h, Repair: n.runner()})
	if err != nil {
		t.Fatal(err)
	}
	var ids []string
	for _, p := range got {
		ids = append(ids, p.ID)
		if p.Repair != nil {
			t.Errorf("%s carries a repair", p.ID)
		}
	}
	if !slices.Equal(ids, []string{"git", "just.one", "just.two", "linger"}) || len(n.did) != 0 {
		t.Errorf("problems %v, ran %v", ids, n.did)
	}
}
