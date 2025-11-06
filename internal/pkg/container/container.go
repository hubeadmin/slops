package container

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/adrg/xdg"
	ginzap "github.com/gin-contrib/zap"
	"github.com/gin-gonic/gin"
	"github.com/hubeadmin/slops/internal/pkg/api/v1/handlers"
	"github.com/hubeadmin/slops/internal/pkg/server"
	"github.com/hubeadmin/slops/pkg/constants"
	"github.com/knadh/koanf/parsers/yaml"
	"github.com/knadh/koanf/providers/env"
	"github.com/knadh/koanf/providers/file"
	"github.com/knadh/koanf/v2"
	"github.com/samber/do/v2"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
	"gopkg.in/natefinch/lumberjack.v2"
)

// NewContainer creates and configures a new DI container with all services
func NewContainer() (do.Injector, error) {
	injector := do.New()

	// Register all providers
	do.ProvideValue(injector, provideLogger)
	do.ProvideValue(injector, provideConfig)
	do.ProvideValue(injector, provideGitlabHandler)
	do.ProvideValue(injector, provideGitForgeHandler)
	do.ProvideValue(injector, provideRouterEngine)
	do.ProvideValue(injector, provideHTTPServer)
	do.ProvideValue(injector, provideServer)

	return injector, nil
}

// provideLogger creates and configures the logger
func provideLogger(injector do.Injector) (*zap.SugaredLogger, error) {
	logFileWriter := &lumberjack.Logger{
		Filename:   constants.DefaultLogFilePath,
		MaxSize:    constants.DefaultMaxLogSize,
		MaxBackups: 1,
		MaxAge:     constants.DefaultLogRetentionDays,
		Compress:   constants.DefaultLogCompress,
	}

	var deferredLog []string

	if logFile := os.Getenv(fmt.Sprintf("%sLOG_FILE", constants.ProjectEnvPrefix)); logFile != "" {
		logFileWriter.Filename = logFile
	}

	logLevel := os.Getenv(fmt.Sprintf("%sLOG_LEVEL", constants.ProjectEnvPrefix))

	logRetentionDaysEnv := fmt.Sprintf("%sLOG_RETENTION_DAYS", constants.ProjectEnvPrefix)
	if logRetentionDays := os.Getenv(logRetentionDaysEnv); logRetentionDays != "" {
		if logRetentionDaysInt, convError := strconv.Atoi(logRetentionDays); convError == nil {
			logFileWriter.MaxAge = logRetentionDaysInt
		} else {
			deferredLog = append(deferredLog, fmt.Sprintf(
				"%s: Failed to parse log retention days, must be an int", logRetentionDaysEnv),
			)
		}
	}

	logMaxSizeEnv := fmt.Sprintf("%sLOG_MAX_SIZE", constants.ProjectEnvPrefix)
	if logMaxSize := os.Getenv(logMaxSizeEnv); logMaxSize != "" {
		if logMaxSizeInt, convError := strconv.Atoi(logMaxSize); convError == nil {
			logFileWriter.MaxSize = logMaxSizeInt
		} else {
			deferredLog = append(deferredLog,
				fmt.Sprintf("%s: Failed to parse log max size bytes, must be an int", logMaxSizeEnv),
			)
		}
	}

	logCompressEnv := fmt.Sprintf("%sLOG_COMPRESS", constants.ProjectEnvPrefix)
	if logCompress := os.Getenv(logCompressEnv); logCompress != "" {
		if logCompressBool, convErr := strconv.ParseBool(logCompress); convErr == nil {
			logFileWriter.Compress = logCompressBool
		} else {
			deferredLog = append(deferredLog,
				fmt.Sprintf("%s: Failed to parse log compression, must be a boolean", logCompressEnv),
			)
		}
	}

	zapLevel := zapcore.InfoLevel
	switch logLevel {
	case "debug":
		zapLevel = zapcore.DebugLevel
	case "warn":
		zapLevel = zapcore.WarnLevel
	case "error":
		zapLevel = zapcore.ErrorLevel
	}

	productionEncoderConfig := zap.NewProductionEncoderConfig()
	productionEncoderConfig.EncodeTime = zapcore.ISO8601TimeEncoder
	productionEncoderConfig.EncodeLevel = zapcore.CapitalColorLevelEncoder
	productionEncoderConfig.EncodeCaller = zapcore.ShortCallerEncoder
	productionEncoderConfig.EncodeTime = zapcore.TimeEncoderOfLayout(time.DateTime)

	core := zapcore.NewTee(
		zapcore.NewCore(
			zapcore.NewJSONEncoder(productionEncoderConfig), zapcore.AddSync(logFileWriter), zapcore.DebugLevel,
		),
		zapcore.NewCore(zapcore.NewConsoleEncoder(productionEncoderConfig), zapcore.AddSync(os.Stdout), zapLevel),
	)

	logger := zap.New(core).Sugar()
	for _, dLog := range deferredLog {
		logger.Info(dLog)
	}

	return logger, nil
}

// provideConfig creates and configures the config
func provideConfig(injector do.Injector) (*koanf.Koanf, error) {
	log := do.MustInvoke[*zap.SugaredLogger](injector)

	koanfConfig := koanf.New(".")

	var configPath string
	if configPath = os.Getenv(constants.ProjectConfigPathEnvKey); configPath == "" {
		configPath = fmt.Sprintf("%s/%s/config.yaml", xdg.ConfigHome, constants.ProjectName)
	}

	log.Infoln("using config", "path", configPath)

	err := koanfConfig.Load(file.Provider(configPath), yaml.Parser())
	if err != nil {
		log.Fatalln("error loading config", err)
	}

	// Environment variable override for SLOPS_* prefixed env vars
	err = koanfConfig.Load(env.Provider(constants.ProjectEnvPrefix, ".", func(s string) string {
		log.Debugln("override config variable", "env", s)

		return strings.Replace(strings.ToLower(
			strings.TrimPrefix(s, constants.ProjectEnvPrefix)), "_", ".", 1)
	}), nil)
	if err != nil {
		log.Fatalln("error loading config", err)
	}

	return koanfConfig, nil
}

// provideGitlabHandler creates the GitLab handler
func provideGitlabHandler(injector do.Injector) (*handlers.GitlabHandler, error) {
	config := do.MustInvoke[*koanf.Koanf](injector)
	log := do.MustInvoke[*zap.SugaredLogger](injector)

	return handlers.NewGitlabHandler(config, log.Named("gitlab.handler")), nil
}

// provideGitForgeHandler creates the GitForge handler
func provideGitForgeHandler(injector do.Injector) (*handlers.GitForgeHandler, error) {
	config := do.MustInvoke[*koanf.Koanf](injector)
	log := do.MustInvoke[*zap.SugaredLogger](injector)

	return handlers.NewGitForgeHandler(config, log), nil
}

// provideRouterEngine creates and configures the Gin router
func provideRouterEngine(injector do.Injector) (*gin.Engine, error) {
	log := do.MustInvoke[*zap.SugaredLogger](injector)
	gitForgeHandler := do.MustInvoke[*handlers.GitForgeHandler](injector)

	router := gin.New()

	// Disable default Gin logging since we're using zap
	gin.DefaultWriter = io.Discard

	router.Use(ginzap.Ginzap(log.Desugar(), time.RFC3339, true))
	router.Use(gin.Recovery())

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

	return router, nil
}

// provideHTTPServer creates the HTTP server
func provideHTTPServer(injector do.Injector) (*http.Server, error) {
	config := do.MustInvoke[*koanf.Koanf](injector)
	router := do.MustInvoke[*gin.Engine](injector)

	return &http.Server{
		Addr:         config.MustString("server.http.address"),
		ReadTimeout:  config.MustDuration("server.http.readTimeout"),
		WriteTimeout: config.MustDuration("server.http.writeTimeout"),
		Handler:      router,
	}, nil
}

// provideServer creates the main server
func provideServer(injector do.Injector) (*server.Server, error) {
	log := do.MustInvoke[*zap.SugaredLogger](injector)
	config := do.MustInvoke[*koanf.Koanf](injector)
	httpServer := do.MustInvoke[*http.Server](injector)

	return server.NewServer(log, config, httpServer), nil
}
