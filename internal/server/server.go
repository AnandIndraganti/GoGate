package server

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"reverseProxy/internal/configs"
	"reverseProxy/internal/logger"
	"syscall"
	"time"
)

func Run() error {
	config, err := configs.LoadConfiguration()
	if err != nil {
		return fmt.Errorf("could not load configuration: %v", err)
	}
	r, err := BuildRouter(config)
	if err != nil {
		return fmt.Errorf("could not build router: %v", err)
	}

	routerHolder.Store(r)
	go watchConfig("data/config.yaml")

	listenAddr := fmt.Sprintf("%s:%s", config.Server.Host, config.Server.Listen_port)
	server := &http.Server{
		Addr:         listenAddr,
		Handler:      r,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}
	go func() {
		logger.L.Infof("API Gateway listening on %s using chi router", listenAddr)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.L.Fatalf("could not start the server: %v", err)
		}
		logger.L.Infof("Server closed gracefully.")
	}()
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	sig := <-quit
	logger.L.Infof("Received signal: %s. Starting graceful shutdown...", sig)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	logger.L.Infof("Calling server.Shutdown()...")
	if err := server.Shutdown(ctx); err != nil {
		logger.L.Infof("Server Shutdown failed: %v", err)
	} else {
		logger.L.Infof("Server shutdown completed gracefully.")
	}
	logger.L.Infof("Performing final cleanup...")
	logger.L.Infof("Server exited.")
	return nil
}
