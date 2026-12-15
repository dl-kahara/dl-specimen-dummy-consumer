package main

import (
	"os"
	"strconv"

	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
)

const (
	DefaultServerAddress  = ":8080"
	DefaultMetricsAddress = ":9108"
	DefaultLogLevel       = zerolog.InfoLevel
	DefaultMaxBodyBytes   = 10 << 20 // 10 MiB
)

type Config struct {
	ServerAddress  string
	MetricsAddress string
	LogLevel       zerolog.Level
	MaxBodyBytes   int64
	EnablePprof    bool
}

func NewConfig() *Config {
	var config Config

	serverAddress := os.Getenv("SERVER_ADDRESS")
	if serverAddress == "" {
		config.ServerAddress = DefaultServerAddress
	} else {
		config.ServerAddress = serverAddress
	}

	metricsAddress := os.Getenv("METRICS_ADDRESS")
	if metricsAddress == "" {
		config.MetricsAddress = DefaultMetricsAddress
	} else {
		config.MetricsAddress = metricsAddress
	}

	config.LogLevel = DefaultLogLevel
	if logLevel := os.Getenv("LOG_LEVEL"); logLevel != "" {
		if level, err := zerolog.ParseLevel(logLevel); err == nil {
			config.LogLevel = level
		} else {
			log.Warn().Err(err).Str("LOG_LEVEL", logLevel).Msg("Invalid log level, using default")
		}
	}

	config.MaxBodyBytes = DefaultMaxBodyBytes
	if maxBodyBytes := os.Getenv("MAX_BODY_BYTES"); maxBodyBytes != "" {
		if n, err := strconv.ParseInt(maxBodyBytes, 10, 64); err == nil && n > 0 {
			config.MaxBodyBytes = n
		} else {
			log.Warn().Str("MAX_BODY_BYTES", maxBodyBytes).Msg("Invalid maximum body size, using default")
		}
	}

	config.EnablePprof, _ = strconv.ParseBool(os.Getenv("ENABLE_PPROF"))

	return &config
}
