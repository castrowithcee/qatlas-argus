package runs

import (
	"context"
	"time"

	"github.com/castrowithcee/qatlas-argus/internal/core"
)

// makeRunDirs creates the directories a run owns or uses: its temporary directory, the folder of its
// files and the cache of its project.
func (h *Handle) makeRunDirs() error {
	if err := h.makeTmp(); err != nil {
		return err
	}
	if err := h.s.MakeRunFiles(h.run.ID); err != nil {
		return err
	}
	return core.MakeCache(context.Background(), h.s, h.run.ProjectID, time.Now())
}
