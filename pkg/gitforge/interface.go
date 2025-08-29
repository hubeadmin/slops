package gitforge

import (
	"github.com/gin-gonic/gin"
)

type Provider int

const (
	Github Provider = iota
	Gitlab
	// Bitbucket currently unsupported
	Bitbucket
)

var Providers = map[Provider]string{
	Github:    "github",
	Gitlab:    "gitlab",
	Bitbucket: "bitbucket",
}

type GitForge interface {
	Webhook(ctx *gin.Context)
}
