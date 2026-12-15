package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func init() {
	slog.SetDefault(slog.New(slog.DiscardHandler))
}

func TestConsumeHandler(t *testing.T) {
	const maxBodyBytes = 64

	tests := []struct {
		name        string
		method      string
		contentType string
		body        string
		wantStatus  int
	}{
		{"valid payload", http.MethodPost, "application/json", `{"hello":"world"}`, http.StatusCreated},
		{"content type with charset", http.MethodPost, "application/json; charset=utf-8", `[1,2,3]`, http.StatusCreated},
		{"options", http.MethodOptions, "", "", http.StatusNoContent},
		{"get not allowed", http.MethodGet, "", "", http.StatusMethodNotAllowed},
		{"wrong content type", http.MethodPost, "text/plain", `{}`, http.StatusUnsupportedMediaType},
		{"missing content type", http.MethodPost, "", `{}`, http.StatusUnsupportedMediaType},
		{"invalid json", http.MethodPost, "application/json", `{"hello":`, http.StatusBadRequest},
		{"empty body", http.MethodPost, "application/json", ``, http.StatusBadRequest},
		{"body too large", http.MethodPost, "application/json", `"` + strings.Repeat("x", maxBodyBytes) + `"`, http.StatusRequestEntityTooLarge},
	}

	handler := ConsumeHandler(maxBodyBytes)
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := httptest.NewRequest(tt.method, "/", strings.NewReader(tt.body))
			if tt.contentType != "" {
				r.Header.Set("Content-Type", tt.contentType)
			}
			w := httptest.NewRecorder()
			handler.ServeHTTP(w, r)

			if w.Code != tt.wantStatus {
				t.Fatalf("status = %d, want %d", w.Code, tt.wantStatus)
			}
			if tt.wantStatus == http.StatusCreated {
				want := sha256.Sum256([]byte(tt.body))
				if !bytes.Equal(w.Body.Bytes(), want[:]) {
					t.Errorf("checksum = %x, want %x", w.Body.Bytes(), want)
				}
				if ct := w.Header().Get("Content-Type"); ct != "application/octet-stream" {
					t.Errorf("Content-Type = %q, want application/octet-stream", ct)
				}
			}
		})
	}
}

// The body size limit must also hold when the client sends no Content-Length.
func TestConsumeHandlerChunkedTooLarge(t *testing.T) {
	r := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(`"`+strings.Repeat("x", 100)+`"`))
	r.ContentLength = -1
	r.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	ConsumeHandler(64).ServeHTTP(w, r)
	if w.Code != http.StatusRequestEntityTooLarge {
		t.Fatalf("status = %d, want %d", w.Code, http.StatusRequestEntityTooLarge)
	}
}

// At debug level the payload is logged as embedded JSON, not as a string.
func TestConsumeHandlerDebugLogsPayload(t *testing.T) {
	var logs bytes.Buffer
	previous := slog.Default()
	slog.SetDefault(slog.New(slog.NewJSONHandler(&logs, &slog.HandlerOptions{Level: slog.LevelDebug})))
	defer slog.SetDefault(previous)

	r := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(`{"hello": "world"}`))
	r.Header.Set("Content-Type", "application/json")
	ConsumeHandler(DefaultMaxBodyBytes).ServeHTTP(httptest.NewRecorder(), r)

	var entry struct {
		Msg     string
		Payload map[string]string
	}
	if err := json.Unmarshal(logs.Bytes(), &entry); err != nil {
		t.Fatalf("log entry %q is not JSON: %v", logs.String(), err)
	}
	if entry.Msg != "Payload received" || entry.Payload["hello"] != "world" {
		t.Errorf("log entry = %s", logs.String())
	}
}

// The consumer and metrics servers must not leak each other's endpoints.
func TestMuxesAreSeparate(t *testing.T) {
	get := func(h http.Handler, path string) int {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest(http.MethodGet, path, nil))
		return w.Code
	}

	consume := ConsumeMux(DefaultMaxBodyBytes)
	metrics := MetricsMux(false)

	if code := get(consume, "/metrics"); code != http.StatusMethodNotAllowed {
		t.Errorf("consumer GET /metrics = %d, want %d", code, http.StatusMethodNotAllowed)
	}
	if code := get(metrics, "/"); code != http.StatusNotFound {
		t.Errorf("metrics GET / = %d, want %d", code, http.StatusNotFound)
	}
	if code := get(metrics, "/healthz"); code != http.StatusOK {
		t.Errorf("metrics GET /healthz = %d, want %d", code, http.StatusOK)
	}
	if code := get(metrics, "/debug/pprof/"); code != http.StatusNotFound {
		t.Errorf("metrics GET /debug/pprof/ with pprof disabled = %d, want %d", code, http.StatusNotFound)
	}
	if code := get(MetricsMux(true), "/debug/pprof/"); code != http.StatusOK {
		t.Errorf("metrics GET /debug/pprof/ with pprof enabled = %d, want %d", code, http.StatusOK)
	}
}

func benchmarkPayload() []byte {
	var b strings.Builder
	b.WriteString(`{"items":[`)
	for i := 0; i < 200; i++ {
		if i > 0 {
			b.WriteString(",")
		}
		b.WriteString(`{"id":12345,"name":"specimen item","tags":["a","b","c"],"value":3.14159,"ok":true}`)
	}
	b.WriteString(`]}`)
	return []byte(b.String())
}

func BenchmarkConsume(b *testing.B) {
	handler := ConsumeHandler(DefaultMaxBodyBytes)
	body := benchmarkPayload()
	b.SetBytes(int64(len(body)))
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		r := httptest.NewRequest(http.MethodPost, "/", bytes.NewReader(body))
		r.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, r)
		if w.Code != http.StatusCreated {
			b.Fatalf("status = %d", w.Code)
		}
	}
}
