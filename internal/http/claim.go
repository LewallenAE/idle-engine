package httpapi

import (
	"context"
	"net/http"
	"strconv"
	"time"
)

func NewClaimMux(handler http.HandlerFunc) *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /claims/{id}", handler)
	return mux
}

func NewClaimHandler(apply func(context.Context, int64, string) error) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
		key := r.Header.Get("Idempotency-Key")
		if err != nil || id <= 0 || key == "" || len(key) > 128 {
			http.Error(w, "invalid claim", http.StatusBadRequest)
			return
		}
		ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
		defer cancel()
		if err := apply(ctx, id, key); err != nil {
			http.Error(w, "claim failed", http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}
}
