package runs

import (
	"context"
	"net"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"

	"github.com/castrowithcee/qatlas-argus/internal/core"
)

// useRange limits the ports of the runs to n ports from a port that was free a moment ago, so no test binds a
// port of its own choosing, and returns that first port.
func useRange(t *testing.T, n int) int {
	t.Helper()
	l, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	first := l.Addr().(*net.TCPAddr).Port
	_ = l.Close()
	oldLow, oldHigh := portLow, portHigh
	portLow, portHigh = first, first+n-1
	t.Cleanup(func() { portLow, portHigh = oldLow, oldHigh })
	return first
}

// portProject adds a project that asks for n ports and returns its ID.
func portProject(t *testing.T, s *core.Store, n int) string {
	t.Helper()
	p, err := s.AddProject(context.Background(), t.TempDir(), "ports-"+strconv.Itoa(n)+filepath.Base(t.TempDir()))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.SetPorts(context.Background(), p.Name, n); err != nil {
		t.Fatal(err)
	}
	return p.ID
}

// addRun records a run in the state.
func addRun(t *testing.T, s *core.Store, id, project, state string) {
	t.Helper()
	if _, err := s.SQL().Exec(`INSERT INTO runs (id, project_id, recipe, runner, started_at, state, log_path)
		VALUES (?, ?, 'test', 'just', '2026-01-02T03:04:05Z', ?, '/x.log')`, id, project, state); err != nil {
		t.Fatal(err)
	}
}

func allocate(s *core.Store, id string) (ports []int, err error) {
	err = s.Write(context.Background(), func(tx core.Tx) (err error) {
		ports, err = allocatePorts(context.Background(), tx, id)
		return err
	})
	return ports, err
}

func TestRunGetsAsManyPortsAsTheProjectAsks(t *testing.T) {
	s := openStore(t)
	useRange(t, 30)
	for n, id := range map[int]string{0: "none", 3: "three"} {
		addRun(t, s, id, portProject(t, s, n), "running")
		ports, err := allocate(s, id)
		if err != nil || len(ports) != n {
			t.Fatalf("%d ports: got %v, err %v", n, ports, err)
		}
	}
	h := &Handle{s: s, run: Run{ID: "abc"}, ports: []int{4001, 4002}}
	if env := h.recipeEnv(); !slices.Contains(env, "QARGUS_PORT_1=4001") || !slices.Contains(env, "QARGUS_PORT_2=4002") {
		t.Fatalf("env %q", env)
	}
}

// TestPortsOfRunsFromDifferentProcessesDiffer lets stores on one database, as the processes of several agents
// are, allocate at the same time.
func TestPortsOfRunsFromDifferentProcessesDiffer(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "data")
	var stores []*core.Store
	for range 3 {
		s, err := core.OpenStoreAt(dir)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = s.Close() })
		stores = append(stores, s)
	}
	useRange(t, 60)
	project := portProject(t, stores[0], 4)
	for i := range stores {
		addRun(t, stores[0], "run"+strconv.Itoa(i), project, "running")
	}
	var mu sync.Mutex
	seen := map[int]int{}
	var wg sync.WaitGroup
	for i, s := range stores {
		wg.Add(1)
		go func() {
			defer wg.Done()
			ports, err := allocate(s, "run"+strconv.Itoa(i))
			if err != nil || len(ports) != 4 {
				t.Errorf("run %d: %v, %v", i, ports, err)
			}
			mu.Lock()
			defer mu.Unlock()
			for _, p := range ports {
				seen[p]++
			}
		}()
	}
	wg.Wait()
	for p, n := range seen {
		if n != 1 {
			t.Errorf("port %d went to %d runs", p, n)
		}
	}
	if len(seen) != 12 {
		t.Errorf("%d different ports, want 12", len(seen))
	}
}

func TestPortInUseIsSkipped(t *testing.T) {
	s := openStore(t)
	first := useRange(t, 6)
	l, err := net.Listen("tcp4", "127.0.0.1:"+strconv.Itoa(first))
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	project := portProject(t, s, 1)
	for i := range 20 { // the start of the search is random
		id := "run" + strconv.Itoa(i)
		addRun(t, s, id, project, "passed")
		if ports, err := allocate(s, id); err != nil || len(ports) != 1 || ports[0] == first {
			t.Fatalf("got %v, err %v; %d is in use", ports, err, first)
		}
	}
	portLow, portHigh = first, first
	addRun(t, s, "last", project, "running")
	if ports, err := allocate(s, "last"); err == nil {
		t.Fatalf("the only port is in use, got %v", ports)
	}
}

func TestPortsAreFreeAgainAfterTheEndAndAfterLost(t *testing.T) {
	s := openStore(t)
	useRange(t, 1)
	project := portProject(t, s, 1)
	addRun(t, s, "a", project, "running")
	if ports, err := allocate(s, "a"); err != nil || len(ports) != 1 {
		t.Fatalf("a: %v, %v", ports, err)
	}
	addRun(t, s, "b", project, "running")
	if ports, err := allocate(s, "b"); err == nil {
		t.Fatalf("the port of a running run was given again: %v", ports)
	}
	// The owner of a is gone, as no lock exists: it is lost and gives its port back.
	if err := MarkLost(context.Background(), s); err != nil {
		t.Fatal(err)
	}
	if r, err := getRun(context.Background(), s.SQL(), "a"); err != nil || r.State != Lost {
		t.Fatalf("a: %+v, %v", r, err)
	}
	ports, err := allocate(s, "b")
	if err != nil || len(ports) != 1 {
		t.Fatalf("after lost: %v, %v", ports, err)
	}
	if _, err := s.SQL().Exec(`UPDATE runs SET state = 'passed' WHERE id = 'b'`); err != nil {
		t.Fatal(err)
	}
	addRun(t, s, "c", project, "running")
	if got, err := allocate(s, "c"); err != nil || len(got) != 1 || got[0] != ports[0] {
		t.Fatalf("after the end: %v, %v", got, err)
	}
}

func TestRecipeGetsThePortVariables(t *testing.T) {
	s := openStore(t)
	project(t, s, "make", "Makefile", "show:\n\t@echo \"ports $$QARGUS_PORT_1 $$QARGUS_PORT_2 [$$QARGUS_PORT_3]\"\n")
	useRange(t, 30)
	t.Setenv("QARGUS_PORT_3", "outer")
	if _, err := s.SetPorts(context.Background(), "shop", 2); err != nil {
		t.Fatal(err)
	}
	r, out := runToEnd(t, s, "show")
	f := strings.Fields(out)
	if r.State != Passed || len(f) != 4 || f[0] != "ports" || f[1] == f[2] || f[3] != "[]" {
		t.Fatalf("%s, output %q", show(r), out)
	}
	for _, p := range f[1:3] {
		if n, err := strconv.Atoi(p); err != nil || n < portLow || n > portHigh {
			t.Fatalf("port %q outside %d to %d", p, portLow, portHigh)
		}
	}
	if _, err := s.SetPorts(context.Background(), "shop", 0); err != nil {
		t.Fatal(err)
	}
	if _, out := runToEnd(t, s, "show"); strings.TrimSpace(out) != "ports   []" {
		t.Fatalf("without the setting: %q", out)
	}
}
