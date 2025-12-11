package server

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/example/elearning-go/internal/config"
	"github.com/example/elearning-go/internal/di"
	"github.com/example/elearning-go/internal/logger"
	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/mongo"
)

// Server wraps the HTTP server and dependencies.
type Server struct {
	cfg       *config.Config
	log       logger.Logger
	mongo     *mongo.Client
	container *di.Container
	engine    *gin.Engine
	http      *http.Server
}

// New constructs the HTTP server with dependencies.
func New(cfg *config.Config, log logger.Logger, mongoClient *mongo.Client) *Server {
	if cfg.Env == "production" {
		gin.SetMode(gin.ReleaseMode)
	}

	container := di.New(cfg, log, mongoClient)
	engine := newRouter(mongoClient, container)

	return &Server{
		cfg:       cfg,
		log:       log,
		mongo:     mongoClient,
		container: container,
		engine:    engine,
		http: &http.Server{
			Addr:              fmt.Sprintf("%s:%d", cfg.Host, cfg.Port),
			Handler:           engine,
			ReadHeaderTimeout: 5 * time.Second,
			ReadTimeout:       30 * time.Second,
			WriteTimeout:      30 * time.Second,
			IdleTimeout:       90 * time.Second,
		},
	}
}

// Start launches the HTTP server.
func (s *Server) Start() error {
	s.log.Info("http server starting")
	return s.http.ListenAndServe()
}

// Stop gracefully terminates the server.
func (s *Server) Stop(ctx context.Context) error {
	s.log.Info("http server stopping")
	return s.http.Shutdown(ctx)
}
