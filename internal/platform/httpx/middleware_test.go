package httpx_test

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/jupitters/go-payments/internal/platform/httpx"
	"github.com/jupitters/go-payments/internal/platform/logging"
)

func TestRequestID(t *testing.T) {
	tests := []struct {
		name, header string
		keep         bool
	}{
		{"generated when missing", "", false},
		{"kept when valid", "chekcout-7f3a", true},
		{"replaced when invalid", "bad id\nlevel=ERROR", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var seen string
			h := httpx.RequestID(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				seen = httpx.RequestIDFrom(r.Context())
			}))
			req := httptest.NewRequest("GET", "/", nil)
			req.Header.Set(httpx.RequestIDHeader, tt.header)
			rr := httptest.NewRecorder()
			h.ServeHTTP(rr, req)

			got := rr.Header().Get(httpx.RequestIDHeader)
			if got == "" || got != seen {
				t.Fatalf("resopnse id %q, handler saw %q: want the same, non-empty ID", got, seen)
			}
			if (got == tt.header) != tt.keep {
				t.Errorf("ID = %q for header %q, keep = %v", got, tt.header, tt.keep)
			}
		})
	}
}

func newLogger(buf *bytes.Buffer) *slog.Logger {
	return logging.New(buf, logging.Options{Service: "test", Format: "json"})
}

func TestAccessLog(t *testing.T) {
	var buf bytes.Buffer
	h := httpx.Chain(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusTeapot)
		w.Write([]byte("short and stout"))
	}), httpx.RequestID, httpx.AccessLog(newLogger(&buf)))

	req := httptest.NewRequest("GET", "/teapot", nil)
	req.Header.Set(httpx.RequestIDHeader, "req-1")
	h.ServeHTTP(httptest.NewRecorder(), req)

	var line map[string]any
	if err := json.Unmarshal(buf.Bytes(), &line); err != nil {
		t.Fatalf("want one JSON log line, got %q: %v", buf.String(), err)
	}
	want := map[string]any{
		"msg": "request", "service": "test", "request_id": "req-1", "method": "GET", "path": "/teapot",
		"status": 418.0, "bytes": 15.0,
	}

	for k, v := range want {
		if line[k] != v {
			t.Errorf("log %s = %v, want %v", k, line[k], v)
		}
	}
}
