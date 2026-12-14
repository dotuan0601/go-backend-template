package rest

import (
	"log/slog"
	"net/http"

	"github.com/dotuan0601/go-backend-template/internal/adapter/in/rest/handler"
	"github.com/dotuan0601/go-backend-template/internal/adapter/in/rest/middleware"
	"github.com/dotuan0601/go-backend-template/internal/core/port"
)

// NewHandler builds the HTTP driving adapter: routes plus middleware,
// wired to the core's inbound ports.
func NewHandler(
	log *slog.Logger,
	userUseCase port.UserUseCase,
	statisticUseCase port.StatisticUseCase,
) http.Handler {

	healthHandler := handler.NewHealthHandler(log)
	userHandler := handler.NewUserHandler(userUseCase, log)
	statisticHandler := handler.NewStatisticHandler(statisticUseCase)

	mux := http.NewServeMux()

	mux.HandleFunc("GET /health", healthHandler.Health)

	mux.HandleFunc("POST /users", userHandler.CreateUser)
	mux.HandleFunc("GET /users", userHandler.GetUsers)
	mux.HandleFunc("GET /users/{id}", userHandler.GetUser)

	mux.HandleFunc("GET /system/statistic", statisticHandler.Statistic)

	var h http.Handler = mux

	h = middleware.RequestID(h)
	h = middleware.Logger(log)(h)

	return h
}
