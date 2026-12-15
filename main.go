package main

import (
	"net/http"
	"time"

	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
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

func main() {
	zerolog.TimeFieldFormat = time.RFC3339Nano

	var config = NewConfig()
	zerolog.SetGlobalLevel(config.LogLevel)
	log.Debug().Any("config", config).Msg("")

	metricsServer := NewServer(config.MetricsAddress, MetricsMux(config.EnablePprof))
	go func() {
		err := metricsServer.ListenAndServe()
		log.Fatal().Err(err).Str("address", config.MetricsAddress).Msg("Could not expose Prometheus metrics")
	}()

	server := NewServer(config.ServerAddress, ConsumeMux(config.MaxBodyBytes))
	log.Info().Str("address", config.ServerAddress).Msg("Consumer listening")
	err := server.ListenAndServe()
	log.Fatal().Err(err).Str("address", config.ServerAddress).Msg("Consumer server stopped")
}
