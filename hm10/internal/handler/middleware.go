package handler

import (
	"bytes"
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"runtime/debug"
	"sync/atomic"
	"time"
)

type requestIDKey struct{}

var sequence atomic.Uint64

func requestID(r *http.Request) string {
	id, _ := r.Context().Value(requestIDKey{}).(string)
	return id
}

type statusWriter struct {
	http.ResponseWriter
	status int
}

func (w *statusWriter) WriteHeader(code int) {
	if w.status != 0 {
		return
	}
	w.status = code
	w.ResponseWriter.WriteHeader(code)
}

func (w *statusWriter) Write(b []byte) (int, error) {
	if w.status == 0 {
		w.WriteHeader(http.StatusOK)
	}
	return w.ResponseWriter.Write(b)
}

func requestLoggingMiddleware(logger *slog.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			start := time.Now()
			id := fmt.Sprintf("%d-%d", start.UnixNano(), sequence.Add(1))
			r = r.WithContext(context.WithValue(r.Context(), requestIDKey{}, id))
			w.Header().Set("X-Request-ID", id)
			sw := &statusWriter{ResponseWriter: w}
			defer func() {
				status := sw.status
				if status == 0 {
					status = http.StatusOK
				}
				logger.Info("request", "method", r.Method, "path", r.URL.Path, "status", status,
					"duration", time.Since(start), "request_id", id)
			}()
			next.ServeHTTP(sw, r)
		})
	}
}

// Buffer ordinary JSON responses so a panic never leaks a partial body.
type bufferedWriter struct {
	header http.Header
	body   bytes.Buffer
	status int
}

func (w *bufferedWriter) Header() http.Header { return w.header }
func (w *bufferedWriter) WriteHeader(code int) {
	if w.status == 0 {
		w.status = code
	}
}
func (w *bufferedWriter) Write(b []byte) (int, error) {
	if w.status == 0 {
		w.status = http.StatusOK
	}
	return w.body.Write(b)
}

func recoveryMiddleware(logger *slog.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			b := &bufferedWriter{header: make(http.Header)}
			defer func() {
				if p := recover(); p != nil {
					logger.Error("panic", "request_id", requestID(r), "panic", p, "stack", string(debug.Stack()))
					writeError(w, 500, "INTERNAL_ERROR", "internal server error")
				}
			}()
			next.ServeHTTP(b, r)
			for k, v := range b.header {
				w.Header()[k] = v
			}
			if b.status == 0 {
				b.status = http.StatusOK
			}
			w.WriteHeader(b.status)
			_, _ = w.Write(b.body.Bytes())
		})
	}
}
