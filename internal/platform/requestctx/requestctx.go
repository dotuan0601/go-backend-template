// Package requestctx stores request-scoped values in a context.Context.
// It sits below both the HTTP middleware that writes the values and the
// logger that reads them, so neither has to import the other.
package requestctx

import "context"

type contextKey string

const requestIDKey contextKey = "request_id"

func WithRequestID(ctx context.Context, requestID string) context.Context {
	return context.WithValue(ctx, requestIDKey, requestID)
}

func RequestID(ctx context.Context) string {
	value, _ := ctx.Value(requestIDKey).(string)
	return value
}
