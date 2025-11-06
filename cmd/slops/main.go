package main

import (
	"log"

	"github.com/hubeadmin/slops/internal/pkg/container"
	"github.com/hubeadmin/slops/internal/pkg/server"
	"github.com/samber/do/v2"
)

func main() {
	injector, err := container.NewContainer()
	if err != nil {
		log.Fatalf("Failed to create DI container: %v", err)
	}
	defer injector.Shutdown()

	srv, err := do.Invoke[*server.Server](injector)
	if err != nil {
		log.Fatalf("Failed to initialize server: %v", err)
	}

	srv.StartHTTPServer()
}
