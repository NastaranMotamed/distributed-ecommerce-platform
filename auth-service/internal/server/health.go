package server

import (
	"context"
	"net/http"
	"time"
)

type Check func(context.Context) error

// Handler checks configured dependencies with a bounded deadline. It never returns their error text.
func healthHandler(checks ...Check) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		defer cancel()
		ok := len(checks) > 0
		for _, check := range checks {
			if check == nil || check(ctx) != nil {
				ok = false
				break
			}
		}
		w.Header().Set("Content-Type", "application/json")
		if !ok {
			w.WriteHeader(http.StatusServiceUnavailable)
			w.Write([]byte(`{"status":"unavailable"}`))
			return
		}
		w.Write([]byte(`{"status":"ok"}`))
	}
}
