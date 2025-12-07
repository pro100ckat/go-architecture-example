package main

import (
	"context"
	"log"
	"log/slog"
	"os/signal"
	"syscall"
	"time"

	"github.com/prometheus/client_golang/prometheus"

	"privezu-seirvice/internal/adapter/db/postgres/trip"
	apiv1 "privezu-seirvice/internal/adapter/http/nethttp/api/v1"
	tripHandler "privezu-seirvice/internal/adapter/http/nethttp/api/v1/trip/handler"
	"privezu-seirvice/internal/infrastructure/config"
	"privezu-seirvice/internal/infrastructure/logger"
	server "privezu-seirvice/internal/infrastructure/server/http"
	tripusecase "privezu-seirvice/internal/usecase/trip"
)

func main() {
	if err := run(); err != nil {
		log.Fatal("Error starting server", err)
	}
}

func run() error {
	// --- контекст с отменой по сигналу ---
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	logger, err := logger.New(slog.LevelInfo)
	if err != nil {
		return err
	}

	_ = logger

	// if we want to launch our application with default arguments
	cfg := config.Init()

	tripRepoAdapter := trip.NewFakeTrip() // слой Adapter
	tripCreateUseCase := tripusecase.NewCreateUseCase(tripRepoAdapter)
	tripListUseCase := tripusecase.NewListUseCase(tripRepoAdapter)

	// --- Метрики ---
	var http2Errors = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name: "http2_errors_total",
			Help: "Count of HTTP/2 errors by type",
		},
		[]string{"type"},
	)
	prometheus.MustRegister(http2Errors)

	tripCreateHandler := tripHandler.NewCreateHandler(tripCreateUseCase)
	tripListHandler := tripHandler.NewListHandler(tripListUseCase)

	router := apiv1.NewRouter(tripCreateHandler, tripListHandler)

	// --- собираем стек middleware сервера ---
	serverMiddlewares := []server.Middleware{
		server.Logging,
		server.Recovery,
		server.TimeoutMiddleware(time.Second * 5),
		server.AuthMiddleware,
		// тут же можешь повесить global RequestID, метрики, timeout и т.д.
	}

	// --- конфиг (условный пример) ---
	httpCfg := server.Config{
		Addr:         config.PortDefault,
		ReadTimeout:  cfg.Server.ReadTimeout,
		WriteTimeout: cfg.Server.WriteTimeout,
		IdleTimeout:  cfg.Server.IdleTimeout,
	}

	srv := server.New(
		httpCfg,
		router,
		serverMiddlewares...,
	)

	err = srv.Start(ctx)
	if err != nil {
		return err
	}

	logger.InfoContext(ctx, "Server exited properly")

	return nil
}
