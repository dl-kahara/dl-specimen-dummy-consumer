# Changelog

All notable changes to this project are documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/). The project has no tagged
releases yet; the Helm chart is versioned separately in `chart/dummy-consumer/Chart.yaml`.

## Unreleased

Request handling is about 14× faster and allocates about 97% less memory per request (measured with
`BenchmarkConsume` on a 16.6 KB payload, both on Go 1.27.5: ~347 µs, 222 KB and 4,862 allocations before;
~24 µs, 6.7 KB and 25 allocations after).

### Added

- `LOG_LEVEL` environment variable: `debug`, `info` (default), `warn` or `error`.
- `MAX_BODY_BYTES` environment variable (default 10 MiB); larger bodies are rejected with
  `413 Request Entity Too Large`.
- `ENABLE_PPROF` environment variable, exposing `/debug/pprof/` on `METRICS_ADDRESS`.
- `/healthz` endpoint on `METRICS_ADDRESS`, for liveness and readiness probes.
- Read, write and idle timeouts on both HTTP servers.
- Unit tests for the consumer handler and server routing, and a `BenchmarkConsume` benchmark.
- Integration test against the [dummy producer](https://github.com/dl-kahara/dl-specimen-dummy-producer), built
  around a Docker Compose setup in `integration/` that runs locally (`./integration/run.sh`) and as the
  `integration` CI job; images are built only if it passes.
- [gosec](https://github.com/securego/gosec) security scan as the first CI job; tests and image builds run only
  if it passes.
- Helm chart (0.2.0): default resource requests and limits, `GOMEMLIMIT`, and `logLevel`, `maxBodyBytes`,
  `enablePprof`, `goMemLimit` and `extraEnv` values.

### Changed

- Logging uses Go's standard `log/slog` instead of zerolog. Entries are still JSON on stderr, but the message
  key is `msg` instead of `message`, and levels are upper case (`INFO` instead of `info`).
- Go 1.27 (from 1.22), in `go.mod`, CI and the Docker build. Since Go 1.25 the runtime sizes `GOMAXPROCS` from
  the container's CPU limit.
- **Payloads are no longer logged by default**: the effective log level was `debug`, which re-encoded and
  logged every payload; it is now `info`. Set `LOG_LEVEL=debug` to log payloads.
- Payloads are validated with `json.Valid` instead of being decoded, and request buffers are pre-sized and
  pooled.
- Invalid JSON payloads are logged at `debug` level without the body, instead of at `error` level with it.
- Prometheus counters are plain counters instead of label-less counter vectors; metric names are unchanged.
- The Docker image is a static, stripped binary built with `golang:1.27-trixie` and run on
  `gcr.io/distroless/static-debian13:nonroot`, with dependencies downloaded in a cached layer.
- Helm chart: probes use `/healthz` instead of `/metrics`, and the configured service ports are passed to the
  application as `SERVER_ADDRESS` and `METRICS_ADDRESS`.

### Fixed

- The consumer endpoint was also served on `METRICS_ADDRESS`, and `/metrics` on `SERVER_ADDRESS`, because both
  servers shared Go's default request router.
- `SERVER_ADDRESS` was ignored; the consumer always listened on `:8080`.
- A server that stopped was never logged, and the process exited with status 0.
- `Content-Type` values with parameters, such as `application/json; charset=utf-8`, were rejected with `415`.
- A failed response write was silently ignored (gosec G104); it is now logged at `debug` level.
- The Helm chart's `helm test` hook always failed, because it sent a GET to the consumer endpoint, which only
  accepts POST.

## Initial development (2024-11-12 – 2024-11-13)

### Added

- HTTP server that accepts JSON payloads over POST on `SERVER_ADDRESS` and responds with their raw SHA256
  checksum.
- Prometheus metrics `datalounges_consumer_requests_total` and `datalounges_consumer_bytes_total` on
  `METRICS_ADDRESS`.
- Dockerfile and a GitHub Actions pipeline that tests the code and builds and pushes multi-platform images.
- Helm chart (0.1.0).
