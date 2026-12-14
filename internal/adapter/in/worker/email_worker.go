package worker

import (
	"context"
	"log/slog"
	"time"

	"github.com/dotuan0601/go-backend-template/internal/core/port"
)

const (
	pollInterval = 5 * time.Second
	batchSize    = 500
)

// EmailWorker is a driving adapter: a ticker that triggers the email job
// use case. It holds no business logic.
type EmailWorker struct {
	useCase  port.EmailJobUseCase
	workerID string
	log      *slog.Logger
}

func NewEmailWorker(
	useCase port.EmailJobUseCase,
	workerID string,
	log *slog.Logger,
) *EmailWorker {

	return &EmailWorker{
		useCase:  useCase,
		workerID: workerID,
		log:      log,
	}
}

// Start polls in a goroutine until ctx is cancelled.
func (w *EmailWorker) Start(
	ctx context.Context,
) {

	ticker := time.NewTicker(pollInterval)

	go func() {

		defer ticker.Stop()

		for {
			select {

			case <-ctx.Done():
				return

			case <-ticker.C:
				err := w.useCase.ProcessPending(ctx, w.workerID, batchSize)
				if err != nil {
					w.log.Error(
						"process email jobs failed",
						"worker_id", w.workerID,
						"error", err,
					)
				}
			}
		}
	}()
}
