package middleware

import (
	"net/http"

	"github.com/google/uuid"

	"github.com/dotuan0601/go-backend-template/internal/platform/requestctx"
)

func RequestID(
	next http.Handler,
) http.Handler {

	return http.HandlerFunc(func(
		w http.ResponseWriter,
		r *http.Request,
	) {

		requestID := r.Header.Get("X-Request-ID")

		if requestID == "" {
			requestID = uuid.New().String()
		}

		r.Header.Set("X-Request-ID", requestID)

		r = r.WithContext(
			requestctx.WithRequestID(r.Context(), requestID),
		)

		w.Header().Set("X-Request-ID", requestID)

		next.ServeHTTP(w, r)
	})
}
