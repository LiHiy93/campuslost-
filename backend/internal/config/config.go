package config

import (
	"fmt"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	HTTPPort         string
	DatabaseURL      string
	KafkaBroker      string
	TelegramBotToken string
	DebugMode        bool
}

func Load() (*Config, error) {
	// Ищем .env в текущей папке и на уровень выше (при запуске из backend/)
	for _, path := range []string{".env", "../.env"} {
		if err := godotenv.Load(path); err == nil {
			break
		}
	}

	cfg := &Config{
		HTTPPort:         getEnv("HTTP_PORT", "8080"),
		DatabaseURL:      getEnv("DATABASE_URL", ""),
		KafkaBroker:      getEnv("KAFKA_BROKER", "localhost:9092"),
		TelegramBotToken: getEnv("TELEGRAM_BOT_TOKEN", ""),
		DebugMode:        getEnv("DEBUG_MODE", "false") == "true",
	}

	if cfg.DatabaseURL == "" {
		return nil, fmt.Errorf("DATABASE_URL is required")
	}

	return cfg, nil
}

func getEnv(key, defaultValue string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return defaultValue
}
