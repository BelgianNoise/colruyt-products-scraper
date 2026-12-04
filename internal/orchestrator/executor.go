package orchestrator

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strconv"
	"sync"
	"time"

	"github.com/BelgianNoise/colruyt-products-scraper/internal/database"
	"github.com/BelgianNoise/colruyt-products-scraper/internal/models"
)

type Job struct {
	ScheduleID *int64 // nil for a manual start
	PlaceID    string
	Mode       models.Mode
	Trigger    models.Trigger
}

type Executor struct {
	db       *database.OrchestratorDB
	binary   string
	parallel int
	timeout  time.Duration

	wg sync.WaitGroup

	mu      sync.Mutex
	ready   *sync.Cond     // signalled when a job is queued or the executor stops
	pending []Job          // queued jobs, oldest first
	stopped bool           // no new jobs are taken once set
	active  map[int64]bool // schedules with an execution queued or running
}

func NewExecutor(db *database.OrchestratorDB, binary string, parallel int, timeout time.Duration) *Executor {
	e := &Executor{
		db:       db,
		binary:   binary,
		parallel: parallel,
		timeout:  timeout,
		active:   map[int64]bool{},
	}
	e.ready = sync.NewCond(&e.mu)
	return e
}

func (e *Executor) Start(ctx context.Context) {
	// Stop the executor when ctx is done. This will unblock workers waiting for a job.
	go func() {
		<-ctx.Done()
		e.mu.Lock()
		e.stopped = true
		e.mu.Unlock()
		e.ready.Broadcast()
	}()
	for i := 0; i < e.parallel; i++ {
		e.wg.Add(1)
		go func() {
			defer e.wg.Done()
			for {
				job, ok := e.next()
				if !ok {
					return
				}
				e.run(ctx, job)
				e.release(job)
			}
		}()
	}
}

func (e *Executor) next() (Job, bool) {
	e.mu.Lock()
	defer e.mu.Unlock()
	for len(e.pending) == 0 && !e.stopped {
		e.ready.Wait()
	}
	if e.stopped {
		return Job{}, false
	}
	job := e.pending[0]
	e.pending = e.pending[1:]
	return job, true
}

func (e *Executor) Wait() { e.wg.Wait() }

func (e *Executor) Enqueue(job Job) {
	e.mu.Lock()
	if job.ScheduleID != nil {
		e.active[*job.ScheduleID] = true
	}
	e.pending = append(e.pending, job)
	e.mu.Unlock()
	e.ready.Signal()
}

func (e *Executor) Busy(scheduleID int64) bool {
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.active[scheduleID]
}

func (e *Executor) release(job Job) {
	if job.ScheduleID != nil {
		e.mu.Lock()
		delete(e.active, *job.ScheduleID)
		e.mu.Unlock()
	}
}

func (e *Executor) run(ctx context.Context, job Job) {
	execution, err := e.db.CreateExecution(ctx, job.ScheduleID, job.PlaceID, job.Mode, job.Trigger)
	if err != nil {
		fmt.Printf("[executor] %v\n", err)
		return
	}
	id := execution.ID
	fmt.Printf("[executor] execution %d started (%s, %s)\n", id, job.PlaceID, job.Mode)

	runCtx, cancel := context.WithTimeout(ctx, e.timeout)
	defer cancel()
	cmd := exec.CommandContext(runCtx, e.binary, "execute", "-execution-id", strconv.FormatInt(id, 10))
	out := &prefixWriter{prefix: fmt.Sprintf("[execution %d] ", id)}
	cmd.Stdout = out
	cmd.Stderr = out
	cmd.WaitDelay = 10 * time.Second // after a kill, don't wait forever for output
	err = cmd.Run()
	out.Flush()

	var reason string
	switch {
	case errors.Is(runCtx.Err(), context.DeadlineExceeded):
		reason = fmt.Sprintf("timed out after %s", e.timeout)
	case ctx.Err() != nil:
		reason = "orchestrator stopped"
	case err != nil:
		reason = fmt.Sprintf("process failed: %v", err)
	}
	if reason == "" {
		fmt.Printf("[executor] execution %d finished\n", id)
		return
	}
	fmt.Printf("[executor] execution %d: %s\n", id, reason)
	cleanupCtx, cleanupCancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cleanupCancel()
	if err := e.db.FailIfRunning(cleanupCtx, id, reason); err != nil {
		fmt.Printf("[executor] %v\n", err)
	}
}

type prefixWriter struct {
	prefix string
	mu     sync.Mutex
	buf    []byte
}

var stdoutMu sync.Mutex

func (w *prefixWriter) Write(p []byte) (int, error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.buf = append(w.buf, p...)
	for {
		i := bytes.IndexByte(w.buf, '\n')
		if i < 0 {
			break
		}
		w.writeLine(w.buf[:i+1])
		w.buf = w.buf[i+1:]
	}
	return len(p), nil
}

func (w *prefixWriter) Flush() {
	w.mu.Lock()
	defer w.mu.Unlock()
	if len(w.buf) > 0 {
		w.writeLine(append(w.buf, '\n'))
		w.buf = nil
	}
}

func (w *prefixWriter) writeLine(line []byte) {
	stdoutMu.Lock()
	defer stdoutMu.Unlock()
	os.Stdout.WriteString(w.prefix)
	os.Stdout.Write(line)
}
