// Package config reads the settings of the server from the environment and from
// the .env file. Passwords live only there: .env.example shows what to set, and
// .env itself is never committed.
package config

import (
	"bufio"
	"errors"
	"io/fs"
	"net/url"
	"os"
	"path/filepath"
	"strings"
)

// LoadEnvFile puts the KEY=VALUE lines of a .env file into the environment.
// Variables that are already set win, so the real environment can override the
// file, as in Docker Compose. A missing file is not an error: the server on the
// demo machine gets its settings from Docker Compose instead.
//
// It reads the simple part of the format that Docker Compose reads, so both
// see the same values: a line that starts with # is a comment; a value may be
// in single or double quotes; an unquoted value ends where " #" starts a
// comment; "export " in front of a key is allowed. Lines without a key and =
// are skipped.
func LoadEnvFile(name string) error {
	file, err := os.Open(name)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	defer file.Close()
	lines := bufio.NewScanner(file)
	first := true
	for lines.Scan() {
		line := lines.Text()
		if first {
			// Notepad on Windows can start a file with a byte order mark.
			line = strings.TrimPrefix(line, "\ufeff")
			first = false
		}
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		key, value, ok := strings.Cut(line, "=")
		key = strings.TrimSpace(strings.TrimPrefix(key, "export "))
		if !ok || key == "" {
			continue
		}
		if _, set := os.LookupEnv(key); set {
			continue
		}
		if err := os.Setenv(key, envValue(value)); err != nil {
			return err
		}
	}
	return lines.Err()
}

// envValue is the value part of a line, without the quotes around it or the
// comment after it.
func envValue(raw string) string {
	value := strings.TrimSpace(raw)
	if len(value) >= 2 && (value[0] == '"' || value[0] == '\'') {
		if end := strings.IndexByte(value[1:], value[0]); end >= 0 {
			return value[1 : 1+end]
		}
	}
	if comment := strings.Index(value, " #"); comment >= 0 {
		value = strings.TrimSpace(value[:comment])
	}
	return value
}

// EnvFile is the .env next to go.mod. It looks up from the current folder,
// because the server starts at the root of the project and tests start inside
// their own package folder.
func EnvFile() string {
	dir, err := os.Getwd()
	if err != nil {
		return ".env"
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return filepath.Join(dir, ".env")
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return ".env"
		}
		dir = parent
	}
}

// LocalDatabaseURL is the address of a database in the PostgreSQL container of
// docker-compose.yml, with the password from DB_PASSWORD. It is empty when the
// password is not set, so the caller can say what is missing.
func LocalDatabaseURL(name string) string {
	password := os.Getenv("DB_PASSWORD")
	if password == "" {
		return ""
	}
	address := url.URL{
		Scheme:   "postgres",
		User:     url.UserPassword("ums", password),
		Host:     "127.0.0.1:5435",
		Path:     name,
		RawQuery: "sslmode=disable",
	}
	return address.String()
}
