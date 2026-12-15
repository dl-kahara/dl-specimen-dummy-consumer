# A dummy consumer

A toy counterpart of another toy,
[dl-kahara/dl-specimen-dummy-producer](https://github.com/dl-kahara/dl-specimen-dummy-producer).

This HTTP server responds to POST requests on `SERVER_ADDRESS`, expecting a JSON
payload, and returns a "raw" (binary) SHA256 of the received payload, to the client.

Following Prometheus-formatted counters (in addition to Golang's builtin metrics) are exposed on `METRICS_ADDRESS`
at `/metrics`, next to a `/healthz` endpoint for liveness and readiness probes:

```
datalounges_consumer_requests_total
datalounges_consumer_bytes_total
```

## Runtime configuration

```console
# Configuration takes place over environment variables, and the defaults are as follows:
SERVER_ADDRESS=:8080 \
    METRICS_ADDRESS=:9108 \
    LOG_LEVEL=info \
    MAX_BODY_BYTES=10485760 \
    ENABLE_PPROF=false \
    go run .
```

`LOG_LEVEL=debug` logs every received payload, which is costly at high request rates. Bodies larger than
`MAX_BODY_BYTES` are rejected with `413 Request Entity Too Large`. `ENABLE_PPROF=true` exposes
[pprof](https://pkg.go.dev/net/http/pprof) at `/debug/pprof/` on `METRICS_ADDRESS`.

## Security scanning

CI scans the code with [gosec](https://github.com/securego/gosec); the same check can be run locally:

```console
go run github.com/securego/gosec/v2/cmd/gosec@v2.30.0 ./...
```

## Benchmarking

```console
go test -run '^$' -bench . -benchmem .
```
