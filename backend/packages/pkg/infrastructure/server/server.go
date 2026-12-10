package server

import (
	"fmt"
	"net/http"
	"time"

	"pkg/infrastructure/auth"
	"pkg/infrastructure/config"

	"github.com/casdoor/casdoor-go-sdk/casdoorsdk"
)

func NewServer(cfg *config.Config, mux *http.ServeMux, casdoor *casdoorsdk.Client, god *auth.GodVerifier) *http.Server {
	return &http.Server{
		Addr:         fmt.Sprintf(":%s", cfg.AppPort),
		Handler:      cors(cfg.FrontendOrigin, mux, auth.Handler(casdoor, cfg.CasdoorGroup, mux, god)),
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  60 * time.Second,
	}
}

// cors lets the frontend origin call the API. It runs before auth because
// preflight requests carry no token.
func cors(origin string, mux *http.ServeMux, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", origin)
		w.Header().Set("Access-Control-Allow-Headers", "Authorization, Content-Type, X-Enterprise-ID, X-God-Tenant-Id")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS, QUERY")
		if r.Method == http.MethodOptions {
			if _, pattern := mux.Handler(r); pattern != "" {
				mux.ServeHTTP(w, r)
				return
			}
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}
