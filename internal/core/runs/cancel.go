package runs

import "time"

// Cancel ends the process tree of the run: on Linux and macOS SIGTERM to its process group and SIGKILL after the
// grace period, on Windows the end of its job object. It returns at once; Wait reports the end.
func (h *Handle) Cancel() { h.CancelWith("") }

// CancelWith is Cancel that records reason, such as ReasonServiceStopped, with the cancelled run. Once the run has
// ended it cancels the repeat of it, also one that has not begun.
func (h *Handle) CancelWith(reason string) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.cancelLocked(reason)
}

func (h *Handle) cancelLocked(reason string) {
	if h.exited {
		h.repeat.cancel(reason)
		return
	}
	if h.cancelling {
		return
	}
	h.cancelling, h.reason = true, reason
	if !h.launched && h.abort != nil {
		close(h.abort)
		return
	}
	if h.tree != nil {
		go h.stop()
	}
}

// setTree notes the process tree the run has just started, and ends it if the run was cancelled meanwhile.
func (h *Handle) setTree(t *tree) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.tree = t
	if h.cancelling {
		go h.stop()
	}
}

func (h *Handle) stop() {
	defer close(h.stopped)
	endTree(h.tree)
}

// pollCancel cancels the run once another process asks for it.
func (h *Handle) pollCancel() {
	t := time.NewTicker(pollEvery)
	defer t.Stop()
	for {
		select {
		case <-h.done:
			return
		case <-t.C:
		}
		if asked, reason := h.cancelAsked(); asked {
			h.CancelWith(reason)
			return
		}
	}
}

// cancelAsked reports whether another process asked for the cancel of the run, and the reason it gave.
func (h *Handle) cancelAsked() (bool, string) {
	var asked int
	var reason string
	err := h.s.SQL().QueryRow(`SELECT cancel_requested, COALESCE(cancel_reason, '') FROM runs WHERE id = ?`,
		h.run.ID).Scan(&asked, &reason)
	return err == nil && asked == 1, reason
}
