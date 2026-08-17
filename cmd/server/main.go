package main

import (
	"context"
	"errors"
	"net/http"
	"os/signal"
	"syscall"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	app "github.com/wyw14/cry032/internal/application/dispatch"
	"github.com/wyw14/cry032/internal/config"
	"github.com/wyw14/cry032/internal/repository/memory"
	postgres "github.com/wyw14/cry032/internal/repository/postgres"
	transport "github.com/wyw14/cry032/internal/transport/http"
	"go.uber.org/zap"
)

func main() {
	settings := config.Load()
	logger, err := zap.NewProduction()
	if err != nil {
		panic(err)
	}
	defer func() { _ = logger.Sync() }()

	store, closeStore, err := openStore(settings, logger)
	if err != nil {
		logger.Fatal("dispatch store", zap.Error(err))
	}
	defer closeStore()

	service := app.NewService(store, app.RealClock{}, logger)
	engine := transport.NewRouter(service, logger)
	server := &http.Server{
		Addr:              settings.HTTPAddr,
		Handler:           engine,
		ReadHeaderTimeout: 4 * time.Second,
		ReadTimeout:       time.Duration(settings.RequestTimeoutSeconds) * time.Second,
		WriteTimeout:      25 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	go serve(server, logger)
	stopOnSignal(server, logger)
}

func openStore(settings config.Config, logger *zap.Logger) (app.Store, func(), error) {
	if settings.StoreMode != "postgres" || settings.DatabaseURL == "" {
		return memory.NewStore(), func() {}, nil
	}
	pool, err := pgxpool.New(context.Background(), settings.DatabaseURL)
	if err != nil {
		return nil, func() {}, err
	}
	probe, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := pool.Ping(probe); err != nil {
		pool.Close()
		return nil, func() {}, err
	}
	logger.Info("postgres dispatch store enabled")
	return postgres.New(pool), pool.Close, nil
}

func serve(server *http.Server, logger *zap.Logger) {
	if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		logger.Error("http listener stopped", zap.Error(err))
	}
}

func stopOnSignal(server *http.Server, logger *zap.Logger) {
	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer cancel()
	<-ctx.Done()
	shutdown, release := context.WithTimeout(context.Background(), 12*time.Second)
	defer release()
	if err := server.Shutdown(shutdown); err != nil {
		logger.Error("http graceful shutdown", zap.Error(err))
	}
}
