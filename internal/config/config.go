package config

import (
	"os"
	"strconv"
	"strings"
)

type Config struct {
	Domains        []string
	SMTPAddr       string
	HTTPAddr       string
	ExpiryMinutes  int
	StorageType    string
	StorageFile    string
}

func Load() *Config {
	domainStr := getEnv("MAIL_DOMAIN", "localhost")
	domains := strings.Split(domainStr, ",")
	for i, d := range domains {
		domains[i] = strings.TrimSpace(d)
	}

	return &Config{
		Domains:       domains,
		SMTPAddr:      getEnv("SMTP_ADDR", ":2525"),
		HTTPAddr:      getEnv("HTTP_ADDR", ":8080"),
		ExpiryMinutes: getEnvAsInt("MAIL_EXPIRY_MINUTES", 10),
		StorageType:   getEnv("STORAGE_TYPE", "memory"),
		StorageFile:   getEnv("STORAGE_FILE", "mailboxes.json"),
	}
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func getEnvAsInt(key string, defaultValue int) int {
	if value := os.Getenv(key); value != "" {
		if intValue, err := strconv.Atoi(value); err == nil {
			return intValue
		}
	}
	return defaultValue
}