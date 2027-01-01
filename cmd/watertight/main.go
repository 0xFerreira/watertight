package main

import (
	"context"
	"errors"
	"log/slog"
	"os"
	"time"

	"watertight/cmd/watertight/api"
	"watertight/internal/db"
	"watertight/internal/services/todos"
	"watertight/internal/services/users"
)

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
	d, err := db.Open(context.Background(), os.Getenv("DATABASE_URL"))
	if err != nil {
		return err
	}
	defer d.Close()

	const addr = "127.0.0.1:18090"
	slog.Info("listening", "addr", addr)
	return api.New(api.Dependencies{Todos: todos.New(d, time.Now), Users: users.New(d), AppJWTSecret: secret}).Listen(addr)
}
