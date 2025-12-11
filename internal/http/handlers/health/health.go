package health

import (
	"context"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

// RegisterRoutes wires health endpoints.
// readinessProbe should perform lightweight checks of critical dependencies
// (e.g., Mongo, Stripe). It may be nil, in which case /readyz always returns
// ready.
func RegisterRoutes(router *gin.Engine, readinessProbe func(ctx context.Context) error) {
	router.GET("/healthz", healthCheck)
	router.GET("/readyz", func(c *gin.Context) {
		readinessCheck(c, readinessProbe)
	})
}

func healthCheck(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"status": "ok",
	})
}

func readinessCheck(c *gin.Context, probe func(ctx context.Context) error) {
	if probe == nil {
		c.JSON(http.StatusOK, gin.H{
			"status": "ready",
		})
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 2*time.Second)
	defer cancel()

	if err := probe(ctx); err != nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{
			"status":  "not_ready",
			"message": "dependency check failed",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status": "ready",
	})
}
