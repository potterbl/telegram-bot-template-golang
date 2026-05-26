package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/joho/godotenv"
)

// DatabaseConfig holds DB connection parameters.
type DatabaseConfig struct {
	Host     string
	Port     string
	User     string
	Password string
	DBName   string
}

// Config holds application configuration.
type Config struct {
	DBConfig       DatabaseConfig
	AdminIDs       []int64
	CryptoBotToken string
	BotToken       string
}

func getEnvOrDefault(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func parseAdminIDs(str string) ([]int64, error) {
	if str == "" {
		return []int64{}, nil
	}
	parts := strings.Split(str, ",")
	ids := make([]int64, 0, len(parts))
	for _, part := range parts {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		id, err := strconv.ParseInt(part, 10, 64)
		if err != nil {
			return nil, fmt.Errorf("invalid admin ID '%s': %w", part, err)
		}
		ids = append(ids, id)
	}
	return ids, nil
}

// IsAdmin checks whether given userID is in AdminIDs.
func (c *Config) IsAdmin(userID int64) bool {
	for _, id := range c.AdminIDs {
		if id == userID {
			return true
		}
	}
	return false
}

// GetDBConnectionString returns lib/pq style connection string.
func (c *Config) GetDBConnectionString() string {
	return fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		c.DBConfig.Host, c.DBConfig.Port, c.DBConfig.User, c.DBConfig.Password, c.DBConfig.DBName)
}

// Load reads configuration from environment and .env file.
func Load() (*Config, error) {
	// Load .env file if exists (for local development)
	_ = godotenv.Load()

	botToken := os.Getenv("BOT_TOKEN")
	if botToken == "" {
		return nil, fmt.Errorf("BOT_TOKEN is required")
	}

	cryptoBotToken := os.Getenv("CRYPTOBOT_TOKEN")

	adminIDsStr := os.Getenv("ADMIN_IDS")
	var adminIDs []int64
	var err error
	if adminIDsStr != "" {
		adminIDs, err = parseAdminIDs(adminIDsStr)
		if err != nil {
			return nil, fmt.Errorf("invalid ADMIN_IDS: %w", err)
		}
	}

	dbCfg := DatabaseConfig{
		DBName:   getEnvOrDefault("DB_NAME", "bot_db"),
		Password: getEnvOrDefault("DB_PASSWORD", "bot_password"),
		User:     getEnvOrDefault("DB_USER", "bot_user"),
		Port:     getEnvOrDefault("DB_PORT", "5432"),
		Host:     getEnvOrDefault("DB_HOST", "localhost"),
	}

	return &Config{
		DBConfig:       dbCfg,
		AdminIDs:       adminIDs,
		CryptoBotToken: cryptoBotToken,
		BotToken:       botToken,
	}, nil
}
