package privateagentlink

import (
	"fmt"
	"log"
	"net/http"
	"net/url"

	"go.uber.org/fx"

	"pkg/infrastructure/auth"
	"pkg/infrastructure/config"
)

var Module = fx.Module("private_agentlink",
	fx.Invoke(func(cfg *config.Config, mux *http.ServeMux, verifier *auth.CrmVerifier) error {
		if cfg.GodURL == "" {
			log.Println("GOD_URL not set: agent link proxy disabled")
			return nil
		}
		god, err := url.Parse(cfg.GodURL)
		if err != nil || (god.Scheme != "http" && god.Scheme != "https") || god.Host == "" {
			return fmt.Errorf("GOD_URL must be an http(s) URL, got %q", cfg.GodURL)
		}
		RegisterAgentLinkProxy(mux, god)
		RegisterEnterpriseResolver(mux, verifier)
		return nil
	}),
)
