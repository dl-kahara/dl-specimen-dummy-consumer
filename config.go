package main

import (
	"log/slog"
	"os"
	"strconv"
)

const (
	DefaultServerAddress  = ":8080"
	DefaultMetricsAddress = ":9108"
	DefaultLogLevel       = slog.LevelInfo
	DefaultMaxBodyBytes   = 10 << 20 // 10 MiB
)

type Config struct {
	ServerAddress  string
	MetricsAddress string
	LogLevel       slog.Level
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
		var level slog.Level
		if err := level.UnmarshalText([]byte(logLevel)); err == nil {
			config.LogLevel = level
		} else {
			slog.Warn("Invalid log level, using default", "LOG_LEVEL", logLevel, "err", err)
		}
	}

	config.MaxBodyBytes = DefaultMaxBodyBytes
	if maxBodyBytes := os.Getenv("MAX_BODY_BYTES"); maxBodyBytes != "" {
		if n, err := strconv.ParseInt(maxBodyBytes, 10, 64); err == nil && n > 0 {
			config.MaxBodyBytes = n
		} else {
			slog.Warn("Invalid maximum body size, using default", "MAX_BODY_BYTES", maxBodyBytes)
		}
	}

	config.EnablePprof, _ = strconv.ParseBool(os.Getenv("ENABLE_PPROF"))

	return &config
}
