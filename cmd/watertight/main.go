package main

import (
	"context"
	"errors"
	"log/slog"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"

	"watertight/cmd/watertight/api"
	"watertight/cmd/watertight/jobs"
	"watertight/internal/calotepay"
	"watertight/internal/db"
	"watertight/internal/services/billing"
	"watertight/internal/services/todos"
	"watertight/internal/services/users"
	"watertight/internal/workflows"
)

const drainTimeout = 25 * time.Second

func main() {
	if err := run(); err != nil {
		slog.Error("stopped", "error", err)
		os.Exit(1)
	}
}

func run() error {
	secret := os.Getenv("APP_JWT_SECRET")
	if secret == "" {
		return errors.New("APP_JWT_SECRET is not set")
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	d, err := db.Open(ctx, os.Getenv("DATABASE_URL"))
	if err != nil {
		return err
	}
	defer d.Close()

	todosService := todos.New(d, time.Now)
	usersService := users.New(d)
	billingService := billing.New(d, calotepay.New())
	workflowsService := workflows.New(todosService, usersService, billingService)
	server := api.New(api.Dependencies{Todos: todosService, Users: usersService, AppJWTSecret: secret})

	var running sync.WaitGroup
	running.Go(func() { jobs.Run(ctx, workflowsService) })
	running.Go(func() {
		<-ctx.Done()
		if err := server.ShutdownWithTimeout(drainTimeout); err != nil {
			slog.Error("requests cut off", "error", err)
		}
	})

	const addr = "127.0.0.1:18090"
	slog.Info("listening", "addr", addr)
	err = server.Listen(addr)
	stop()
	running.Wait()
	return err
}
