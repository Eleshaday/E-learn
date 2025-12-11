package server

import (
	"context"

	"github.com/example/elearning-go/internal/di"
	"github.com/example/elearning-go/internal/http/handlers/auth"
	"github.com/example/elearning-go/internal/http/handlers/health"
	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/mongo"
)

// newRouter wires base middleware and health endpoints.
func newRouter(mongoClient *mongo.Client, container *di.Container) *gin.Engine {
	router := gin.New()
	router.Use(gin.Recovery())

	health.RegisterRoutes(router, func(ctx context.Context) error {
		return mongoClient.Ping(ctx, nil)
	})

	api := router.Group("/api/v1")
	auth.RegisterRoutes(api.Group("/auth"), container)

	// TODO: register profile, course, payment routes once handlers are ported from Node.

	return router
}
