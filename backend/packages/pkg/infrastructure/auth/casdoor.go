package auth

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"slices"
	"strings"

	"models"
	"pkg/infrastructure/config"

	"github.com/casdoor/casdoor-go-sdk/casdoorsdk"
)

const signinPath = "/api/v1/signin"

func NewClient(cfg *config.Config) *casdoorsdk.Client {
	return casdoorsdk.NewClient(
		cfg.CasdoorEndpoint,
		cfg.CasdoorClientID,
		cfg.CasdoorClientSecret,
		cfg.CasdoorCertificate,
		cfg.CasdoorOrganization,
		cfg.CasdoorApplication,
	)
}

func Handler(client *casdoorsdk.Client, group string, mux *http.ServeMux, crm *CrmVerifier) http.Handler {
	mux.HandleFunc("POST "+signinPath, signin(client, group))

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get(godTenantHeader) != "" {
			crm.serveCrm(w, r, mux)
			return
		}
		if r.URL.Path != signinPath {
			token, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
			if !ok {
				http.Error(w, "unauthorized", http.StatusUnauthorized)
				return
			}
			claims, err := verify(client, group, token)
			if err != nil {
				http.Error(w, "unauthorized", http.StatusUnauthorized)
				return
			}
			r = r.WithContext(models.WithActor(r.Context(), models.Actor{
				Name:    actorName(claims),
				Email:   strings.TrimSpace(claims.Email),
				Avatar:  strings.TrimSpace(claims.Avatar),
				IsAdmin: true,
			}))
		}
		mux.ServeHTTP(w, r)
	})
}

func verify(client *casdoorsdk.Client, group string, token string) (*casdoorsdk.Claims, error) {
	claims, err := client.ParseJwtToken(token)
	if err != nil {
		return nil, err
	}
	if claims.IsRefreshToken() {
		return nil, errors.New("refresh token used as access token")
	}
	if !slices.Contains(claims.Audience, client.ClientId) {
		return nil, errors.New("token issued to another application")
	}
	if claims.Owner != client.OrganizationName {
		return nil, errors.New("user belongs to another organization")
	}
	if !slices.Contains(claims.Groups, client.OrganizationName+"/"+group) {
		return nil, errors.New("user is not in the " + group + " group")
	}
	return claims, nil
}

func actorName(c *casdoorsdk.Claims) string {
	for _, name := range []string{c.DisplayName, c.Name, c.Email} {
		if name = strings.TrimSpace(name); name != "" {
			return name
		}
	}
	return ""
}

func signin(client *casdoorsdk.Client, group string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		code := r.URL.Query().Get("code")
		if code == "" {
			http.Error(w, "code is required", http.StatusBadRequest)
			return
		}

		token, err := client.GetOAuthToken(code, r.URL.Query().Get("state"))
		if err != nil {
			log.Println("casdoor sign-in failed:", err)
			http.Error(w, "sign-in failed", http.StatusUnauthorized)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Cache-Control", "no-store")
		if _, err := verify(client, group, token.AccessToken); err != nil {
			log.Println("casdoor sign-in rejected:", err)
			// Hand the token back only so the browser can end this user's Casdoor
			// session; it is never accepted by this API.
			w.WriteHeader(http.StatusForbidden)
			_ = json.NewEncoder(w).Encode(map[string]string{"logout_token": token.AccessToken})
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]string{"access_token": token.AccessToken})
	}
}
