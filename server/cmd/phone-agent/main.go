package main

import (
	"context"
	"database/sql"
	"log"
	"momken-phone-agent/server/internal/identity"
	"momken-phone-agent/server/internal/mcp"
	"momken-phone-agent/server/internal/oauth"
	"momken-phone-agent/server/internal/pairing"
	"momken-phone-agent/server/internal/relay"
	"momken-phone-agent/server/internal/screenstream"
	"net/http"
	"os"
	"strings"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"
)

func main() {
	mcpToken := os.Getenv("MOMKEN_MCP_TOKEN")
	deviceToken := os.Getenv("MOMKEN_DEVICE_TOKEN")
	if deviceToken == "" {
		log.Fatal("MOMKEN_DEVICE_TOKEN is required")
	}
	r := relay.New(deviceToken)
	databaseURL := os.Getenv("MOMKEN_DATABASE_URL")
	if databaseURL == "" {
		databaseURL = "postgres://barakanid@/momken_phone_agent?host=/var/run/postgresql&sslmode=disable"
	}
	db, err := sql.Open("pgx", databaseURL)
	if err != nil {
		log.Fatalf("open pairing database: %v", err)
	}
	defer db.Close()
	db.SetMaxOpenConns(8)
	db.SetMaxIdleConns(4)
	ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
	defer cancel()
	if err := db.PingContext(ctx); err != nil {
		log.Fatalf("connect pairing database: %v", err)
	}
	issuer := os.Getenv("MOMKEN_OAUTH_ISSUER")
	if issuer == "" {
		issuer = "https://dev.phone.momken.com"
	}
	identityIssuer := strings.TrimRight(strings.TrimSpace(os.Getenv("MOMKEN_IDENTITY_ISSUER")), "/")
	identityClientID := strings.TrimSpace(os.Getenv("MOMKEN_IDENTITY_CLIENT_ID"))
	identitySecretFile := strings.TrimSpace(os.Getenv("MOMKEN_IDENTITY_CLIENT_SECRET_FILE"))
	identityRedirect := strings.TrimSpace(os.Getenv("MOMKEN_IDENTITY_REDIRECT_URL"))
	if identityIssuer == "" || identityClientID == "" || identitySecretFile == "" || identityRedirect == "" {
		log.Fatal("MOMKEN_IDENTITY_ISSUER, MOMKEN_IDENTITY_CLIENT_ID, MOMKEN_IDENTITY_CLIENT_SECRET_FILE and MOMKEN_IDENTITY_REDIRECT_URL must be configured together")
	}
	secret, err := os.ReadFile(identitySecretFile)
	if err != nil {
		log.Fatalf("read Momken Identity client secret: %v", err)
	}
	identityClient, err := identity.New(context.Background(), identity.Config{Issuer: identityIssuer, ClientID: identityClientID, ClientSecret: strings.TrimSpace(string(secret)), RedirectURL: identityRedirect}, &http.Client{Timeout: 12 * time.Second})
	if err != nil {
		log.Fatalf("configure Momken Identity OIDC: %v", err)
	}
	pairingAuth := pairing.AuthConfig{BaseURL: issuer}
	pairingAuth.Identity = identityClient
	log.Printf("device-link and MCP OAuth sign-in use Momken Identity issuer %s", identityIssuer)
	resource := os.Getenv("MOMKEN_OAUTH_RESOURCE")
	if resource == "" {
		resource = issuer + "/mcp"
	}
	oauthService := oauth.New(db, oauth.Config{Issuer: issuer, Resource: resource})
	if err := oauthService.Migrate(); err != nil {
		log.Fatalf("migrate OAuth store: %v", err)
	}
	pairingAuth.SessionIssuer = oauthService
	pairingService := pairing.New(db, r, pairingAuth)
	if err := pairingService.Migrate(); err != nil {
		log.Fatalf("migrate pairing database: %v", err)
	}
	if err := pairingService.LoadActiveTokens(); err != nil {
		log.Fatalf("load paired device tokens: %v", err)
	}
	mcpServer := mcp.NewServerWithOAuth(mcpToken, r, oauthService, resource)
	streamRegistry := screenstream.NewRegistry()
	streamHandler := screenstream.NewHTTPHandler(streamRegistry, screenstream.NewHub(), oauthService, resource, mcpToken)
	streamHandler.SetDeviceAuthenticator(pairingService)
	streamHandler.SetTURNSecret(os.Getenv("MOMKEN_TURN_SHARED_SECRET"))
	streamHandler.SetLegacyDeviceToken(deviceToken)
	mux := http.NewServeMux()
	mux.Handle("/mcp", mcpServer.Handler())
	mux.Handle("/healthz", mcpServer.Handler())
	mux.Handle("/agent/", r.Handler())
	mux.Handle("/screenstream/", streamHandler)
	mux.Handle("/device/", pairingService.Handler())
	mux.Handle("/identity/", pairingService.Handler())
	mux.Handle("/console/", pairingService.Handler())
	mux.Handle("/", oauthService.Handler())
	addr := os.Getenv("LISTEN_ADDR")
	if addr == "" {
		addr = "127.0.0.1:8765"
	}
	srv := &http.Server{Addr: addr, Handler: securityHeaders(mux), ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 35 * time.Second, WriteTimeout: 35 * time.Second, IdleTimeout: 60 * time.Second}
	log.Printf("Momken Phone Agent MCP + OAuth 2.1 listening on %s (resource %s)", addr, resource)
	log.Fatal(srv.ListenAndServe())
}
func securityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Cache-Control", "no-store")
		next.ServeHTTP(w, r)
	})
}
