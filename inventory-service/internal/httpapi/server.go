// Package httpapi exposes the inventory store over a JSON REST API.
package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"time"

	"github.com/ChumelRamirez/stockroom/inventory-service/internal/product"
)

type Server struct {
	store product.Store
	log   *slog.Logger
}

func New(store product.Store, log *slog.Logger) *Server {
	return &Server{store: store, log: log}
}

// Handler returns the routes, using Go 1.22+ method and path patterns.
func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})
	mux.HandleFunc("GET /readyz", s.ready)
	mux.HandleFunc("GET /api/products", s.list)
	mux.HandleFunc("POST /api/products", s.create)
	mux.HandleFunc("GET /api/products/{id}", s.get)
	mux.HandleFunc("PUT /api/products/{id}", s.update)
	mux.HandleFunc("DELETE /api/products/{id}", s.delete)
	mux.HandleFunc("POST /api/products/{id}/reserve", s.adjust(s.store.Reserve))
	mux.HandleFunc("POST /api/products/{id}/release", s.adjust(s.store.Release))
	return s.logRequests(mux)
}

// ready reports whether MongoDB is reachable. Kubernetes uses it as the
// readiness probe, so traffic only reaches pods that can serve it.
func (s *Server) ready(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
	defer cancel()
	if err := s.store.Ping(ctx); err != nil {
		writeError(w, http.StatusServiceUnavailable, "database unavailable")
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ready"})
}

func (s *Server) list(w http.ResponseWriter, r *http.Request) {
	items, err := s.store.List(r.Context())
	if err != nil {
		s.fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, items)
}

func (s *Server) get(w http.ResponseWriter, r *http.Request) {
	p, err := s.store.Get(r.Context(), r.PathValue("id"))
	if err != nil {
		s.fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, p)
}

func (s *Server) create(w http.ResponseWriter, r *http.Request) {
	var p product.Product
	if !decode(w, r, &p) {
		return
	}
	if err := p.Validate(); err != nil {
		s.fail(w, err)
		return
	}
	created, err := s.store.Create(r.Context(), p)
	if err != nil {
		s.fail(w, err)
		return
	}
	w.Header().Set("Location", "/api/products/"+created.ID)
	writeJSON(w, http.StatusCreated, created)
}

func (s *Server) update(w http.ResponseWriter, r *http.Request) {
	var p product.Product
	if !decode(w, r, &p) {
		return
	}
	p.ID = r.PathValue("id")
	if err := p.Validate(); err != nil {
		s.fail(w, err)
		return
	}
	updated, err := s.store.Update(r.Context(), p)
	if err != nil {
		s.fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, updated)
}

func (s *Server) delete(w http.ResponseWriter, r *http.Request) {
	if err := s.store.Delete(r.Context(), r.PathValue("id")); err != nil {
		s.fail(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

type quantityRequest struct {
	Quantity int64 `json:"quantity"`
}

func (s *Server) adjust(op func(context.Context, string, int64) (product.Product, error)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req quantityRequest
		if !decode(w, r, &req) {
			return
		}
		if req.Quantity <= 0 {
			s.fail(w, product.ValidationError{Field: "quantity", Msg: "must be positive"})
			return
		}
		p, err := op(r.Context(), r.PathValue("id"), req.Quantity)
		if err != nil {
			s.fail(w, err)
			return
		}
		writeJSON(w, http.StatusOK, p)
	}
}

// fail maps domain errors to HTTP status codes.
func (s *Server) fail(w http.ResponseWriter, err error) {
	var verr product.ValidationError
	switch {
	case errors.As(err, &verr):
		writeError(w, http.StatusBadRequest, err.Error())
	case errors.Is(err, product.ErrNotFound):
		writeError(w, http.StatusNotFound, err.Error())
	case errors.Is(err, product.ErrDuplicateSKU), errors.Is(err, product.ErrInsufficientStock):
		writeError(w, http.StatusConflict, err.Error())
	default:
		s.log.Error("request failed", "err", err)
		writeError(w, http.StatusInternalServerError, "internal error")
	}
}

func decode(w http.ResponseWriter, r *http.Request, v any) bool {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(v); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON body: "+err.Error())
		return false
	}
	return true
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}

type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (r *statusRecorder) WriteHeader(code int) {
	r.status = code
	r.ResponseWriter.WriteHeader(code)
}

func (s *Server) logRequests(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		rec := &statusRecorder{ResponseWriter: w, status: http.StatusOK}
		next.ServeHTTP(rec, r)
		if r.URL.Path == "/healthz" || r.URL.Path == "/readyz" {
			return
		}
		s.log.Info("http", "method", r.Method, "path", r.URL.Path,
			"status", rec.status, "duration", time.Since(start).String())
	})
}
