package config

import "os"

type Config struct {
	DatabaseURL   string
	Port          string
	SessionSecret string
	AllowedOrigin string
	CookieSecure  bool
}

func Load() *Config {
	cookieSecure := getEnv("COOKIE_SECURE", "false") == "true"
	return &Config{
		DatabaseURL:   getEnv("DATABASE_URL", "postgres://prepspace:prepspace@localhost:5432/prepspace?sslmode=disable"),
		Port:          getEnv("PORT", "8080"),
		SessionSecret: getEnv("SESSION_SECRET", "change-me-in-production"),
		AllowedOrigin: getEnv("ALLOWED_ORIGIN", ""),
		CookieSecure:  cookieSecure,
	}
}

func getEnv(key, defaultVal string) string {
	if val := os.Getenv(key); val != "" {
		return val
	}
	return defaultVal
}
