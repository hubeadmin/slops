package wire

import (
	"github.com/hubeadmin/slops/internal/pkg/server"
	"github.com/knadh/koanf/v2"
	"go.uber.org/zap"
	"net/http"
)

/*
ProvideServer initializes and returns a new Server instance loaded with runtime dependencies.
*/
func ProvideServer(
	log *zap.SugaredLogger,
	config *koanf.Koanf,
	http *http.Server,
) *server.Server {
	return server.NewServer(log, config, http)
}
