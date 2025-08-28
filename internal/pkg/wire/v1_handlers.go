package wire

import (
	"github.com/hubeadmin/slops/internal/pkg/api/v1/handlers"
	"github.com/knadh/koanf/v2"
	"go.uber.org/zap"
)

func ProvideGitlabHandler(c *koanf.Koanf, log *zap.SugaredLogger) *handlers.GitlabHandler {
	return handlers.NewGitlabHandler(c, log.Named("gitlab.handler"))
}

func ProvideGitForgeHandler(c *koanf.Koanf, log *zap.SugaredLogger) *handlers.GitForgeHandler {
	return handlers.NewGitForgeHandler(c, log)
}
