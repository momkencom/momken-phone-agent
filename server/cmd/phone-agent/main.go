package main

import (
	"context"
	"database/sql"
	"log"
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
	authEmail := os.Getenv("MOMKEN_DEVICE_LINK_AUTH_EMAIL")
	authFile := os.Getenv("MOMKEN_DEVICE_LINK_AUTH_FILE")
	if authEmail == "" || authFile == "" {
		log.Fatal("MOMKEN_DEVICE_LINK_AUTH_EMAIL and MOMKEN_DEVICE_LINK_AUTH_FILE are required")
	}
	credentials, err := os.ReadFile(authFile)
	if err != nil {
		log.Fatalf("read device link credential hash: %v", err)
	}
	var passwordHash string
	for _, line := range strings.Split(string(credentials), "\n") {
		parts := strings.SplitN(strings.TrimSpace(line), ":", 2)
		if len(parts) == 2 && strings.EqualFold(parts[0], authEmail) {
			passwordHash = parts[1]
			break
		}
	}
	if passwordHash == "" {
		log.Fatal("device link email is not present in credential hash file")
	}
	pairingService := pairing.New(db, r, pairing.AuthConfig{Email: authEmail, PasswordHash: passwordHash})
	if err := pairingService.Migrate(); err != nil {
		log.Fatalf("migrate pairing database: %v", err)
	}
	if err := pairingService.LoadActiveTokens(); err != nil {
		log.Fatalf("load paired device tokens: %v", err)
	}
	issuer := os.Getenv("MOMKEN_OAUTH_ISSUER")
	if issuer == "" {
		issuer = "https://dev.phone.momken.com"
	}
	resource := os.Getenv("MOMKEN_OAUTH_RESOURCE")
	if resource == "" {
		resource = issuer + "/mcp"
	}
	oauthService := oauth.New(db, oauth.Config{Issuer: issuer, Resource: resource, Email: authEmail, PasswordHash: passwordHash})
	if err := oauthService.Migrate(); err != nil {
		log.Fatalf("migrate OAuth store: %v", err)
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
