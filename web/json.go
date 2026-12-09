// Package web is how every route answers: JSON, and a sentence when something is wrong.
package web

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5/middleware"
)

// Reply sends a value as JSON.
func Reply(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(value); err != nil {
		slog.Warn("the answer didn't get through", "error", err)
	}
}

// Refuse says no, and why, in a sentence for the person who asked.
func Refuse(w http.ResponseWriter, status int, why string) {
	Reply(w, status, map[string]string{"error": why})
}

// Fail is for our own mistakes: the log gets the error, the caller gets an apology.
func Fail(w http.ResponseWriter, r *http.Request, err error) {
	slog.ErrorContext(r.Context(), "failed", "path", r.URL.Path, "error", err)
	Refuse(w, http.StatusInternalServerError, "Something went wrong in the loft.")
}

// List answers with everything a query finds.
func List[T any](find func(context.Context) ([]T, error)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		all, err := find(r.Context())
		if err != nil {
			Fail(w, r, err)
			return
		}
		Reply(w, http.StatusOK, all)
	}
}

// Log writes a line for each request. Never its body: letters are private.
func Log(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		seen := middleware.NewWrapResponseWriter(w, r.ProtoMajor)
		start := time.Now()
		next.ServeHTTP(seen, r)
		slog.InfoContext(r.Context(), r.Method+" "+r.URL.Path, "status", seen.Status(), "took", time.Since(start))
	})
}
