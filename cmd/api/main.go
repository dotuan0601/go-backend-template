package main

import (
	"context"
	"flag"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/dotuan0601/go-backend-template/internal/app"
)

func main() {

	env := flag.String("env", "dev", "application environment")

	flag.Parse()

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	if err := app.Run(ctx, *env); err != nil {
		slog.Error("application stopped with error", "error", err)
		stop()
		os.Exit(1)
	}
}
