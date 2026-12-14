package port

import (
	"context"

	"github.com/dotuan0601/go-backend-template/internal/core/domain"
)

// ===== Driving (inbound) port =====

// EmailJobUseCase is called by a driving adapter (the background worker)
// to process pending email jobs.
type EmailJobUseCase interface {
	ProcessPending(ctx context.Context, workerID string, limit int) error
}

// ===== Driven (outbound) ports =====

type JobRepository interface {
	Create(ctx context.Context, job *domain.Job) error

	// ClaimJobs atomically locks up to limit pending jobs for workerID and
	// moves them to PROCESSING.
	ClaimJobs(ctx context.Context, workerID string, limit int) ([]*domain.Job, error)

	MarkSent(ctx context.Context, id int64) error
	MarkFailed(ctx context.Context, id int64, cause error) error
}

type EmailSender interface {
	SendWelcome(ctx context.Context, userID int64) error
}
