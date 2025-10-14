package main

import (
	"github.com/hubeadmin/slops/internal/pkg/injector"
	"log"
)

func main() {
	server, err := injector.InitializeServer()
	if err != nil {
		log.Fatalf("Failed to initialize server: %v", err)
	}
	server.StartHTTPServer()
}
