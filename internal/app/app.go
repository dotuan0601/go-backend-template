// Package app assembles and runs the API process. Each file owns one step:
//
//	infra.go     open and close external connections (MySQL, Redis)
//	container.go wire driven adapters into the core and expose use cases
//	server.go    run the HTTP server with graceful shutdown
//
// app.go only puts those steps in order.
package app

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	"github.com/dotuan0601/go-backend-template/internal/adapter/in/rest"
	"github.com/dotuan0601/go-backend-template/internal/adapter/in/worker"
	"github.com/dotuan0601/go-backend-template/internal/platform/config"
	"github.com/dotuan0601/go-backend-template/internal/platform/logger"
)

// Run starts the API and blocks until ctx is cancelled or the HTTP server
// fails. Every resource it opened is released before it returns.
func Run(ctx context.Context, env string) error {

	cfg, err := config.Load(fmt.Sprintf("configs/config-%s.yml", env))
	if err != nil {
		return fmt.Errorf("load config: %w", err)
	}

	log := logger.Init(env)

	infra, err := newInfrastructure(cfg)
	if err != nil {
		return err
	}

	defer infra.close(log)

	c := newContainer(infra, log)

	// Driving adapters: both stop when ctx is cancelled.
	worker.NewEmailWorker(
		c.emailJobUseCase,
		fmt.Sprintf("worker-%s", uuid.New().String()),
		log,
	).Start(ctx)

	return runHTTPServer(
		ctx,
		log,
		fmt.Sprintf(":%d", cfg.Server.Port),
		rest.NewHandler(log, c.userUseCase, c.statisticUseCase),
	)
}
