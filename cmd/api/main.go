// Command api is the composition root: it builds the driven adapters,
// injects them into the core services through ports, then plugs the core
// into the driving adapters (HTTP server, background worker).
package main

import (
	"context"
	"flag"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"github.com/google/uuid"

	"github.com/dotuan0601/go-backend-template/internal/adapter/in/rest"
	"github.com/dotuan0601/go-backend-template/internal/adapter/in/worker"
	"github.com/dotuan0601/go-backend-template/internal/adapter/out/cache/redis"
	"github.com/dotuan0601/go-backend-template/internal/adapter/out/email"
	"github.com/dotuan0601/go-backend-template/internal/adapter/out/persistence/mysql"
	"github.com/dotuan0601/go-backend-template/internal/core/service"
	"github.com/dotuan0601/go-backend-template/internal/platform/config"
	"github.com/dotuan0601/go-backend-template/internal/platform/logger"
)

func main() {

	env := flag.String("env", "dev", "application environment")

	flag.Parse()

	// =========================
	// Config & logger
	// =========================

	cfg, err := config.Load(fmt.Sprintf("configs/config-%s.yml", *env))
	if err != nil {
		panic(err)
	}

	log := logger.Init(*env)

	// =========================
	// Infrastructure
	// =========================

	mysqlDS, err := mysql.New(cfg.MySQL)
	if err != nil {
		log.Error("failed to init mysql", "error", err)
		panic(err)
	}

	defer func() {
		if err := mysqlDS.Close(); err != nil {
			log.Error("failed to close mysql", "error", err)
		}
	}()

	redisDS, err := redis.New(cfg.Redis.Host, cfg.Redis.Port)
	if err != nil {
		log.Error("failed to init redis", "error", err)
		panic(err)
	}

	defer redisDS.Close()

	// =========================
	// Driven adapters (outbound)
	// =========================

	userRepository := mysql.NewUserRepository(mysqlDS.DB())
	jobRepository := mysql.NewJobRepository(mysqlDS.DB())
	userCache := redis.NewUserCache(redisDS.Client(), log)
	emailSender := email.NewLogSender(log)

	// =========================
	// Core (use cases)
	// =========================

	userService := service.NewUserService(userRepository, jobRepository, userCache)
	emailJobService := service.NewEmailJobService(jobRepository, emailSender)
	statisticService := service.NewStatisticService()

	// =========================
	// Driving adapters (inbound)
	// =========================

	workerCtx, stopWorker := context.WithCancel(context.Background())
	defer stopWorker()

	worker.NewEmailWorker(
		emailJobService,
		fmt.Sprintf("worker-%s", uuid.New().String()),
		log,
	).Start(workerCtx)

	port := cfg.Server.Port
	if envPort := os.Getenv("SERVER_PORT"); envPort != "" {
		if p, err := strconv.Atoi(envPort); err == nil {
			port = p
		}
	}

	addr := fmt.Sprintf(":%d", port)

	server := &http.Server{
		Addr:    addr,
		Handler: rest.NewHandler(log, userService, statisticService),
	}

	log.Info("starting api server", "addr", addr)

	serverErr := make(chan error, 1)

	go func() {
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			serverErr <- err
		}
	}()

	// =========================
	// Shutdown
	// =========================

	quit := make(chan os.Signal, 1)

	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	select {
	case err := <-serverErr:
		log.Error("server error", "error", err)
	case sig := <-quit:
		log.Info("shutdown signal received", "signal", sig)
	}

	stopWorker()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		log.Error("failed to shutdown server", "error", err)
	}

	log.Info("server stopped")
}
