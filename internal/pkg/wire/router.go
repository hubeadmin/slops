package wire

import (
	"io"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// ProvideRouterEngine creates and configures a Gin HTTP router.
func ProvideRouterEngine(log *zap.SugaredLogger) *gin.Engine {
	router := gin.New()

	// Disable default Gin logging since we're using zap
	gin.DefaultWriter = io.Discard

	router.Use(ginZapLogger(log))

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

	return router
}

// ginZapLogger returns a gin.HandlerFunc (middleware) that logs requests using zap.
func ginZapLogger(logger *zap.SugaredLogger) gin.HandlerFunc {
	return func(context *gin.Context) {
		start := time.Now()
		path := context.Request.URL.Path
		raw := context.Request.URL.RawQuery

		context.Next()

		param := gin.LogFormatterParams{
			Request:      context.Request,
			TimeStamp:    time.Now(),
			Latency:      time.Since(start),
			ClientIP:     context.ClientIP(),
			Method:       context.Request.Method,
			StatusCode:   context.Writer.Status(),
			ErrorMessage: context.Errors.ByType(gin.ErrorTypePrivate).String(),
			BodySize:     context.Writer.Size(),
			Keys:         context.Keys,
		}

		if raw != "" {
			path = path + "?" + raw
		}

		param.Path = path

		logger.Infow("HTTP Request",
			"method", param.Method,
			"path", param.Path,
			"status", param.StatusCode,
			"latency", param.Latency,
			"client_ip", param.ClientIP,
			"body_size", param.BodySize,
		)

		if param.ErrorMessage != "" {
			logger.Errorw("HTTP Request Error",
				"method", param.Method,
				"path", param.Path,
				"status", param.StatusCode,
				"error", param.ErrorMessage,
			)
		}
	}
}
