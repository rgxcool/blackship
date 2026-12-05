package server

import (
	"fmt"
	"net/http"
	"time"

	"centralize-directory/packages/pkg/infrastructure/config"
)

func NewServer(cfg *config.Config, mux *http.ServeMux) *http.Server {
	return &http.Server{
		Addr:         fmt.Sprintf(":%s", cfg.AppPort),
		Handler:      cors(cfg.FrontendOrigin, mux),
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  60 * time.Second,
	}
}

// cors lets the frontend origin call the API. It runs before auth because
// preflight requests carry no token.
func cors(origin string, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", origin)
		w.Header().Set("Access-Control-Allow-Headers", "Authorization, Content-Type, X-Enterprise-ID")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS, QUERY")
		if r.Method == http.MethodOptions {
			if mux, ok := next.(*http.ServeMux); ok {
				if _, pattern := mux.Handler(r); pattern != "" {
					next.ServeHTTP(w, r)
					return
				}
			}
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}
