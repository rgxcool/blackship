package auth

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"

	"models"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func newVerifier(enterprises map[string]string) *CrmVerifier {
	return &CrmVerifier{secret: "shared", lookup: func(_ context.Context, registryID string) (string, error) {
		return enterprises[registryID], nil
	}}
}

func statusOf(err error) int {
	if ve, ok := err.(*VerifyError); ok {
		return ve.Status
	}
	return 0
}

func TestEnterpriseIDChecksSharedSecret(t *testing.T) {
	v := newVerifier(map[string]string{"kef": "entkef"})

	id, err := v.EnterpriseID(context.Background(), "kef", "Bearer shared")
	require.NoError(t, err)
	assert.Equal(t, "entkef", id)

	_, err = v.EnterpriseID(context.Background(), "kef", "Bearer wrong")
	assert.Equal(t, http.StatusUnauthorized, statusOf(err))
	_, err = v.EnterpriseID(context.Background(), "", "Bearer shared")
	assert.Equal(t, http.StatusUnauthorized, statusOf(err), "registry id is required")
	_, err = v.EnterpriseID(context.Background(), "nobody", "Bearer shared")
	assert.Equal(t, http.StatusNotFound, statusOf(err), "company not onboarded")

	var unset *CrmVerifier
	_, err = unset.EnterpriseID(context.Background(), "kef", "Bearer shared")
	assert.Equal(t, http.StatusUnauthorized, statusOf(err), "no secret on the directory refuses everyone")
}

func TestHandlerLetsCrmInWithSharedSecret(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/v1/filter-universities", func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.WriteString(w, r.Header.Get(enterpriseHeader))
	})
	mux.HandleFunc("POST /api/v1/god/agent-link/redeem-key", func(w http.ResponseWriter, _ *http.Request) {
		_, _ = io.WriteString(w, "proxied")
	})
	handler := Handler(nil, "directory", mux, newVerifier(map[string]string{"kef": "entkef"}))

	call := func(method, path, secret, enterprise string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(method, path, nil)
		req.Header.Set(godTenantHeader, "kef")
		req.Header.Set("Authorization", "Bearer "+secret)
		if enterprise != "" {
			req.Header.Set(enterpriseHeader, enterprise)
		}
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		return rec
	}

	ok := call("GET", "/api/v1/filter-universities", "shared", "someone-else")
	assert.Equal(t, http.StatusOK, ok.Code)
	assert.Equal(t, "entkef", ok.Body.String(), "spoofed X-Enterprise-ID is overwritten")

	assert.Equal(t, http.StatusUnauthorized, call("GET", "/api/v1/filter-universities", "wrong", "").Code)
	assert.Equal(t, "proxied", call("POST", "/api/v1/god/agent-link/redeem-key", "god-secret", "").Body.String(),
		"agent-link routes are left to GOD's own check")
}

func TestHandlerRecordsCrmUserAsActor(t *testing.T) {
	var got models.Actor
	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/v1/x", func(_ http.ResponseWriter, r *http.Request) { got = models.ActorFrom(r.Context()) })
	handler := Handler(nil, "directory", mux, newVerifier(map[string]string{"kef": "entkef"}))

	req := httptest.NewRequest("POST", "/api/v1/x", nil)
	req.Header.Set(godTenantHeader, "kef")
	req.Header.Set("Authorization", "Bearer shared")
	req.Header.Set(actorNameHeader, url.QueryEscape("Sita Sharma"))
	req.Header.Set(actorEmailHeader, url.QueryEscape("sita@example.com"))
	handler.ServeHTTP(httptest.NewRecorder(), req)

	assert.Equal(t, models.Actor{Name: "Sita Sharma", Email: "sita@example.com"}, got)
}
