package http

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strconv"
	"time"

	"github.com/unfadingdawn/go-course/internal/domain"
	"github.com/unfadingdawn/go-course/internal/usecase"
)

type Handler struct {
	usecase          usecase.MovieUseCase
	search           usecase.SearchUseCase
	operationTimeout time.Duration
}

func NewHandler(uc usecase.MovieUseCase, search usecase.SearchUseCase, operationTimeout time.Duration) *Handler {
	return &Handler{usecase: uc, search: search, operationTimeout: operationTimeout}
}

func (h *Handler) LoadMovies(w http.ResponseWriter, r *http.Request) {
	from, err := strconv.Atoi(r.URL.Query().Get("from"))
	if err != nil {
		http.Error(w, "invalid from parameter", http.StatusBadRequest)
		return
	}
	to, err := strconv.Atoi(r.URL.Query().Get("to"))
	if err != nil {
		http.Error(w, "invalid to parameter", http.StatusBadRequest)
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), h.operationTimeout)
	defer cancel()
	result, err := h.usecase.LoadMovies(ctx, from, to)
	if err != nil {
		writeUpstreamError(w, err)
		return
	}

	// A missing ID is not a storage failure. HTTP returns the available movies
	// as an array, while the shared use case retains errors for the gRPC API.
	failures := make([]domain.MovieLoadError, 0, len(result.Errors))
	for _, failure := range result.Errors {
		if !errors.Is(failure.Err, domain.ErrMovieNotFound) {
			failures = append(failures, failure)
		}
	}
	result.Errors = failures

	w.Header().Set("Content-Type", "application/json")
	var body any = result.Movies
	statusCode := http.StatusOK
	if len(result.Errors) > 0 {
		body = result
		statusCode = http.StatusBadGateway
		for _, failure := range result.Errors {
			if failure.Code == "deadline_exceeded" {
				statusCode = http.StatusGatewayTimeout
				break
			}
		}
	}
	w.WriteHeader(statusCode)
	if err := json.NewEncoder(w).Encode(body); err != nil {
		log.Printf("failed to encode response: %v", err)
	}
}

func (h *Handler) LastMovie(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), h.operationTimeout)
	defer cancel()
	movie, err := h.usecase.GetLastMovie(ctx)
	if err != nil {
		writeUpstreamError(w, err)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	if err := json.NewEncoder(w).Encode(movie); err != nil {
		log.Printf("failed to encode response: %v", err)
	}
}

func writeUpstreamError(w http.ResponseWriter, err error) {
	log.Printf("HTTP movie request failed: %v", err)
	switch {
	case errors.Is(err, context.Canceled):
		return
	case errors.Is(err, context.DeadlineExceeded):
		http.Error(w, "Movie service timed out", http.StatusGatewayTimeout)
	case errors.Is(err, domain.ErrNoMovies):
		http.Error(w, "Films not found", http.StatusNotFound)
	case errors.Is(err, domain.ErrInvalidMoviesRange):
		http.Error(w, "expected 1 <= from <= to", http.StatusBadRequest)
	default:
		http.Error(w, "Movie service request failed", http.StatusBadGateway)
	}
}
