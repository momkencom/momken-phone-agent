package identity

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"math/big"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"
)

func TestAuthorizationURLCarriesOIDCSecurityParameters(t *testing.T) {
	var srv *httptest.Server
	mux := http.NewServeMux()
	mux.HandleFunc("/.well-known/openid-configuration", func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(Discovery{Issuer: srv.URL, AuthorizationEndpoint: srv.URL + "/authorize", TokenEndpoint: srv.URL + "/token", JWKSURI: srv.URL + "/keys", TokenAuthMethods: []string{"client_secret_basic"}, CodeChallengeMethods: []string{"S256"}})
	})
	srv = httptest.NewServer(mux)
	defer srv.Close()
	client, err := New(context.Background(), Config{Issuer: srv.URL, ClientID: "client-1", ClientSecret: "secret", RedirectURL: "https://phone.example.test/identity/callback"}, srv.Client())
	if err != nil {
		t.Fatal(err)
	}
	raw, err := client.AuthorizationURL("state-value", "nonce-value", "E9Melhoa2OwvFrEMTJguCHaoeK1t8URWbuGJSstw-cM")
	if err != nil {
		t.Fatal(err)
	}
	u, err := url.Parse(raw)
	if err != nil {
		t.Fatal(err)
	}
	q := u.Query()
	for key, want := range map[string]string{"client_id": "client-1", "response_type": "code", "redirect_uri": "https://phone.example.test/identity/callback", "scope": "openid email", "state": "state-value", "nonce": "nonce-value", "code_challenge": "E9Melhoa2OwvFrEMTJguCHaoeK1t8URWbuGJSstw-cM", "code_challenge_method": "S256"} {
		if got := q.Get(key); got != want {
			t.Errorf("%s = %q, want %q", key, got, want)
		}
	}
}

func TestNewRejectsDiscoveryIssuerMismatch(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(Discovery{Issuer: "https://attacker.example", AuthorizationEndpoint: "https://attacker.example/a", TokenEndpoint: "https://attacker.example/t", JWKSURI: "https://attacker.example/k", TokenAuthMethods: []string{"client_secret_basic"}, CodeChallengeMethods: []string{"S256"}})
	}))
	defer srv.Close()
	if _, err := New(context.Background(), Config{Issuer: srv.URL, ClientID: "client", ClientSecret: "secret", RedirectURL: "https://phone.example/callback"}, srv.Client()); err == nil {
		t.Fatal("issuer mismatch must be rejected")
	}
}

func TestVerifyIDTokenRequiresValidSignatureAudienceAndNonce(t *testing.T) {
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	var srv *httptest.Server
	mux := http.NewServeMux()
	mux.HandleFunc("/.well-known/openid-configuration", func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(Discovery{Issuer: srv.URL, AuthorizationEndpoint: srv.URL + "/authorize", TokenEndpoint: srv.URL + "/token", JWKSURI: srv.URL + "/keys", TokenAuthMethods: []string{"client_secret_basic"}, CodeChallengeMethods: []string{"S256"}})
	})
	mux.HandleFunc("/keys", func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{"keys": []any{map[string]any{"kty": "EC", "crv": "P-256", "kid": "key-1", "use": "sig", "alg": "ES256", "x": b64Int(key.X), "y": b64Int(key.Y)}}})
	})
	srv = httptest.NewServer(mux)
	defer srv.Close()
	client, err := New(context.Background(), Config{Issuer: srv.URL, ClientID: "client-1", ClientSecret: "secret", RedirectURL: "https://phone.example/callback"}, srv.Client())
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now().Unix()
	claims := map[string]any{"iss": srv.URL, "sub": "user-123", "aud": "client-1", "exp": now + 300, "iat": now, "nonce": "nonce-1", "email": "person@example.test", "email_verified": true}
	token := signedToken(t, key, claims)
	got, err := client.VerifyIDToken(context.Background(), token, "nonce-1")
	if err != nil {
		t.Fatal(err)
	}
	if got.Subject != "user-123" || got.Email != "person@example.test" || !got.EmailVerified {
		t.Fatalf("unexpected claims: %#v", got)
	}
	if _, err := client.VerifyIDToken(context.Background(), token, "wrong-nonce"); err == nil {
		t.Fatal("wrong nonce must be rejected")
	}
	claims["aud"] = "another-client"
	if _, err := client.VerifyIDToken(context.Background(), signedToken(t, key, claims), "nonce-1"); err == nil {
		t.Fatal("wrong audience must be rejected")
	}
}

func TestExchangeLoadsVerifiedProfileFromUserInfoWhenIDTokenOmitsEmail(t *testing.T) {
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	var srv *httptest.Server
	mux := http.NewServeMux()
	mux.HandleFunc("/.well-known/openid-configuration", func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(Discovery{Issuer: srv.URL, AuthorizationEndpoint: srv.URL + "/authorize", TokenEndpoint: srv.URL + "/token", UserInfoEndpoint: srv.URL + "/userinfo", JWKSURI: srv.URL + "/keys", TokenAuthMethods: []string{"client_secret_basic"}, CodeChallengeMethods: []string{"S256"}})
	})
	mux.HandleFunc("/keys", func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{"keys": []any{map[string]any{"kty": "EC", "crv": "P-256", "kid": "key-1", "use": "sig", "alg": "ES256", "x": b64Int(key.X), "y": b64Int(key.Y)}}})
	})
	srv = httptest.NewServer(mux)
	defer srv.Close()
	now := time.Now().Unix()
	idToken := signedToken(t, key, map[string]any{"iss": srv.URL, "sub": "user-123", "aud": "client-1", "exp": now + 300, "iat": now, "nonce": "nonce-1"})
	mux.HandleFunc("/token", func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Errorf("parse token request: %v", err)
		}
		if r.Form.Get("code") != "opaque-jwe-code" || r.Form.Get("code_verifier") != strings.Repeat("v", 43) {
			t.Errorf("unexpected token request: %v", r.Form)
		}
		_ = json.NewEncoder(w).Encode(TokenResponse{IDToken: idToken, AccessToken: "access-token", TokenType: "Bearer", ExpiresIn: 300})
	})
	mux.HandleFunc("/userinfo", func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer access-token" {
			t.Errorf("userinfo authorization header missing")
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"sub": "user-123", "email": "owner@example.test", "email_verified": true})
	})
	client, err := New(context.Background(), Config{Issuer: srv.URL, ClientID: "client-1", ClientSecret: "secret", RedirectURL: "https://phone.example.test/identity/callback"}, srv.Client())
	if err != nil {
		t.Fatal(err)
	}
	got, err := client.Exchange(context.Background(), "opaque-jwe-code", strings.Repeat("v", 43), "nonce-1")
	if err != nil {
		t.Fatal(err)
	}
	if got.Subject != "user-123" || got.Email != "owner@example.test" || !got.EmailVerified {
		t.Fatalf("unexpected profile: %#v", got)
	}
}

func TestUserInfoSubjectMustMatchIDTokenSubject(t *testing.T) {
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	var srv *httptest.Server
	mux := http.NewServeMux()
	mux.HandleFunc("/.well-known/openid-configuration", func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(Discovery{Issuer: srv.URL, AuthorizationEndpoint: srv.URL + "/authorize", TokenEndpoint: srv.URL + "/token", UserInfoEndpoint: srv.URL + "/userinfo", JWKSURI: srv.URL + "/keys", TokenAuthMethods: []string{"client_secret_basic"}, CodeChallengeMethods: []string{"S256"}})
	})
	mux.HandleFunc("/keys", func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{"keys": []any{map[string]any{"kty": "EC", "crv": "P-256", "kid": "key-1", "use": "sig", "alg": "ES256", "x": b64Int(key.X), "y": b64Int(key.Y)}}})
	})
	srv = httptest.NewServer(mux)
	defer srv.Close()
	now := time.Now().Unix()
	mux.HandleFunc("/token", func(w http.ResponseWriter, r *http.Request) {
		id := signedToken(t, key, map[string]any{"iss": srv.URL, "sub": "subject-a", "aud": "client-1", "exp": now + 300, "iat": now, "nonce": "nonce-1"})
		_ = json.NewEncoder(w).Encode(TokenResponse{IDToken: id, AccessToken: "access-token"})
	})
	mux.HandleFunc("/userinfo", func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{"sub": "subject-b", "email": "owner@example.test", "email_verified": true})
	})
	client, err := New(context.Background(), Config{Issuer: srv.URL, ClientID: "client-1", ClientSecret: "secret", RedirectURL: "https://phone.example.test/identity/callback"}, srv.Client())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := client.Exchange(context.Background(), "code", strings.Repeat("v", 43), "nonce-1"); err == nil {
		t.Fatal("userinfo subject mismatch must be rejected")
	}
}

func b64Int(v *big.Int) string {
	b := make([]byte, 32)
	v.FillBytes(b)
	return base64.RawURLEncoding.EncodeToString(b)
}
func signedToken(t *testing.T, key *ecdsa.PrivateKey, claims map[string]any) string {
	t.Helper()
	header, _ := json.Marshal(map[string]string{"alg": "ES256", "kid": "key-1", "typ": "JWT"})
	payload, _ := json.Marshal(claims)
	input := base64.RawURLEncoding.EncodeToString(header) + "." + base64.RawURLEncoding.EncodeToString(payload)
	h := sha256.Sum256([]byte(input))
	r, s, err := ecdsa.Sign(rand.Reader, key, h[:])
	if err != nil {
		t.Fatal(err)
	}
	sig := make([]byte, 64)
	r.FillBytes(sig[:32])
	s.FillBytes(sig[32:])
	return input + "." + base64.RawURLEncoding.EncodeToString(sig)
}

func TestAuthorizationURLRejectsMissingState(t *testing.T) {
	client := &Client{config: Config{ClientID: "client", RedirectURL: "https://phone.example/callback"}, discovery: Discovery{AuthorizationEndpoint: "https://identity.example/authorize"}}
	if _, err := client.AuthorizationURL("", "nonce", strings.Repeat("a", 43)); err == nil {
		t.Fatal("empty state must be rejected")
	}
	_ = fmt.Sprintf("%v", client)
}
