package email

import (
	"context"
	"log/slog"

	"github.com/dotuan0601/go-backend-template/internal/core/port"
)

// LogSender is a stand-in EmailSender that only logs. Replace it with an
// SMTP or provider adapter implementing port.EmailSender; the core does
// not change.
type LogSender struct {
	log *slog.Logger
}

var _ port.EmailSender = (*LogSender)(nil)

func NewLogSender(log *slog.Logger) *LogSender {
	return &LogSender{log: log}
}

func (s *LogSender) SendWelcome(
	ctx context.Context,
	userID int64,
) error {

	s.log.InfoContext(ctx, "fake send welcome email", "user_id", userID)

	return nil
}
