package main

import (
	"log"
	"reverseProxy/internal/logger"
	"reverseProxy/internal/server"
)

func main() {
	if err := logger.Init(); err != nil {
		log.Fatalf("logger init: %v", err)
	}
	defer logger.L.Sync()
	err := server.Run()
	if err != nil {
		logger.L.Fatalw("could not start the server: %v", err)
	}
}
