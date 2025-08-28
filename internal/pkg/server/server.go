package server

import (
	"net/http"

	"github.com/knadh/koanf/v2"
	"go.uber.org/zap"

	"github.com/hubeadmin/slops/pkg/constants"
)

type Server struct {
	log    *zap.SugaredLogger
	config *koanf.Koanf
	http   *http.Server
}

func (s *Server) StartHTTPServer() {
	s.log.Infoln("Server initialized")
	s.log.Infoln("Server binary version", constants.ProjectVersion)
	s.log.Infoln("Config release version", s.config.String("metadata.release"))
	s.log.Infoln("Starting HTTP server")

	err := s.http.ListenAndServe()
	if err != nil {
		s.log.Fatalf("Error running HTTP server: %s", err)
	}
}

func NewServer(log *zap.SugaredLogger, config *koanf.Koanf, http *http.Server) *Server {
	return &Server{log: log, config: config, http: http}
}
