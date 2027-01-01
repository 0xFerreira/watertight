package cron

import (
	"context"
	"log/slog"
	"runtime/debug"
	"sync"
	"time"
)

// Every starts a run on each tick, even if the last one is still going, and on stop waits for those running.
func Every(ctx context.Context, interval time.Duration, run func(context.Context) error) {
	var running sync.WaitGroup
	defer running.Wait()
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			running.Go(func() { once(context.WithoutCancel(ctx), run) })
		}
	}
}

func once(ctx context.Context, run func(context.Context) error) {
	defer func() {
		if p := recover(); p != nil {
			slog.ErrorContext(ctx, "job panicked", "panic", p, "stack", string(debug.Stack()))
		}
	}()
	if err := run(ctx); err != nil {
		slog.ErrorContext(ctx, "job failed", "error", err)
	}
}
