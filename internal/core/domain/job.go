package domain

import "time"

type JobType string

const (
	JobTypeSendEmail JobType = "SEND_EMAIL"
)

type JobStatus string

const (
	JobStatusPending    JobStatus = "PENDING"
	JobStatusProcessing JobStatus = "PROCESSING"
	JobStatusSent       JobStatus = "SENT"
	JobStatusFailed     JobStatus = "FAILED"
)

// Job is a unit of asynchronous work (outbox pattern).
type Job struct {
	ID         int64
	Type       JobType
	Payload    string
	Status     JobStatus
	RetryCount int
	LockedBy   *string
	LockedAt   *time.Time
	FailedAt   *time.Time
	CreatedAt  time.Time
	UpdatedAt  time.Time
}

// SendEmailPayload is the payload of a JobTypeSendEmail job.
type SendEmailPayload struct {
	UserID int64 `json:"user_id"`
}
