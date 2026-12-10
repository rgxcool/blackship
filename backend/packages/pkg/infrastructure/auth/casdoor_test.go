package auth

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"math/big"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"models"

	"github.com/casdoor/casdoor-go-sdk/casdoorsdk"
	"github.com/golang-jwt/jwt/v4"
)

const (
	testOrg      = "astergaze"
	testClientID = "test-client"
	testGroup    = "centralize-directory"
)

// newTestClient returns a Casdoor client that trusts tokens signed by the returned key.
func newTestClient(t *testing.T) (*casdoorsdk.Client, *rsa.PrivateKey) {
	t.Helper()
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	tmpl := &x509.Certificate{
		SerialNumber: big.NewInt(1),
		Subject:      pkix.Name{CommonName: "test"},
		NotBefore:    time.Now().Add(-time.Hour),
		NotAfter:     time.Now().Add(time.Hour),
	}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, &key.PublicKey, key)
	if err != nil {
		t.Fatal(err)
	}
	cert := string(pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der}))
	return casdoorsdk.NewClient("http://casdoor.test", testClientID, "secret", cert, testOrg, "app"), key
}

func signToken(t *testing.T, key *rsa.PrivateKey, user casdoorsdk.User) string {
	t.Helper()
	claims := casdoorsdk.Claims{
		User:      user,
		TokenType: "access-token",
		RegisteredClaims: jwt.RegisteredClaims{
			Audience:  []string{testClientID},
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour)),
		},
	}
	token, err := jwt.NewWithClaims(jwt.SigningMethodRS256, claims).SignedString(key)
	if err != nil {
		t.Fatal(err)
	}
	return token
}

func TestHandlerAttachesActorName(t *testing.T) {
	client, key := newTestClient(t)
	member := []string{testOrg + "/" + testGroup}

	cases := []struct {
		name     string
		user     casdoorsdk.User
		wantCode int
		wantName string
	}{
		{"display name wins", casdoorsdk.User{Owner: testOrg, Name: "krischal", DisplayName: "Krischal Pote", Email: "k@x.com", Groups: member}, 200, "Krischal Pote"},
		{"falls back to username", casdoorsdk.User{Owner: testOrg, Name: "krischal", Email: "k@x.com", Groups: member}, 200, "krischal"},
		{"falls back to email", casdoorsdk.User{Owner: testOrg, Email: "k@x.com", Groups: member}, 200, "k@x.com"},
		{"not in group is rejected", casdoorsdk.User{Owner: testOrg, Name: "outsider"}, 401, ""},
		{"other org is rejected", casdoorsdk.User{Owner: "other", Name: "x", Groups: member}, 401, ""},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var gotName string
			mux := http.NewServeMux()
			mux.HandleFunc("POST /api/v1/update-university", func(w http.ResponseWriter, r *http.Request) {
				gotName = models.ActorName(r.Context())
			})

			req := httptest.NewRequest("POST", "/api/v1/update-university", nil)
			req.Header.Set("Authorization", "Bearer "+signToken(t, key, tc.user))
			rec := httptest.NewRecorder()
			Handler(client, testGroup, mux, nil).ServeHTTP(rec, req)

			if rec.Code != tc.wantCode {
				t.Fatalf("status = %d, want %d (%s)", rec.Code, tc.wantCode, rec.Body.String())
			}
			if gotName != tc.wantName {
				t.Fatalf("actor name = %q, want %q", gotName, tc.wantName)
			}
		})
	}
}

func TestHandlerRejectsMissingToken(t *testing.T) {
	client, _ := newTestClient(t)
	rec := httptest.NewRecorder()
	Handler(client, testGroup, http.NewServeMux(), nil).ServeHTTP(rec, httptest.NewRequest("GET", "/api/v1/filter-universities", nil))
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want 401", rec.Code)
	}
}
