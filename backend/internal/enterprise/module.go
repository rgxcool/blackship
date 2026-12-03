package enterprise

import (
	"fmt"
	"log"
	"net/http"
	"net/url"

	"go.uber.org/fx"

	ehttp "centralize-directory/internal/enterprise/adapter/http"
	"centralize-directory/internal/infrastructure/config"
)

var Module = fx.Module("enterprise",
	fx.Invoke(func(cfg *config.Config, mux *http.ServeMux) error {
		if cfg.GodURL == "" {
			log.Println("GOD_URL not set: agent link proxy disabled")
			return nil
		}
		god, err := url.Parse(cfg.GodURL)
		if err != nil || (god.Scheme != "http" && god.Scheme != "https") || god.Host == "" {
			return fmt.Errorf("GOD_URL must be an http(s) URL, got %q", cfg.GodURL)
		}
		ehttp.RegisterAgentLinkProxy(mux, god)
		return nil
	}),
)
