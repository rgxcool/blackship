package privateagentlink

import (
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"time"

	"gorm.io/gorm"
)

const enterpriseMinePath = "/api/v1/directory/enterprise/mine"

func RegisterEnterpriseResolver(mux *http.ServeMux, god *url.URL, db *gorm.DB) {
	client := &http.Client{Timeout: 8 * time.Second}
	mux.HandleFunc("GET "+enterpriseMinePath, func(w http.ResponseWriter, r *http.Request) {
		tenant, auth := r.Header.Get("X-God-Tenant-Id"), r.Header.Get("Authorization")
		if tenant == "" || auth == "" {
			http.Error(w, "registry id and secret are required", http.StatusUnauthorized)
			return
		}
		req, err := http.NewRequestWithContext(r.Context(), http.MethodGet, god.JoinPath("/api/v1/god/directory-enterprises/mine").String(), nil)
		if err != nil {
			http.Error(w, "bad request", http.StatusBadRequest)
			return
		}
		req.Header.Set("X-God-Tenant-Id", tenant)
		req.Header.Set("Authorization", auth)
		res, err := client.Do(req)
		if err != nil {
			http.Error(w, "GOD unavailable", http.StatusBadGateway)
			return
		}
		defer func() { _ = res.Body.Close() }()
		if res.StatusCode != http.StatusOK {
			http.Error(w, "not onboarded to the directory", res.StatusCode)
			return
		}
		var body struct {
			Item struct {
				GodRegistryID string `json:"god_registry_id"`
				Status        string `json:"status"`
			} `json:"item"`
		}
		if json.NewDecoder(io.LimitReader(res.Body, 1<<20)).Decode(&body) != nil || body.Item.GodRegistryID != tenant || body.Item.Status != "ACTIVE" {
			http.Error(w, "company is not active in the directory", http.StatusForbidden)
			return
		}
		var enterpriseID string
		err = db.WithContext(r.Context()).Table("enterprise").Select("enterprise_id").
			Where("god_registry_id = ? AND status = 'ACTIVE' AND deleted_at IS NULL", tenant).Limit(1).Scan(&enterpriseID).Error
		if err != nil {
			http.Error(w, "lookup failed", http.StatusInternalServerError)
			return
		}
		if enterpriseID == "" {
			http.Error(w, "company has no directory enterprise yet", http.StatusNotFound)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]string{"enterprise_id": enterpriseID})
	})
}
