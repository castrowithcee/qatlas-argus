package runs

import (
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"time"

	"github.com/castrowithcee/qatlas-argus/internal/core"
	"github.com/castrowithcee/qatlas-argus/internal/core/vault"
)

// cleanupTimeout is how long the cleanup recipe of a project may run before its process tree is ended; tests
// shorten it.
var cleanupTimeout = 5 * time.Minute

// endTree ends the process tree: the polite signal (on Windows the end of the job object), and after the grace
// period the kill.
func endTree(t *tree) {
	_ = t.terminate()
	end := time.Now().Add(grace)
	for t.alive() && time.Now().Before(end) {
		time.Sleep(20 * time.Millisecond)
	}
	if t.alive() {
		_ = t.kill()
	}
}

// runCleanup runs the recipe name of the project in dir with env, under lim, in a process tree of its own that
// is ended after cleanupTimeout or when ctx ends. Its output goes to log, which hides the values of the vault in env.
// The recipe is looked up in dir, so it is one the project has there.
func runCleanup(ctx context.Context, p core.Project, name, dir string, env []string, lim Limits, log *runLog) error {
	q := p
	q.Path = dir
	rec, err := findRecipe(ctx, q, name)
	if err != nil {
		return err
	}
	argv, err := recipeArgv(rec, nil)
	if err != nil {
		return err
	}
	argv, _ = limitArgv(argv, lim)
	cmd := exec.Command(argv[0], argv[1:]...)
	cmd.Dir, cmd.Env = dir, env
	out, err := log.connect(cmd)
	if err != nil {
		return err
	}
	defer out.end()
	t, err := startTree(cmd, lim)
	if err != nil {
		return err
	}
	defer t.close()
	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()
	timer := time.NewTimer(cleanupTimeout)
	defer timer.Stop()
	select {
	case err = <-done:
		return err
	case <-timer.C:
		err = fmt.Errorf("it ran longer than the time limit of %v", cleanupTimeout)
	case <-ctx.Done():
		err = ctx.Err()
	}
	endTree(t)
	<-done
	return err
}

// projectOf returns the project with the ID.
func projectOf(ctx context.Context, s *core.Store, id string) (core.Project, bool) {
	ps, err := s.Projects(ctx)
	if err != nil {
		return core.Project{}, false
	}
	for _, p := range ps {
		if p.ID == id {
			return p, true
		}
	}
	return core.Project{}, false
}

// setNoticeIfNone records the notice of a run unless it has one; the first notice stays.
func setNoticeIfNone(s *core.Store, id, code string) {
	_, _ = s.SQL().Exec(`UPDATE runs SET notice = ? WHERE id = ? AND COALESCE(notice, '') = ''`, code, id)
}

// cleanup runs the cleanup recipe of the project, if it has one, after the process of the run has ended and
// before the run is recorded, so the run keeps its place, its ports and its checkout meanwhile. It never changes
// the state or the exit code of the run: a failure is a notice and a line in the log.
func (h *Handle) cleanup() {
	ctx := context.Background()
	p, ok := projectOf(ctx, h.s, h.run.ProjectID)
	if !ok || p.CleanupRecipe == "" {
		return
	}
	lim := Limits{CPUPercent: h.budget.CPUPercent, MemoryMB: h.budget.MemoryMB}
	if err := runCleanup(ctx, p, p.CleanupRecipe, h.dir, h.recipeEnv(), lim, h.log); err != nil {
		_, _ = fmt.Fprintf(h.log, "qargus: the cleanup recipe %s failed: %v\n", p.CleanupRecipe, err)
		setNoticeIfNone(h.s, h.run.ID, NoticeCleanupFailed)
		h.mu.Lock()
		h.run.Notice = NoticeCleanupFailed
		h.mu.Unlock()
	}
}

// cleanupPending is the cleanup recipe still to run for the lost run; empty for none.
func cleanupPending(ctx context.Context, s *core.Store, id string) string {
	var name string
	_ = s.SQL().QueryRowContext(ctx, `SELECT cleanup_pending FROM runs WHERE id = ?`, id).Scan(&name)
	return name
}

// CleanupLost runs the cleanup that was noted for the lost runs of the project, or of every project if the ID is
// empty, once each, and then removes their checkouts and temporary directories. Another process that calls it
// at the same time takes some of them, never the same one. It is called where a run starts and where the service
// starts; commands that only read never call it, as they mark runs lost but do not run recipes.
func CleanupLost(ctx context.Context, s *core.Store, projectID string) {
	rows, err := s.SQL().QueryContext(ctx, `SELECT id FROM runs WHERE state = 'lost' AND cleanup_pending <> ''
		AND (? = '' OR project_id = ?) ORDER BY rowid`, projectID, projectID)
	if err != nil {
		return
	}
	var ids []string
	for rows.Next() {
		var id string
		if rows.Scan(&id) == nil {
			ids = append(ids, id)
		}
	}
	_ = rows.Close()
	for _, id := range ids {
		cleanupLostRun(ctx, s, id)
	}
}

func cleanupLostRun(ctx context.Context, s *core.Store, id string) {
	name := cleanupPending(ctx, s, id)
	r, err := getRun(ctx, s.SQL(), id)
	if err != nil {
		return
	}
	p, known := projectOf(ctx, s, r.ProjectID)
	var values []vault.Value
	if known {
		// A cleanup that cannot get its values stays noted, for one of the next calls.
		if values, err = projectValues(ctx, s, p.ID, p.Name); err != nil {
			return
		}
	}
	// The change that clears the note is the claim: only the process whose change matched runs the recipe.
	res, err := s.SQL().ExecContext(ctx, `UPDATE runs SET cleanup_pending = '' WHERE id = ? AND cleanup_pending <> ''`, id)
	if err != nil || name == "" {
		return
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return
	}
	// The log is opened without O_APPEND, as for a run: the shells of just and make on Windows cannot write to a
	// handle that only appends.
	log := &runLog{}
	log.mask.Store(maskOf(values))
	if f, err := os.OpenFile(r.Log, os.O_WRONLY|os.O_CREATE, 0o600); err == nil {
		_, _ = f.Seek(0, io.SeekEnd)
		log.file = f
	}
	defer log.Close()
	env := withValues(runEnv(s, r, savedPorts(ctx, s, id)), values)
	say := func(format string, a ...any) { _, _ = fmt.Fprintf(log, "qargus: "+format+"\n", a...) }
	fail := func(format string, a ...any) {
		say(format, a...)
		setNoticeIfNone(s, id, NoticeCleanupFailed)
	}
	say("the run was lost; its cleanup recipe %s runs now", name)
	if !known {
		fail("the project of the run was removed, so its cleanup recipe does not run")
	} else if dir, err := cleanupDir(s, p, r, say); err != nil {
		fail("the cleanup recipe %s did not run: %v", name, err)
	} else if err := runCleanup(ctx, p, name, dir, env, budgetLimits(ctx, s), log); err != nil {
		fail("the cleanup recipe %s failed: %v", name, err)
	}
	settleFiles(ctx, s, id, log)
	_ = removeTmp(s, id)
	if _, err := os.Stat(s.WorkDir(id)); err == nil {
		_ = s.RemoveCheckout(context.Background(), r.ProjectID, s.WorkDir(id))
	}
}

// cleanupDir is where the cleanup of a lost run runs: the checkout of a run on a commit, else, and when the
// checkout is gone, the project directory.
func cleanupDir(s *core.Store, p core.Project, r Run, say func(string, ...any)) (string, error) {
	if r.Commit != "" {
		if _, err := os.Stat(s.WorkDir(r.ID)); err == nil {
			return s.WorkDir(r.ID), nil
		}
		say("the checkout of the run is gone, so the cleanup recipe runs in the project directory")
	}
	if !p.Overview().Exists {
		return "", fmt.Errorf("the directory %q of the project is missing", p.Path)
	}
	return p.Path, nil
}

// savedPorts are the ports the run had; they may belong to another run by now.
func savedPorts(ctx context.Context, s *core.Store, id string) []int {
	var list *string
	_ = s.SQL().QueryRowContext(ctx, `SELECT ports FROM runs WHERE id = ?`, id).Scan(&list)
	var ports []int
	if list != nil {
		for _, f := range strings.Split(*list, ",") {
			if p, err := strconv.Atoi(f); err == nil {
				ports = append(ports, p)
			}
		}
	}
	return ports
}

// budgetLimits are the limits of CPU and memory in force now, which the cleanup of a lost run keeps to as a run
// does.
func budgetLimits(ctx context.Context, s *core.Store) Limits {
	info, err := ReadBudget(ctx, s)
	if err != nil {
		return Limits{}
	}
	return Limits{CPUPercent: info.CPUPercent, MemoryMB: info.MemoryMB}
}
