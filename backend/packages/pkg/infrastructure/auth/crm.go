package auth

import (
	"context"
	"crypto/subtle"
	"net/http"
	"net/url"
	"strings"

	"models"
	"pkg/infrastructure/config"

	"gorm.io/gorm"
)

const (
	godTenantHeader  = "X-God-Tenant-Id"
	enterpriseHeader = "X-Enterprise-ID"
	actorNameHeader  = "X-Actor-Name"
	actorEmailHeader = "X-Actor-Email"
	bulkImportHeader = "X-Bulk-Import"
	agentLinkPrefix  = "/api/v1/god/agent-link/"
)

type CrmVerifier struct {
	secret string
	lookup func(ctx context.Context, registryID string) (string, error)
}

type VerifyError struct {
	Status  int
	Message string
}

func (e *VerifyError) Error() string { return e.Message }

func NewCrmVerifier(cfg *config.Config, db *gorm.DB) *CrmVerifier {
	if cfg.CentralDirectorySecret == "" {
		return nil
	}
	lookup := func(ctx context.Context, registryID string) (string, error) {
		var enterpriseID string
		err := db.WithContext(ctx).Table("enterprise").Select("enterprise_id").
			Where("god_registry_id = ? AND status = 'ACTIVE' AND deleted_at IS NULL", registryID).Limit(1).Scan(&enterpriseID).Error
		return enterpriseID, err
	}
	return &CrmVerifier{secret: cfg.CentralDirectorySecret, lookup: lookup}
}

func (v *CrmVerifier) EnterpriseID(ctx context.Context, registryID, authorization string) (string, error) {
	if v == nil {
		return "", &VerifyError{http.StatusUnauthorized, "CENTRAL_DIRECTORY_SECRET is not set on the directory"}
	}
	secret, ok := strings.CutPrefix(authorization, "Bearer ")
	if registryID == "" || !ok || subtle.ConstantTimeCompare([]byte(secret), []byte(v.secret)) != 1 {
		return "", &VerifyError{http.StatusUnauthorized, "the CRM's CENTRAL_DIRECTORY_SECRET does not match the directory's"}
	}
	enterpriseID, err := v.lookup(ctx, registryID)
	if err != nil {
		return "", &VerifyError{http.StatusInternalServerError, "lookup failed"}
	}
	if enterpriseID == "" {
		return "", &VerifyError{http.StatusNotFound, "this company is not onboarded to the central directory"}
	}
	return enterpriseID, nil
}

func (v *CrmVerifier) serveCrm(w http.ResponseWriter, r *http.Request, next http.Handler) {
	if strings.HasPrefix(r.URL.Path, agentLinkPrefix) {
		next.ServeHTTP(w, r)
		return
	}
	id, err := v.EnterpriseID(r.Context(), r.Header.Get(godTenantHeader), r.Header.Get("Authorization"))
	if err != nil {
		WriteVerifyError(w, err)
		return
	}
	r.Header.Set(enterpriseHeader, id)
	actor := models.Actor{Name: unescape(r.Header.Get(actorNameHeader)), Email: unescape(r.Header.Get(actorEmailHeader))}
	actor.BulkImport = r.Header.Get(bulkImportHeader) == "true"
	next.ServeHTTP(w, r.WithContext(models.WithActor(r.Context(), actor)))
}

func unescape(v string) string {
	if s, err := url.QueryUnescape(v); err == nil {
		return strings.TrimSpace(s)
	}
	return ""
}

func WriteVerifyError(w http.ResponseWriter, err error) {
	if ve, ok := err.(*VerifyError); ok {
		http.Error(w, ve.Message, ve.Status)
		return
	}
	http.Error(w, "unauthorized", http.StatusUnauthorized)
}
