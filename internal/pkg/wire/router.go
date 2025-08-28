package wire

import (
	ginzap "github.com/gin-contrib/zap"
	"github.com/gin-gonic/gin"
	"github.com/hubeadmin/slops/internal/pkg/api/v1/handlers"
	"go.uber.org/zap"
	"io"
	"net/http"
	"time"
)

// ProvideRouterEngine creates and configures a Gin HTTP router.
func ProvideRouterEngine(log *zap.SugaredLogger, gitForgeHandler *handlers.GitForgeHandler) *gin.Engine {
	router := gin.New()

	// Disable default Gin logging since we're using zap
	gin.DefaultWriter = io.Discard

	router.Use(ginzap.Ginzap(log.Desugar(), time.RFC3339, true))

	router.Use(gin.Recovery())

	//// Swagger documentation
	//router.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	// Add basic health check routes
	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "healthy"})
	})

	router.GET("/ready", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ready"})
	})

	api := router.Group("/api")
	{
		v1 := api.Group("/v1")
		{
			// Cancels all ongoing prompts
			v1.GET("/cancel")
			// Clears the context for the current merge request
			v1.GET("/clear")
			// Handle webhooks for git forges
			v1.POST("/webhook", gitForgeHandler.HandleWebhook)

		}
	}

	return router
}
