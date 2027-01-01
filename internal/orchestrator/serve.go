package orchestrator

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/BelgianNoise/colruyt-products-scraper/internal/database"
)

type Config struct {
	ListenAddr       string        // HTTP address, e.g. ":8080"
	MaxParallel      int           // executions running at the same time
	ExecutionTimeout time.Duration // an execution is killed after this
	Binary           string        // path of this binary, started for each execution
	ImageJobEnabled  bool
	ImageJobCron     string // 5-field cron expression, in Belgian time
}

func Serve(ctx context.Context, db *database.OrchestratorDB, cfg Config) error {
	// Nothing can still be running when we start: executions left "running"
	// were interrupted by a stop or crash of the previous orchestrator.
	// Queued executions stay queued and are picked up by the executor.
	n, err := db.FailAllRunning(ctx, "interrupted: orchestrator restarted")
	if err != nil {
		return err
	}
	if n > 0 {
		fmt.Printf("[orchestrator] marked %d interrupted execution(s) as failed\n", n)
	}

	if cfg.ImageJobEnabled {
		stop, err := startImageJob(ctx, db, cfg.ImageJobCron)
		if err != nil {
			return err
		}
		defer stop()
	}

	executor := NewExecutor(db, cfg.Binary, cfg.MaxParallel, cfg.ExecutionTimeout)
	executor.Start(ctx)
	scheduler := NewScheduler(db)
	go scheduler.Run(ctx)

	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		if err := db.Ping(r.Context()); err != nil {
			http.Error(w, "database unavailable", http.StatusServiceUnavailable)
			return
		}
		fmt.Fprintln(w, "ok")
	})
	server := &http.Server{Addr: cfg.ListenAddr, Handler: mux, ReadHeaderTimeout: 10 * time.Second}

	serverErr := make(chan error, 1)
	go func() {
		fmt.Printf("[orchestrator] listening on %s (max %d parallel executions, timeout %s)\n",
			cfg.ListenAddr, cfg.MaxParallel, cfg.ExecutionTimeout)
		if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			serverErr <- err
		}
	}()

	select {
	case <-ctx.Done():
	case err := <-serverErr:
		return fmt.Errorf("http server: %w", err)
	}

	fmt.Println("[orchestrator] shutting down")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	_ = server.Shutdown(shutdownCtx)
	executor.Wait()
	fmt.Println("[orchestrator] stopped")
	return nil
}
