package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"log/slog"
	"mime"
	"net/http"
	"sync"
)

// Buffers larger than this are not returned to the pool, so that one huge
// request does not pin its memory for the lifetime of the process.
const maxPooledBufferBytes = 1 << 20 // 1 MiB

var bufferPool = sync.Pool{
	New: func() any { return new(bytes.Buffer) },
}

// ConsumeMux serves the consumer endpoint on every path.
func ConsumeMux(maxBodyBytes int64) *http.ServeMux {
	mux := http.NewServeMux()
	mux.Handle("/", ConsumeHandler(maxBodyBytes))
	return mux
}

// ConsumeHandler accepts a JSON payload over POST and responds with its raw
// SHA256 checksum.
func ConsumeHandler(maxBodyBytes int64) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodOptions {
			w.Header().Set("Allow", "OPTIONS, POST")
			w.WriteHeader(http.StatusNoContent)
			return
		}
		if r.Method != http.MethodPost {
			w.Header().Set("Allow", "OPTIONS, POST")
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}
		if mediaType, _, err := mime.ParseMediaType(r.Header.Get("Content-Type")); err != nil || mediaType != "application/json" {
			w.Header().Set("Accept-Post", "application/json")
			w.WriteHeader(http.StatusUnsupportedMediaType)
			return
		}
		if r.ContentLength > maxBodyBytes {
			w.WriteHeader(http.StatusRequestEntityTooLarge)
			return
		}

		buf := bufferPool.Get().(*bytes.Buffer)
		buf.Reset()
		defer func() {
			if buf.Cap() <= maxPooledBufferBytes {
				bufferPool.Put(buf)
			}
		}()
		if r.ContentLength > 0 {
			// Room for the whole body plus the final read that sees EOF,
			// so ReadFrom never has to grow the buffer.
			buf.Grow(int(r.ContentLength) + bytes.MinRead)
		}

		if _, err := buf.ReadFrom(http.MaxBytesReader(w, r.Body, maxBodyBytes)); err != nil {
			var tooLarge *http.MaxBytesError
			if errors.As(err, &tooLarge) {
				w.WriteHeader(http.StatusRequestEntityTooLarge)
				return
			}
			slog.Error("Failed to read request body", "err", err)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		body := buf.Bytes()

		// Checked up front so that the hot path does not box log arguments
		// when debug logging is off.
		debug := slog.Default().Enabled(r.Context(), slog.LevelDebug)

		if !json.Valid(body) {
			if debug {
				slog.Debug("Invalid JSON payload", "bytes", len(body))
			}
			w.WriteHeader(http.StatusBadRequest)
			return
		}

		if debug {
			slog.Debug("Payload received", "payload", json.RawMessage(body))
		}

		requestsConsumed.Inc()
		bytesConsumed.Add(float64(len(body)))

		checksum := sha256.Sum256(body)
		w.Header().Set("Content-Type", "application/octet-stream")
		w.WriteHeader(http.StatusCreated)
		// A failed write means the client has gone away; nothing more can be
		// sent to it.
		if _, err := w.Write(checksum[:]); err != nil && debug {
			slog.Debug("Failed to write response", "err", err)
		}
	})
}
