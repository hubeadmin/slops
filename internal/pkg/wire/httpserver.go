package wire

import (
	"github.com/gin-gonic/gin"
	"github.com/knadh/koanf/v2"
	"net/http"
)

func ProvideHTTPServer(config *koanf.Koanf, router *gin.Engine) *http.Server {
	return &http.Server{
		Addr:         config.MustString("server.http.address"),
		ReadTimeout:  config.MustDuration("server.http.readTimeout"),
		WriteTimeout: config.MustDuration("server.http.writeTimeout"),
		Handler:      router,
	}
}
