package runs

import "time"

// Cancel ends the process tree of the run: on Linux and macOS SIGTERM to its process group and SIGKILL after the
// grace period, on Windows the end of its job object. It returns at once; Wait reports the end.
func (h *Handle) Cancel() { h.CancelWith("") }

// CancelWith is Cancel that records reason, such as ReasonServiceStopped, with the cancelled run.
func (h *Handle) CancelWith(reason string) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.exited || h.cancelling {
		return
	}
	h.cancelling, h.reason = true, reason
	if !h.launched && h.abort != nil {
		close(h.abort)
		return
	}
	go h.stop()
}

func (h *Handle) stop() {
	defer close(h.stopped)
	_ = h.tree.terminate()
	end := time.Now().Add(grace)
	for h.tree.alive() && time.Now().Before(end) {
		time.Sleep(20 * time.Millisecond)
	}
	if h.tree.alive() {
		_ = h.tree.kill()
	}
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
