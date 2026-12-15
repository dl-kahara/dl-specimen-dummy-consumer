package main

import (
	"log/slog"
	"net/http"
	"os"
	"time"
)

func NewServer(address string, handler http.Handler) *http.Server {
	return &http.Server{
		Addr:              address,
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       120 * time.Second,
	}
}

func fatal(msg string, args ...any) {
	slog.Error(msg, args...)
	os.Exit(1)
}

func main() {
	// The level starts at info, so that configuration warnings are logged,
	// and is then set from the configuration.
	var logLevel slog.LevelVar
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stderr, &slog.HandlerOptions{Level: &logLevel})))

	var config = NewConfig()
	logLevel.Set(config.LogLevel)
	slog.Debug("Configuration", "config", config)

	metricsServer := NewServer(config.MetricsAddress, MetricsMux(config.EnablePprof))
	go func() {
		err := metricsServer.ListenAndServe()
		fatal("Could not expose Prometheus metrics", "address", config.MetricsAddress, "err", err)
	}()

	server := NewServer(config.ServerAddress, ConsumeMux(config.MaxBodyBytes))
	slog.Info("Consumer listening", "address", config.ServerAddress)
	err := server.ListenAndServe()
	fatal("Consumer server stopped", "address", config.ServerAddress, "err", err)
}
