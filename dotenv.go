package main

import (
	"bufio"
	"os"
	"path/filepath"
	"strings"
)

// loadDotEnv reads simple KEY=VALUE lines from a .env file and sets them into
// the process environment ONLY when the variable is not already set, so real
// env vars and flags still take precedence. Missing file is not an error.
func loadDotEnv(path string) {
	f, err := os.Open(path)
	if err != nil {
		return
	}
	defer f.Close()

	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		line = strings.TrimPrefix(line, "export ")
		eq := strings.IndexByte(line, '=')
		if eq <= 0 {
			continue
		}
		key := strings.TrimSpace(line[:eq])
		val := strings.TrimSpace(line[eq+1:])
		val = strings.Trim(val, `"'`)
		if _, ok := os.LookupEnv(key); !ok {
			_ = os.Setenv(key, val)
		}
	}
}

// loadDefaultEnv loads (in order) a .env next to the binary and a .env in the
// current directory. cwd is loaded last so it can fill anything still unset.
// Override the path with STRINGEEX_ENV_FILE.
func loadDefaultEnv() {
	if custom := os.Getenv("STRINGEEX_ENV_FILE"); custom != "" {
		loadDotEnv(custom)
		return
	}
	if exe, err := os.Executable(); err == nil {
		loadDotEnv(filepath.Join(filepath.Dir(exe), ".env"))
	}
	loadDotEnv(".env")
}
