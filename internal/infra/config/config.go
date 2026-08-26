package config

import (
	"fmt"
	"os"
	"time"
)

type Config struct {
	Port                            string
	DatabaseURL                     string
	ChatwootURL                     string
	ChatwootAccountsRefreshInterval time.Duration
	ChatwootAccountsRefreshEnabled  bool
}

func New() (*Config, error) {
	chatwootAccountsRefreshInterval, err := time.ParseDuration(getEnv("CHATWOOT_ACCOUNTS_REFRESH_INTERVAL", "5m"))
	if err != nil {
		return nil, fmt.Errorf("invalid CHATWOOT_ACCOUNTS_REFRESH_INTERVAL: %w", err)
	}

	databaseURL := getEnv("DATABASE_URL", "")
	if databaseURL == "" {
		return nil, fmt.Errorf("DATABASE_URL is required")
	}

	cfg := &Config{
		Port:                            getEnv("PORT", "8081"),
		DatabaseURL:                     databaseURL,
		ChatwootURL:                     getEnv("CHATWOOT_URL", "https://plataforma.ia24hs.com.br"),
		ChatwootAccountsRefreshInterval: chatwootAccountsRefreshInterval,
		ChatwootAccountsRefreshEnabled:  getEnvAsBool("CHATWOOT_ACCOUNTS_REFRESH_ENABLED", true),
	}

	return cfg, nil
}

func getEnv(key, defaultValue string) string {
	if value, exists := os.LookupEnv(key); exists {
		return value
	}
	return defaultValue
}

func getEnvAsBool(key string, defaultValue bool) bool {
	if value, exists := os.LookupEnv(key); exists {
		switch value {
		case "true", "1", "yes", "on":
			return true
		case "false", "0", "no", "off":
			return false
		}
	}
	return defaultValue
}
