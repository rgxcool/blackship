package privateagentlink

import (
	"encoding/json"
	"net/http"

	"pkg/infrastructure/auth"
)

const enterpriseMinePath = "/api/v1/directory/enterprise/mine"

func RegisterEnterpriseResolver(mux *http.ServeMux, verifier *auth.CrmVerifier) {
	mux.HandleFunc("GET "+enterpriseMinePath, func(w http.ResponseWriter, r *http.Request) {
		enterpriseID, err := verifier.EnterpriseID(r.Context(), r.Header.Get("X-God-Tenant-Id"), r.Header.Get("Authorization"))
		if err != nil {
			auth.WriteVerifyError(w, err)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]string{"enterprise_id": enterpriseID})
	})
}
