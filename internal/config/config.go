package config

import (
	"bufio"
	"os"
	"strings"
)

type Config struct {
	Address       string
	DBPath        string
	SessionSecret string
}

func Load() Config {
	loadDotEnv(".env")
	return Config{
		Address:       env("APP_ADDR", ":8080"),
		DBPath:        env("DB_PATH", "expenses.db"),
		SessionSecret: env("SESSION_SECRET", "development-only-change-me"),
	}
}

func env(key, fallback string) string {
	if value := strings.TrimSpace(os.Getenv(key)); value != "" {
		return value
	}
	return fallback
}

// loadDotEnv is intentionally small: it supports KEY=value lines and does not
// override variables already present in the process environment.
func loadDotEnv(path string) {
	file, err := os.Open(path)
	if err != nil {
		return
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		key, value, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		key, value = strings.TrimSpace(key), strings.TrimSpace(value)
		value = strings.Trim(value, "\"'")
		if key != "" && os.Getenv(key) == "" {
			_ = os.Setenv(key, value)
		}
	}
}
