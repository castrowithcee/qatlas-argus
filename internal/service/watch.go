package service

import (
	"context"
	"hash/fnv"
	"os"
	"strconv"
	"sync/atomic"
	"time"

	"github.com/castrowithcee/qatlas-argus/internal/core"
	"github.com/castrowithcee/qatlas-argus/internal/core/runs"
)

// watchTickEnv is for tests only: the milliseconds between two queries of every watched project, in place of
// the interval of the project, which has a lower limit tests cannot wait for.
const watchTickEnv = "QARGUS_TEST_WATCH_INTERVAL"

// pollTimeout ends a query of one project that hangs, so that it holds up no other project.
const pollTimeout = 2 * time.Minute

type watchState struct {
	last time.Time
	busy atomic.Bool
}

func testInterval() time.Duration {
	ms, err := strconv.Atoi(os.Getenv(watchTickEnv))
	if err != nil || ms < 1 {
		return 0
	}
	return time.Duration(ms) * time.Millisecond
}

// watchLoop looks at the projects every second, reading them again each time so that changed settings count
// at once, and queries each watched project in its own goroutine when its interval has passed. The first query
// of a project comes after an offset that depends on its name, so the queries spread over the interval.
func (sv *server) watchLoop(ctx context.Context) {
	defer sv.watching.Done()
	test := testInterval()
	tick := time.Second
	if test > 0 {
		tick = max(test/2, 5*time.Millisecond)
	}
	t := time.NewTicker(tick)
	defer t.Stop()
	states := map[string]*watchState{}
	for {
		if sv.isDraining() {
			return
		}
		sv.watchOnce(ctx, states, test)
		select {
		case <-sv.drained:
			return
		case <-ctx.Done():
			return
		case <-t.C:
		}
	}
}

func (sv *server) watchOnce(ctx context.Context, states map[string]*watchState, test time.Duration) {
	all, err := sv.store.Projects(ctx)
	if err != nil {
		return
	}
	now := time.Now()
	watched := map[string]bool{}
	for _, p := range all {
		if !p.Watch.On() {
			continue
		}
		watched[p.Name] = true
		iv := test
		if iv == 0 {
			iv = time.Duration(p.Watch.Interval) * time.Second
			if p.Watch.Interval <= 0 {
				iv = core.DefaultWatchInterval * time.Second
			}
		}
		st := states[p.Name]
		if st == nil {
			h := fnv.New32a()
			_, _ = h.Write([]byte(p.Name))
			st = &watchState{last: now.Add(time.Duration(h.Sum32()) % iv).Add(-iv)}
			states[p.Name] = st
		}
		if st.busy.Load() || now.Sub(st.last) < iv {
			continue
		}
		st.busy.Store(true)
		st.last = now
		sv.watching.Add(1)
		go func() {
			defer sv.watching.Done()
			defer st.busy.Store(false)
			sv.pollProject(ctx, p.Name)
		}()
	}
	for name := range states {
		if !watched[name] {
			delete(states, name)
		}
	}
}

// pollProject queries the remote of one project and takes the runs it starts. A failing remote is stored as
// the message of the project by the core.
func (sv *server) pollProject(ctx context.Context, name string) {
	ctx, cancel := context.WithTimeout(ctx, pollTimeout)
	defer cancel()
	started, _ := runs.Poll(ctx, sv.store, name)
	for _, h := range started {
		sv.adopt(h)
	}
}
