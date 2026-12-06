package http

import (
	"context"
	"log"
	"net/http"
	"time"
)

const readinessTimeout = time.Second

type ReadinessChecker interface {
	Ready(ctx context.Context) error
}

type healthHandler struct {
	checker ReadinessChecker
}

func (h *healthHandler) Live(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	if _, err := w.Write([]byte("ok\n")); err != nil {
		log.Printf("failed to write liveness response: %v", err)
	}
}

func (h *healthHandler) Ready(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), readinessTimeout)
	defer cancel()
	if err := h.checker.Ready(ctx); err != nil {
		log.Printf("readiness check failed: %v", err)
		http.Error(w, "not ready", http.StatusServiceUnavailable)
		return
	}
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	if _, err := w.Write([]byte("ok\n")); err != nil {
		log.Printf("failed to write readiness response: %v", err)
	}
}
