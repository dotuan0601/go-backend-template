package logger

import (
	"context"
	"log/slog"

	"github.com/dotuan0601/go-backend-template/internal/platform/requestctx"
)

func Error(
	ctx context.Context,
	log *slog.Logger,
	msg string,
	err error,
) {

	log.Error(
		msg,
		"request_id",
		requestctx.RequestID(ctx),
		"error",
		err,
	)
}
