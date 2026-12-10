package auth

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"pkg/infrastructure/config"

	"gorm.io/gorm"
)

const (
	godTenantHeader  = "X-God-Tenant-Id"
	enterpriseHeader = "X-Enterprise-ID"
	agentLinkPrefix  = "/api/v1/god/agent-link/"
	godCacheTTL      = time.Minute
)

type GodVerifier struct {
	god       *url.URL
	lookup    func(ctx context.Context, tenant string) (string, error)
	provision func(ctx context.Context, company GodCompany) error // adds a GOD-approved company the directory lacks
	client    *http.Client
	cache     sync.Map
	now       func() time.Time
}

// GodCompany is GOD's record of a company onboarded into the Central Directory.
type GodCompany struct {
	ID            string `json:"id"`
	Name          string `json:"name"`
	Slug          string `json:"slug"`
	GodRegistryID string `json:"god_registry_id"`
	Status        string `json:"status"`
}

type godCacheEntry struct {
	enterpriseID string
	expires      time.Time
}

type VerifyError struct {
	Status  int
	Message string
}

func (e *VerifyError) Error() string { return e.Message }

func NewGodVerifier(cfg *config.Config, db *gorm.DB) *GodVerifier {
	god, err := url.Parse(cfg.GodURL)
	if cfg.GodURL == "" || err != nil || (god.Scheme != "http" && god.Scheme != "https") || god.Host == "" {
		return nil
	}
	lookup := func(ctx context.Context, tenant string) (string, error) {
		var enterpriseID string
		err := db.WithContext(ctx).Table("enterprise").Select("enterprise_id").
			Where("god_registry_id = ? AND status = 'ACTIVE' AND deleted_at IS NULL", tenant).Limit(1).Scan(&enterpriseID).Error
		return enterpriseID, err
	}
	// GOD owns onboarding, so the directory copies GOD's id, name and slug. A clash on
	// id, slug or registry inserts nothing; the caller's second lookup then reports it.
	provision := func(ctx context.Context, c GodCompany) error {
		return db.WithContext(ctx).Exec(`INSERT INTO enterprise (enterprise_id, name, slug, god_registry_id, status)
			VALUES (?, ?, ?, ?, 'ACTIVE') ON CONFLICT DO NOTHING`, c.ID, c.Name, c.Slug, c.GodRegistryID).Error
	}
	return &GodVerifier{god: god, lookup: lookup, provision: provision, client: &http.Client{Timeout: 8 * time.Second}, now: time.Now}
}

func (v *GodVerifier) EnterpriseID(ctx context.Context, tenant, authorization string) (string, error) {
	if tenant == "" || !strings.HasPrefix(authorization, "Bearer ") {
		return "", &VerifyError{http.StatusUnauthorized, "registry id and secret are required"}
	}
	sum := sha256.Sum256([]byte(authorization))
	key := tenant + ":" + hex.EncodeToString(sum[:])
	if hit, ok := v.cache.Load(key); ok && v.now().Before(hit.(godCacheEntry).expires) {
		return hit.(godCacheEntry).enterpriseID, nil
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, v.god.JoinPath("/api/v1/god/directory-enterprises/mine").String(), nil)
	if err != nil {
		return "", &VerifyError{http.StatusBadRequest, "bad request"}
	}
	req.Header.Set(godTenantHeader, tenant)
	req.Header.Set("Authorization", authorization)
	res, err := v.client.Do(req)
	if err != nil {
		return "", &VerifyError{http.StatusBadGateway, "GOD unavailable"}
	}
	defer func() { _ = res.Body.Close() }()
	switch res.StatusCode {
	case http.StatusOK:
	case http.StatusUnauthorized, http.StatusForbidden:
		return "", &VerifyError{res.StatusCode, "GOD rejected the registry id or secret"}
	default:
		return "", &VerifyError{res.StatusCode, "not onboarded to the directory"}
	}
	var body struct {
		Item GodCompany `json:"item"`
	}
	if json.NewDecoder(io.LimitReader(res.Body, 1<<20)).Decode(&body) != nil || body.Item.GodRegistryID != tenant || body.Item.Status != "ACTIVE" {
		return "", &VerifyError{http.StatusForbidden, "company is not active in the directory"}
	}

	enterpriseID, err := v.lookup(ctx, tenant)
	if err != nil {
		return "", &VerifyError{http.StatusInternalServerError, "lookup failed"}
	}
	if enterpriseID == "" {
		enterpriseID, err = v.provisionFromGod(ctx, body.Item)
		if err != nil {
			return "", err
		}
	}
	v.cache.Store(key, godCacheEntry{enterpriseID: enterpriseID, expires: v.now().Add(godCacheTTL)})
	return enterpriseID, nil
}

// provisionFromGod creates the directory row for a company GOD onboarded, the first
// time that company calls. Its enterprise id is GOD's id, so both systems agree.
func (v *GodVerifier) provisionFromGod(ctx context.Context, company GodCompany) (string, error) {
	if company.ID == "" || company.Name == "" || company.Slug == "" {
		return "", &VerifyError{http.StatusNotFound, "company has no directory enterprise yet"}
	}
	if err := v.provision(ctx, company); err != nil {
		return "", &VerifyError{http.StatusInternalServerError, "could not add the company to the directory"}
	}
	enterpriseID, err := v.lookup(ctx, company.GodRegistryID)
	if err != nil {
		return "", &VerifyError{http.StatusInternalServerError, "lookup failed"}
	}
	if enterpriseID == "" {
		return "", &VerifyError{http.StatusConflict, "the directory already has this company suspended, or another company uses its id or slug"}
	}
	return enterpriseID, nil
}

func (v *GodVerifier) serveGod(w http.ResponseWriter, r *http.Request, next http.Handler) {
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
	next.ServeHTTP(w, r)
}

func WriteVerifyError(w http.ResponseWriter, err error) {
	if ve, ok := err.(*VerifyError); ok {
		http.Error(w, ve.Message, ve.Status)
		return
	}
	http.Error(w, "unauthorized", http.StatusUnauthorized)
}
