package main

import (
	"github.com/hubeadmin/slops/internal/pkg/wire"
	"log"
)

func main() {
	server, err := wire.InitializeServer()
	if err != nil {
		log.Fatalf("Failed to initialize server: %v", err)
	}
	server.StartHTTPServer()
}
