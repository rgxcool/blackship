package privateagentlink

import (
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestAgentLinkProxy(t *testing.T) {
	god := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		_, _ = io.WriteString(w, strings.Join([]string{
			r.URL.RequestURI(), r.Header.Get("X-God-Tenant-Id"), r.Header.Get("Authorization"),
			r.Header.Get("Cookie"), string(body),
		}, "|"))
	}))
	defer god.Close()

	target, err := url.Parse(god.URL)
	require.NoError(t, err)
	mux := http.NewServeMux()
	RegisterAgentLinkProxy(mux, target)

	call := func(method, path, tenant string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(method, path, strings.NewReader("{}"))
		req.Header.Set("Authorization", "Bearer secret")
		req.Header.Set("Cookie", "session=x")
		if tenant != "" {
			req.Header.Set("X-God-Tenant-Id", tenant)
		}
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, req)
		return rec
	}

	ok := call("POST", "/api/v1/god/agent-link/redeem-key", "kef")
	assert.Equal(t, "/api/v1/god/agent-link/redeem-key|kef|Bearer secret||{}", ok.Body.String())

	assert.Equal(t, http.StatusUnauthorized, call("POST", "/api/v1/god/agent-link/redeem-key", "").Code)
	assert.Equal(t, http.StatusNotFound, call("POST", "/api/v1/god/link-agent-to-crm", "kef").Code)
}
