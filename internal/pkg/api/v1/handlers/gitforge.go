package handlers

import (
	"github.com/gin-gonic/gin"
	"github.com/hubeadmin/slops/pkg/gitforge"
	"github.com/knadh/koanf/v2"
	"go.uber.org/zap"
	"net/http"
)

type GitForgeHandler struct {
	config *koanf.Koanf
	logger *zap.SugaredLogger
}

func NewGitForgeHandler(config *koanf.Koanf, logger *zap.SugaredLogger) *GitForgeHandler {
	return &GitForgeHandler{
		config: config,
		logger: logger,
	}
}

func (f *GitForgeHandler) GetGitForge(gitForgeProvider gitforge.Provider) gitforge.GitForge {
	switch gitForgeProvider {
	case gitforge.Gitlab:
		return NewGitlabHandler(f.config, f.logger)
	case gitforge.Github:
		//TODO return github handler
		return &GithubHandler{}
	default:
		return nil
	}
}

func (f *GitForgeHandler) HandleWebhook(ctx *gin.Context) {
	if ctx.GetHeader(string(Instance)) != "" {
		f.GetGitForge(gitforge.Gitlab).Webhook(ctx)
	}

	ctx.AbortWithStatus(http.StatusBadRequest)
}
