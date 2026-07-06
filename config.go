package main

import (
	"flag"
	"os"
)

// Config holds connection + auth settings, resolved from env then flags.
type Config struct {
	BaseURL    string
	SID        string // api_key_id (StringeeX API key id)
	Secret     string // API key secret
	Portal     string // portal_id (optional)
	TTLSec     int
	TimeoutSec int
}

func env(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

// registerGlobalFlags wires shared flags onto a flagset with env defaults.
// Flag value overrides env when explicitly provided.
func registerGlobalFlags(fs *flag.FlagSet, c *Config) {
	fs.StringVar(&c.BaseURL, "base-url", env("STRINGEEX_BASE_URL", "https://api.stringeex.com/"), "API base URL")
	fs.StringVar(&c.SID, "sid", env("STRINGEEX_SID", ""), "api_key_id (StringeeX API key id)")
	fs.StringVar(&c.Secret, "secret", env("STRINGEEX_SECRET", ""), "API key secret")
	fs.StringVar(&c.Portal, "portal", env("STRINGEEX_PORTAL", ""), "portal_id (optional; needed only if IP whitelist on)")
	fs.IntVar(&c.TTLSec, "ttl", 3600, "token TTL in seconds")
	fs.IntVar(&c.TimeoutSec, "timeout", 60, "HTTP timeout in seconds")
}
