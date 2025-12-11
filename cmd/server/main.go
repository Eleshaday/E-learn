package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/example/elearning-go/internal/config"
	"github.com/example/elearning-go/internal/database"
	"github.com/example/elearning-go/internal/logger"
	"github.com/example/elearning-go/internal/server"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("config: %v", err)
	}

	zapLogger, err := logger.New(cfg.Env)
	if err != nil {
		log.Fatalf("logger: %v", err)
	}
	defer zapLogger.Sync()

	mongoClient, err := database.Connect(context.Background(), cfg.Mongo.URI, cfg.Mongo.TimeoutS)
	if err != nil {
		zapLogger.Fatal("mongo connect failed", logger.FieldError(err))
	}
	defer func() {
		if cerr := database.Disconnect(context.Background(), mongoClient, cfg.Mongo.TimeoutS); cerr != nil {
			zapLogger.Error("mongo disconnect failed", logger.FieldError(cerr))
		}
	}()

	httpServer := server.New(cfg, zapLogger, mongoClient)

	go func() {
		if err := httpServer.Start(); err != nil {
			zapLogger.Fatal("http server failed", logger.FieldError(err))
		}
	}()

	graceful(zapLogger, httpServer)
}

func graceful(log logger.Logger, srv *server.Server) {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	<-ctx.Done()
	log.Info("shutdown signal received")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := srv.Stop(shutdownCtx); err != nil {
		log.Error("graceful shutdown failed", logger.FieldError(err))
		os.Exit(1)
	}

	log.Info("server shutdown complete")
}
