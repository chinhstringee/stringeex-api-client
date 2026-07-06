package main

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"time"
)

func b64url(b []byte) string {
	return base64.RawURLEncoding.EncodeToString(b)
}

// GenerateToken builds the StringeeX REST API token (HS256). The payload carries
// rest_api=true + api_key_id (the API key's id), signed with the API key secret.
// portal_id is included when provided (needed only if IP whitelist is enabled).
func GenerateToken(cfg Config) (string, error) {
	if cfg.SID == "" || cfg.Secret == "" {
		return "", fmt.Errorf("missing credentials: set --sid (api_key_id) / --secret or STRINGEEX_SID / STRINGEEX_SECRET")
	}
	now := time.Now().Unix()
	payload := map[string]interface{}{
		"jti":        fmt.Sprintf("%s-%d", cfg.SID, now),
		"iss":        cfg.SID,
		"api_key_id": cfg.SID,
		"rest_api":   true,
		"exp":        now + int64(cfg.TTLSec),
	}
	if cfg.Portal != "" {
		payload["portal_id"] = cfg.Portal
	}

	header := map[string]string{"typ": "JWT", "alg": "HS256", "cty": "stringee-api;v=1"}
	hb, err := json.Marshal(header)
	if err != nil {
		return "", err
	}
	pb, err := json.Marshal(payload)
	if err != nil {
		return "", err
	}
	signingInput := b64url(hb) + "." + b64url(pb)
	mac := hmac.New(sha256.New, []byte(cfg.Secret))
	mac.Write([]byte(signingInput))
	return signingInput + "." + b64url(mac.Sum(nil)), nil
}
