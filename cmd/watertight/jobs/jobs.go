package jobs

import (
	"context"
	"time"

	"watertight/internal/cron"
	"watertight/internal/workflows"
)

// Run returns once ctx is done and the runs in progress have finished.
func Run(ctx context.Context, w *workflows.Service) {
	cron.Every(ctx, time.Second, w.Advance)
}
