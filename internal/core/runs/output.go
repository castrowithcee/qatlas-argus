package runs

import (
	"crypto/rand"
	"io"
	"os"
	"os/exec"
	"sync"
	"sync/atomic"
	"time"

	"github.com/castrowithcee/qatlas-argus/internal/core/mask"
)

// runLog is the log of a run. Without values of the vault the processes of the run write to the file themselves;
// with values their output passes through a pipe, so that no value reaches the file.
type runLog struct {
	file *os.File // nil drops everything
	// mask is set again when a waiting run gets its values, while the status command may write.
	mask atomic.Pointer[mask.Mask]
}

// Write writes a whole message of qargus itself, with every value replaced.
func (l *runLog) Write(p []byte) (int, error) {
	if l.file == nil {
		return len(p), nil
	}
	m := l.mask.Load()
	if m == nil {
		return l.file.Write(p)
	}
	_, err := io.WriteString(l.file, m.Apply(string(p)))
	return len(p), err
}

func (l *runLog) Close() error {
	if l.file == nil {
		return nil
	}
	return l.file.Close()
}

// connect makes the log the output of cmd, which the caller starts next. The caller ends the result once the process
// has ended or could not start.
func (l *runLog) connect(cmd *exec.Cmd) (*outputPipe, error) {
	if l.file == nil {
		return nil, nil
	}
	m := l.mask.Load()
	if m == nil {
		cmd.Stdout, cmd.Stderr = l.file, l.file
		return nil, nil
	}
	r, w, err := os.Pipe()
	if err != nil {
		return nil, err
	}
	// A file and not a writer, for which Wait would wait until no process holds the pipe any more.
	cmd.Stdout, cmd.Stderr = w, w
	o := &outputPipe{r: r, w: w, to: m.Writer(l.file), arrived: make(chan struct{}), drained: make(chan struct{})}
	go o.pump()
	return o, nil
}

// outputPipe passes the output of a process tree on to the log with every value replaced. A nil outputPipe is that of
// processes that write to the log themselves.
type outputPipe struct {
	r, w *os.File // w stays open here until settle
	once sync.Once

	mu    sync.Mutex
	to    *mask.Writer
	ended bool
	// arrived is closed when the token of settle has come through the pipe, drained when no process holds the pipe.
	arrived, drained chan struct{}
}

// pump reads the pipe until no process holds it, also after the end of the run, so that a process the recipe left
// behind neither blocks nor breaks on a write while qargus runs. What it writes then is dropped.
func (o *outputPipe) pump() {
	defer close(o.drained)
	defer o.r.Close()
	buf := make([]byte, 32<<10)
	for {
		n, err := o.r.Read(buf)
		o.mu.Lock()
		if !o.ended {
			// A log that cannot be written must not stop the run.
			_, _ = o.to.Write(buf[:n])
			if err != nil {
				_ = o.to.Flush()
			}
		}
		o.mu.Unlock()
		if err != nil {
			return
		}
	}
}

// drainWait is how long settle waits for the end of the pipe, which comes at once unless a process was left behind.
const drainWait = 100 * time.Millisecond

// settle returns once everything the ended process wrote is in the log. A process it left behind may hold the pipe
// open for good, so not the end of the pipe tells that but a random token sent after it. Then only the beginning of a
// possible value may still be kept back, until end.
func (o *outputPipe) settle() {
	if o == nil {
		return
	}
	o.once.Do(func() {
		token := make([]byte, 17) // the first byte stays 0, which hardly any output has
		_, _ = rand.Read(token[1:])
		o.mu.Lock()
		o.to.Notify(token, func() { close(o.arrived) })
		o.mu.Unlock()
		_, err := o.w.Write(token)
		_ = o.w.Close()
		if err == nil {
			select {
			case <-o.arrived:
			case <-o.drained:
			}
		}
		select {
		case <-o.drained:
		case <-time.After(drainWait):
		}
	})
}

// end settles the output and passes on what is still kept back. Nothing reaches the log afterwards.
func (o *outputPipe) end() {
	if o == nil {
		return
	}
	o.settle()
	o.mu.Lock()
	defer o.mu.Unlock()
	if !o.ended {
		_ = o.to.Flush()
		o.ended = true
	}
}
