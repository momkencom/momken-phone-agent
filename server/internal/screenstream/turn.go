package screenstream

import (
	"crypto/hmac"
	"crypto/sha1"
	"encoding/base64"
	"fmt"
	"time"
)

// ICEServer contains time-limited credentials compatible with coturn REST authentication.
type ICEServer struct {
	URLs       []string `json:"urls"`
	Username   string   `json:"username"`
	Credential string   `json:"credential"`
}

const turnCredentialTTL = time.Hour

func makeTURNCredentials(secret, identity string, now time.Time) []ICEServer {
	if secret == "" || identity == "" {
		return nil
	}
	username := fmt.Sprintf("%d:%s", now.Add(turnCredentialTTL).Unix(), identity)
	mac := hmac.New(sha1.New, []byte(secret))
	_, _ = mac.Write([]byte(username))
	password := base64.StdEncoding.EncodeToString(mac.Sum(nil))
	return []ICEServer{{
		URLs: []string{
			"turn:turn.momken.com:3478?transport=udp",
			"turn:turn.momken.com:3478?transport=tcp",
			"turns:turn.momken.com:5349?transport=tcp",
		},
		Username: username, Credential: password,
	}}
}
