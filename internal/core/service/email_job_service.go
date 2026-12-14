package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/dotuan0601/go-backend-template/internal/core/domain"
	"github.com/dotuan0601/go-backend-template/internal/core/port"
)

type emailJobService struct {
	jobRepository port.JobRepository
	emailSender   port.EmailSender
}

var _ port.EmailJobUseCase = (*emailJobService)(nil)

func NewEmailJobService(
	jobRepository port.JobRepository,
	emailSender port.EmailSender,
) port.EmailJobUseCase {

	return &emailJobService{
		jobRepository: jobRepository,
		emailSender:   emailSender,
	}
}

// ProcessPending claims pending jobs, sends the emails and records the
// outcome of each job. It keeps going when a single job fails and returns
// every error it met, joined.
func (s *emailJobService) ProcessPending(
	ctx context.Context,
	workerID string,
	limit int,
) error {

	jobs, err := s.jobRepository.ClaimJobs(ctx, workerID, limit)
	if err != nil {
		return fmt.Errorf("claim jobs: %w", err)
	}

	var errs []error

	for _, job := range jobs {

		if sendErr := s.send(ctx, job); sendErr != nil {

			errs = append(errs, fmt.Errorf("job %d: %w", job.ID, sendErr))

			if err := s.jobRepository.MarkFailed(ctx, job.ID, sendErr); err != nil {
				errs = append(errs, fmt.Errorf("job %d: mark failed: %w", job.ID, err))
			}

			continue
		}

		if err := s.jobRepository.MarkSent(ctx, job.ID); err != nil {
			errs = append(errs, fmt.Errorf("job %d: mark sent: %w", job.ID, err))
		}
	}

	return errors.Join(errs...)
}

func (s *emailJobService) send(
	ctx context.Context,
	job *domain.Job,
) error {

	if job.Type != domain.JobTypeSendEmail {
		return fmt.Errorf("unsupported job type %q", job.Type)
	}

	var payload domain.SendEmailPayload

	if err := json.Unmarshal([]byte(job.Payload), &payload); err != nil {
		return fmt.Errorf("decode payload: %w", err)
	}

	return s.emailSender.SendWelcome(ctx, payload.UserID)
}
