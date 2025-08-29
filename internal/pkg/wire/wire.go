//go:build wireinject

package wire

import (
	"github.com/google/wire"
	"github.com/hubeadmin/slops/internal/pkg/api/v1/handlers"
	"github.com/hubeadmin/slops/internal/pkg/server"
	"github.com/knadh/koanf/v2"
	"go.uber.org/zap"
)

func InitializeConfig() *koanf.Koanf {
	wire.Build(configSet, loggerSet)
	return &koanf.Koanf{}
}

func InitializeLogger() *zap.SugaredLogger {
	wire.Build(loggerSet)
	return &zap.SugaredLogger{}
}

func InitializeServer() (*server.Server, error) {
	wire.Build(loggerSet, configSet, serverSet, routerSet, httpSet, gitForgeHandlerSet)
	return &server.Server{}, nil
}

func InitializeGitlabHandler() (*handlers.GitlabHandler, error) {
	wire.Build(loggerSet, configSet, gitlabHandlerSet)
	return &handlers.GitlabHandler{}, nil
}

func InitializeGitForgeHandlers() (*handlers.GitForgeHandler, error) {
	wire.Build(loggerSet, configSet, gitForgeHandlerSet)
	return &handlers.GitForgeHandler{}, nil
}
