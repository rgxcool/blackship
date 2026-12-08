package privateagentlink

import (
	"net/http"
	"net/http/httputil"
	"net/url"
)

var agentLinkRoutes = []string{
	"POST /api/v1/god/agent-link/issue-key",
	"POST /api/v1/god/agent-link/redeem-key",
	"POST /api/v1/god/agent-link/set-status",
	"GET /api/v1/god/agent-link/mine",
}

func RegisterAgentLinkProxy(mux *http.ServeMux, god *url.URL) {
	proxy := &httputil.ReverseProxy{
		Rewrite: func(r *httputil.ProxyRequest) {
			r.SetURL(god)
			r.Out.Header.Del("Cookie")
		},
	}

	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("X-God-Tenant-Id") == "" || r.Header.Get("Authorization") == "" {
			http.Error(w, "registry id and secret are required", http.StatusUnauthorized)
			return
		}
		proxy.ServeHTTP(w, r)
	})

	for _, route := range agentLinkRoutes {
		mux.Handle(route, handler)
	}
}
