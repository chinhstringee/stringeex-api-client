// Command stringeex is a small CLI to test StringeeX export endpoints:
// it signs a REST JWT from an API Key and fetches real call/ticket/contact
// data so the output schema can be verified before building an importer.
package main

import (
	"fmt"
	"os"
)

func main() {
	loadDefaultEnv()
	if len(os.Args) < 2 {
		usage()
		os.Exit(1)
	}
	cmd, args := os.Args[1], os.Args[2:]
	var err error
	switch cmd {
	case "token":
		err = cmdToken(args)
	case "get":
		err = cmdGet(args)
	case "call-history":
		err = cmdList(args, "v1/call/history", "time")
	case "ticket":
		err = cmdList(args, "v1/ticket", "")
	case "contact":
		err = cmdList(args, "v1/contact", "")
	case "recording":
		err = cmdRecording(args)
	case "-h", "--help", "help":
		usage()
		return
	default:
		fmt.Fprintf(os.Stderr, "unknown command: %s\n\n", cmd)
		usage()
		os.Exit(1)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func usage() {
	fmt.Fprint(os.Stderr, `stringeex — test StringeeX export endpoints

Usage:
  stringeex <command> [flags]

Commands:
  token                       Print a signed JWT (for manual curl tests)
  get <path>                  GET any endpoint, print pretty JSON
                              e.g. get v1/ticket/count --query status=0
  call-history                GET v1/call/history (supports --from/--to/--days)
  ticket                      GET v1/ticket
  contact                     GET v1/contact
  recording <callId>          Download a recording to <callId>.mp3

Auth (env, .env file, or flags; flag overrides env overrides .env):
  --sid       / STRINGEEX_SID        api_key_id (your StringeeX API key id)
  --secret    / STRINGEEX_SECRET     API key secret
  --portal    / STRINGEEX_PORTAL     portal_id (optional; only if IP whitelist on)
  --base-url  / STRINGEEX_BASE_URL   default https://api.stringeex.com/
  --ttl       token TTL seconds (default 3600)
  --timeout   HTTP timeout seconds (default 60)

List flags (call-history/ticket/contact):
  --limit N      page size (default 20)
  --all          fetch all pages
  --schema       print field summary (name/type/presence/sample) to verify output
  --query k=v    extra filter (repeatable)
  --from-date YYYY-MM-DD --to-date YYYY-MM-DD   (call-history)
  --days N       last N days (call-history)
  --out file     save JSON to file

Examples:
  export STRINGEEX_SID=... STRINGEEX_SECRET=... STRINGEEX_PORTAL=...
  stringeex call-history --days 7 --limit 5 --schema
  stringeex ticket --limit 3 --schema
  stringeex contact --limit 3 --out contacts.json
  stringeex recording call-xxxxx
`)
}
