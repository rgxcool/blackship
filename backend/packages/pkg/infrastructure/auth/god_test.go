package auth

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func fakeGod(t *testing.T, calls *atomic.Int32) *url.URL {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		assert.Equal(t, "/api/v1/god/directory-enterprises/mine", r.URL.Path)
		if r.Header.Get("Authorization") != "Bearer good" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		tenant := r.Header.Get(godTenantHeader)
		_, _ = io.WriteString(w, `{"item":{"id":"ent-`+tenant+`","name":"KEF","slug":"kef","god_registry_id":"`+tenant+`","status":"ACTIVE"}}`)
	}))
	t.Cleanup(server.Close)
	god, err := url.Parse(server.URL)
	require.NoError(t, err)
	return god
}

// newVerifier keeps enterprises in a map; provision adds GOD's company unless clash is set.
func newVerifier(god *url.URL, enterprises map[string]string) *GodVerifier {
	return &GodVerifier{
		god:    god,
		client: http.DefaultClient,
		now:    time.Now,
		lookup: func(_ context.Context, tenant string) (string, error) { return enterprises[tenant], nil },
		provision: func(_ context.Context, c GodCompany) error {
			if enterprises["clash"] == "" {
				enterprises[c.GodRegistryID] = c.ID
			}
			return nil
		},
	}
}

func statusOf(err error) int {
	var ve *VerifyError
	if errors.As(err, &ve) {
		return ve.Status
	}
	return 0
}

func TestEnterpriseIDVerifiesWithGodAndCaches(t *testing.T) {
	var calls atomic.Int32
	v := newVerifier(fakeGod(t, &calls), map[string]string{"kief": "ent-1"})

	for range 2 {
		id, err := v.EnterpriseID(context.Background(), "kief", "Bearer good")
		require.NoError(t, err)
		assert.Equal(t, "ent-1", id)
	}
	assert.Equal(t, int32(1), calls.Load(), "second call is served from cache")

	_, err := v.EnterpriseID(context.Background(), "kief", "Bearer bad")
	assert.Equal(t, http.StatusUnauthorized, statusOf(err), "a wrong secret never hits the cache")
}

func TestEnterpriseIDRefusals(t *testing.T) {
	var calls atomic.Int32
	v := newVerifier(fakeGod(t, &calls), map[string]string{})

	_, err := v.EnterpriseID(context.Background(), "", "Bearer good")
	assert.Equal(t, http.StatusUnauthorized, statusOf(err))
	_, err = v.EnterpriseID(context.Background(), "kief", "good")
	assert.Equal(t, http.StatusUnauthorized, statusOf(err))
}

// A company GOD onboarded but the directory has never seen gets its row on first call.
func TestEnterpriseIDCreatesCompanyFromGod(t *testing.T) {
	var calls atomic.Int32
	enterprises := map[string]string{}
	v := newVerifier(fakeGod(t, &calls), enterprises)

	id, err := v.EnterpriseID(context.Background(), "kef", "Bearer good")
	require.NoError(t, err)
	assert.Equal(t, "ent-kef", id, "the directory reuses GOD's id")
	assert.Equal(t, "ent-kef", enterprises["kef"])
}

func TestEnterpriseIDReportsClash(t *testing.T) {
	var calls atomic.Int32
	v := newVerifier(fakeGod(t, &calls), map[string]string{"clash": "yes"})

	_, err := v.EnterpriseID(context.Background(), "kef", "Bearer good")
	assert.Equal(t, http.StatusConflict, statusOf(err))
}

func TestHandlerLetsCrmInWithGodCredential(t *testing.T) {
	var calls atomic.Int32
	v := newVerifier(fakeGod(t, &calls), map[string]string{"kief": "ent-1"})
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/v1/filter-universities", func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.WriteString(w, r.Header.Get(enterpriseHeader))
	})
	mux.HandleFunc("POST /api/v1/god/agent-link/redeem-key", func(w http.ResponseWriter, _ *http.Request) {
		_, _ = io.WriteString(w, "proxied")
	})
	handler := Handler(nil, "directory", mux, v)

	call := func(method, path, secret, enterprise string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(method, path, nil)
		req.Header.Set(godTenantHeader, "kief")
		req.Header.Set("Authorization", "Bearer "+secret)
		if enterprise != "" {
			req.Header.Set(enterpriseHeader, enterprise)
		}
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		return rec
	}

	ok := call("GET", "/api/v1/filter-universities", "good", "someone-else")
	assert.Equal(t, http.StatusOK, ok.Code)
	assert.Equal(t, "ent-1", ok.Body.String(), "spoofed X-Enterprise-ID is overwritten")

	assert.Equal(t, http.StatusUnauthorized, call("GET", "/api/v1/filter-universities", "bad", "").Code)

	before := calls.Load()
	proxied := call("POST", "/api/v1/god/agent-link/redeem-key", "anything", "")
	assert.Equal(t, "proxied", proxied.Body.String())
	assert.Equal(t, before, calls.Load(), "agent-link routes are left to GOD's own check")
}
