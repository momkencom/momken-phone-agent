package identity

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"math/big"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"
)

type Config struct {
	Issuer       string
	ClientID     string
	ClientSecret string
	RedirectURL  string
}

type Discovery struct {
	Issuer                string   `json:"issuer"`
	AuthorizationEndpoint string   `json:"authorization_endpoint"`
	TokenEndpoint         string   `json:"token_endpoint"`
	UserInfoEndpoint      string   `json:"userinfo_endpoint"`
	JWKSURI               string   `json:"jwks_uri"`
	TokenAuthMethods      []string `json:"token_endpoint_auth_methods_supported"`
	CodeChallengeMethods  []string `json:"code_challenge_methods_supported"`
}

type Claims struct {
	Subject       string
	Email         string
	EmailVerified bool
	ExpiresAt     time.Time
}

type Client struct {
	config    Config
	discovery Discovery
	http      *http.Client
}

func New(ctx context.Context, config Config, httpClient *http.Client) (*Client, error) {
	config.Issuer = strings.TrimRight(strings.TrimSpace(config.Issuer), "/")
	if !validIssuerURL(config.Issuer) || strings.TrimSpace(config.ClientID) == "" || strings.TrimSpace(config.ClientSecret) == "" || !validHTTPSURL(config.RedirectURL) {
		return nil, errors.New("invalid OIDC client configuration")
	}
	if httpClient == nil {
		httpClient = &http.Client{Timeout: 12 * time.Second}
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, config.Issuer+"/.well-known/openid-configuration", nil)
	if err != nil {
		return nil, err
	}
	resp, err := httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("load OIDC discovery: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("OIDC discovery returned HTTP %d", resp.StatusCode)
	}
	var d Discovery
	if err := json.NewDecoder(http.MaxBytesReader(nil, resp.Body, 64*1024)).Decode(&d); err != nil {
		return nil, fmt.Errorf("decode OIDC discovery: %w", err)
	}
	if strings.TrimRight(d.Issuer, "/") != config.Issuer || !trustedEndpoint(d.AuthorizationEndpoint, config.Issuer) || !trustedEndpoint(d.TokenEndpoint, config.Issuer) || !trustedEndpoint(d.JWKSURI, config.Issuer) || (d.UserInfoEndpoint != "" && !trustedEndpoint(d.UserInfoEndpoint, config.Issuer)) {
		return nil, errors.New("OIDC discovery issuer or endpoint is not trusted")
	}
	if !contains(d.TokenAuthMethods, "client_secret_basic") || !contains(d.CodeChallengeMethods, "S256") {
		return nil, errors.New("identity provider does not support required client authentication and PKCE")
	}
	return &Client{config: config, discovery: d, http: httpClient}, nil
}

func (c *Client) Issuer() string { return c.config.Issuer }

func contains(values []string, expected string) bool {
	for _, v := range values {
		if v == expected {
			return true
		}
	}
	return false
}

func validHTTPSURL(raw string) bool {
	u, err := url.Parse(raw)
	return err == nil && u.Scheme == "https" && u.Hostname() != "" && u.User == nil && u.RawQuery == "" && u.Fragment == ""
}

func validIssuerURL(raw string) bool {
	if validHTTPSURL(raw) {
		return true
	}
	u, err := url.Parse(raw)
	if err != nil || u.Scheme != "http" || u.User != nil || u.Hostname() == "" || u.RawQuery != "" || u.Fragment != "" {
		return false
	}
	ip := net.ParseIP(u.Hostname())
	return strings.EqualFold(u.Hostname(), "localhost") || (ip != nil && ip.IsLoopback())
}

func trustedEndpoint(raw, issuer string) bool {
	u, err := url.Parse(raw)
	if err != nil || u.Hostname() == "" || u.User != nil || u.Fragment != "" || u.RawQuery != "" {
		return false
	}
	i, _ := url.Parse(issuer)
	if u.Scheme == "https" {
		return strings.EqualFold(u.Hostname(), i.Hostname()) && effectivePort(u) == effectivePort(i)
	}
	ip := net.ParseIP(u.Hostname())
	return u.Scheme == "http" && (strings.EqualFold(u.Hostname(), "localhost") || (ip != nil && ip.IsLoopback()))
}

func effectivePort(u *url.URL) string {
	if p := u.Port(); p != "" {
		return p
	}
	if u.Scheme == "https" {
		return "443"
	}
	return "80"
}

func (c *Client) AuthorizationURL(state, nonce, challenge string) (string, error) {
	if state == "" || nonce == "" || len(challenge) != 43 {
		return "", errors.New("invalid OIDC authorization parameters")
	}
	u, err := url.Parse(c.discovery.AuthorizationEndpoint)
	if err != nil {
		return "", err
	}
	q := u.Query()
	q.Set("client_id", c.config.ClientID)
	q.Set("redirect_uri", c.config.RedirectURL)
	q.Set("response_type", "code")
	q.Set("scope", "openid email")
	q.Set("state", state)
	q.Set("nonce", nonce)
	q.Set("code_challenge", challenge)
	q.Set("code_challenge_method", "S256")
	u.RawQuery = q.Encode()
	return u.String(), nil
}

type TokenResponse struct {
	IDToken      string `json:"id_token"`
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	TokenType    string `json:"token_type"`
	ExpiresIn    int64  `json:"expires_in"`
}

func (c *Client) Exchange(ctx context.Context, code, verifier, nonce string) (Claims, error) {
	if strings.TrimSpace(code) == "" || len(verifier) < 43 || len(verifier) > 128 {
		return Claims{}, errors.New("invalid authorization code exchange parameters")
	}
	form := url.Values{"grant_type": {"authorization_code"}, "code": {code}, "redirect_uri": {c.config.RedirectURL}, "code_verifier": {verifier}}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.discovery.TokenEndpoint, strings.NewReader(form.Encode()))
	if err != nil {
		return Claims{}, err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.SetBasicAuth(c.config.ClientID, c.config.ClientSecret)
	resp, err := c.http.Do(req)
	if err != nil {
		return Claims{}, fmt.Errorf("exchange OIDC authorization code: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return Claims{}, fmt.Errorf("OIDC token endpoint returned HTTP %d", resp.StatusCode)
	}
	var tokens TokenResponse
	if err := json.NewDecoder(http.MaxBytesReader(nil, resp.Body, 64*1024)).Decode(&tokens); err != nil {
		return Claims{}, fmt.Errorf("decode OIDC token response: %w", err)
	}
	if tokens.IDToken == "" {
		return Claims{}, errors.New("OIDC token response did not include an ID token")
	}
	claims, err := c.VerifyIDToken(ctx, tokens.IDToken, nonce)
	if err != nil {
		return Claims{}, err
	}
	if claims.Email != "" && claims.EmailVerified {
		return claims, nil
	}
	if tokens.AccessToken == "" || c.discovery.UserInfoEndpoint == "" {
		return Claims{}, errors.New("Momken Identity did not provide a verified email or a usable userinfo endpoint")
	}
	profile, err := c.userInfo(ctx, tokens.AccessToken)
	if err != nil {
		return Claims{}, err
	}
	if profile.Subject != claims.Subject {
		return Claims{}, errors.New("OIDC userinfo subject does not match ID token subject")
	}
	if profile.Email == "" || !profile.EmailVerified {
		return Claims{}, errors.New("Momken Identity userinfo did not provide a verified email")
	}
	claims.Email, claims.EmailVerified = profile.Email, true
	return claims, nil
}

func (c *Client) userInfo(ctx context.Context, accessToken string) (Claims, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.discovery.UserInfoEndpoint, nil)
	if err != nil {
		return Claims{}, err
	}
	req.Header.Set("Authorization", "Bearer "+accessToken)
	resp, err := c.http.Do(req)
	if err != nil {
		return Claims{}, fmt.Errorf("request OIDC userinfo: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return Claims{}, fmt.Errorf("OIDC userinfo endpoint returned HTTP %d", resp.StatusCode)
	}
	var profile struct {
		Subject       string `json:"sub"`
		Email         string `json:"email"`
		EmailVerified bool   `json:"email_verified"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(nil, resp.Body, 32*1024)).Decode(&profile); err != nil {
		return Claims{}, fmt.Errorf("decode OIDC userinfo: %w", err)
	}
	return Claims{Subject: profile.Subject, Email: profile.Email, EmailVerified: profile.EmailVerified}, nil
}

func (c *Client) VerifyIDToken(ctx context.Context, raw, expectedNonce string) (Claims, error) {
	parts := strings.Split(raw, ".")
	if len(parts) != 3 {
		return Claims{}, errors.New("malformed ID token")
	}
	decode := base64.RawURLEncoding.DecodeString
	headerBytes, err := decode(parts[0])
	if err != nil {
		return Claims{}, errors.New("malformed ID token header")
	}
	var header struct {
		Alg string `json:"alg"`
		Kid string `json:"kid"`
	}
	if json.Unmarshal(headerBytes, &header) != nil || header.Alg != "ES256" || header.Kid == "" {
		return Claims{}, errors.New("unsupported ID token signing algorithm")
	}
	key, err := c.signingKey(ctx, header.Kid)
	if err != nil {
		return Claims{}, err
	}
	signature, err := decode(parts[2])
	if err != nil || len(signature) != 64 {
		return Claims{}, errors.New("malformed ID token signature")
	}
	digest := sha256.Sum256([]byte(parts[0] + "." + parts[1]))
	r, s := new(big.Int).SetBytes(signature[:32]), new(big.Int).SetBytes(signature[32:])
	if !ecdsa.Verify(key, digest[:], r, s) {
		return Claims{}, errors.New("invalid ID token signature")
	}
	payload, err := decode(parts[1])
	if err != nil {
		return Claims{}, errors.New("malformed ID token claims")
	}
	var claims struct {
		Issuer        string          `json:"iss"`
		Subject       string          `json:"sub"`
		Audience      json.RawMessage `json:"aud"`
		Expires       json.Number     `json:"exp"`
		IssuedAt      json.Number     `json:"iat"`
		Nonce         string          `json:"nonce"`
		Email         string          `json:"email"`
		EmailVerified bool            `json:"email_verified"`
	}
	dec := json.NewDecoder(strings.NewReader(string(payload)))
	dec.UseNumber()
	if dec.Decode(&claims) != nil {
		return Claims{}, errors.New("malformed ID token claims")
	}
	if claims.Issuer != c.config.Issuer || claims.Subject == "" || !audienceContains(claims.Audience, c.config.ClientID) {
		return Claims{}, errors.New("ID token issuer, subject, or audience mismatch")
	}
	exp, err := claims.Expires.Int64()
	if err != nil || time.Now().Unix() >= exp {
		return Claims{}, errors.New("ID token is expired")
	}
	iat, err := claims.IssuedAt.Int64()
	if err != nil || iat > time.Now().Add(2*time.Minute).Unix() {
		return Claims{}, errors.New("ID token issued-at claim is invalid")
	}
	if expectedNonce != "" && subtle.ConstantTimeCompare([]byte(claims.Nonce), []byte(expectedNonce)) != 1 {
		return Claims{}, errors.New("ID token nonce mismatch")
	}
	return Claims{Subject: claims.Subject, Email: claims.Email, EmailVerified: claims.EmailVerified, ExpiresAt: time.Unix(exp, 0)}, nil
}

func audienceContains(raw json.RawMessage, expected string) bool {
	var single string
	if json.Unmarshal(raw, &single) == nil {
		return single == expected
	}
	var many []string
	if json.Unmarshal(raw, &many) == nil {
		for _, v := range many {
			if v == expected {
				return true
			}
		}
	}
	return false
}

func (c *Client) signingKey(ctx context.Context, kid string) (*ecdsa.PublicKey, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.discovery.JWKSURI, nil)
	if err != nil {
		return nil, err
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return nil, fmt.Errorf("load identity signing keys: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("identity JWKS returned HTTP %d", resp.StatusCode)
	}
	var set struct {
		Keys []struct {
			Kty string `json:"kty"`
			Crv string `json:"crv"`
			Kid string `json:"kid"`
			Alg string `json:"alg"`
			Use string `json:"use"`
			X   string `json:"x"`
			Y   string `json:"y"`
		} `json:"keys"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(nil, resp.Body, 128*1024)).Decode(&set); err != nil {
		return nil, err
	}
	for _, jwk := range set.Keys {
		if jwk.Kid != kid {
			continue
		}
		if jwk.Kty != "EC" || jwk.Crv != "P-256" || (jwk.Alg != "" && jwk.Alg != "ES256") || (jwk.Use != "" && jwk.Use != "sig") {
			return nil, errors.New("unsupported identity signing key")
		}
		xb, ex := base64.RawURLEncoding.DecodeString(jwk.X)
		yb, ey := base64.RawURLEncoding.DecodeString(jwk.Y)
		if ex != nil || ey != nil {
			return nil, errors.New("malformed identity signing key")
		}
		x, y := new(big.Int).SetBytes(xb), new(big.Int).SetBytes(yb)
		if !elliptic.P256().IsOnCurve(x, y) {
			return nil, errors.New("identity signing key is not on P-256")
		}
		return &ecdsa.PublicKey{Curve: elliptic.P256(), X: x, Y: y}, nil
	}
	return nil, errors.New("identity signing key id was not found")
}
