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

// pollInterval is how often an idle worker checks the queue.
const pollInterval = 5 * time.Second

// Executor runs the executions queued in the database.
type Executor struct {
	db       *database.OrchestratorDB
	binary   string
	parallel int
	timeout  time.Duration

	wg sync.WaitGroup
}

func NewExecutor(db *database.OrchestratorDB, binary string, parallel int, timeout time.Duration) *Executor {
	return &Executor{
		db:       db,
		binary:   binary,
		parallel: parallel,
		timeout:  timeout,
	}
}

func (e *Executor) Start(ctx context.Context) {
	for i := 0; i < e.parallel; i++ {
		e.wg.Add(1)
		go func() {
			defer e.wg.Done()
			e.work(ctx)
		}()
	}
}

func (e *Executor) Wait() { e.wg.Wait() }

// work runs queued executions one by one until ctx is done.
func (e *Executor) work(ctx context.Context) {
	for ctx.Err() == nil {
		execution, err := e.db.ClaimExecution(ctx)
		if err == nil {
			e.run(ctx, execution)
			continue // there may be more in the queue
		}
		if !errors.Is(err, database.ErrNotFound) && ctx.Err() == nil {
			fmt.Printf("[executor] %v\n", err)
		}
		sleep(ctx, pollInterval)
	}
}

func sleep(ctx context.Context, d time.Duration) {
	select {
	case <-ctx.Done():
	case <-time.After(d):
	}
}

func (e *Executor) run(ctx context.Context, execution models.Execution) {
	id := execution.ID
	fmt.Printf("[executor] execution %d started (%s, %s)\n", id, execution.PlaceID, execution.Mode)

	runCtx, cancel := context.WithTimeout(ctx, e.timeout)
	defer cancel()
	cmd := exec.CommandContext(runCtx, e.binary, "execute", "-execution-id", strconv.FormatInt(id, 10))
	out := &prefixWriter{prefix: fmt.Sprintf("[execution %d] ", id)}
	cmd.Stdout = out
	cmd.Stderr = out
	cmd.WaitDelay = 10 * time.Second // after a kill, don't wait forever for output
	err := cmd.Run()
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
		reason = "finished without recording its result"
	} else {
		fmt.Printf("[executor] execution %d: %s\n", id, reason)
	}
	e.failIfRunning(ctx, id, reason)
}

// failIfRunning makes sure the execution is no longer marked running, because
// that would block its schedule. It retries until that worked or ctx is done;
// after a stop, the next start cleans up what is left.
func (e *Executor) failIfRunning(ctx context.Context, id int64, reason string) {
	for {
		cleanupCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		err := e.db.FailIfRunning(cleanupCtx, id, reason)
		cancel()
		if err == nil {
			return
		}
		fmt.Printf("[executor] %v\n", err)
		if ctx.Err() != nil {
			return
		}
		sleep(ctx, pollInterval)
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
