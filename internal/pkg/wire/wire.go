//go:build wireinject

package wire

import (
	"github.com/google/wire"
	"github.com/knadh/koanf/v2"
	"go.uber.org/zap"
	"github.com/hubeadmin/slops/internal/pkg/server"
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
	wire.Build(loggerSet, configSet, serverSet, routerSet, httpSet)
	return &server.Server{}, nil
}
