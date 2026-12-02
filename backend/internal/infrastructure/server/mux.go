package server

import (
	"net/http"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humago"
)

// NewMux creates the one shared router. Both the auth wrapper and the
// feature modules register their routes on it.
func NewMux() *http.ServeMux {
	return http.NewServeMux()
}

// NewHumaAPI puts Huma on the shared mux. Everything is served under /api,
// which matches the existing /api/signin route.
func NewHumaAPI(mux *http.ServeMux) huma.API {
	cfg := huma.DefaultConfig("Centralize Directory API", "1.0.0")
	return humago.NewWithPrefix(mux, "/api/v1", cfg)
}
