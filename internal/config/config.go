package config

import (
	"bufio"
	"errors"
	"os"
	"strconv"
	"strings"
	"time"

	"library-management-api/internal/database"
)

const minSecretLength = 32

type Config struct {
	ServerPort    string
	DB            database.Config
	JWTSecret     string
	JWTTTL        time.Duration
	MigrationsDir string
	AutoMigrate   bool
}

func Load() (Config, error) {
	cfg := Config{
		ServerPort: getEnv("SERVER_PORT", "8080"),
		DB: database.Config{
			Host:     getEnv("DB_HOST", "localhost"),
			Port:     getEnv("DB_PORT", "5432"),
			User:     getEnv("DB_USER", "postgres"),
			Password: os.Getenv("DB_PASSWORD"),
			Name:     getEnv("DB_NAME", "library_db"),
			SSLMode:  getEnv("DB_SSLMODE", "disable"),
		},
		JWTSecret:     os.Getenv("JWT_SECRET"),
		MigrationsDir: getEnv("MIGRATIONS_DIR", "migrations"),
		AutoMigrate:   getBool("DB_AUTO_MIGRATE", true),
	}

	ttl, err := time.ParseDuration(getEnv("JWT_TTL", "1h"))
	if err != nil || ttl <= 0 {
		return cfg, errors.New("JWT_TTL форматы қате (мысалы: 1h, 30m)")
	}
	cfg.JWTTTL = ttl

	if len(cfg.JWTSecret) < minSecretLength {
		return cfg, errors.New("JWT_SECRET айнымалысы кемінде 32 таңбадан тұруы керек")
	}
	return cfg, nil
}

func LoadDotEnv(path string) error {
	file, err := os.Open(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil
		}
		return err
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		key, value, found := strings.Cut(line, "=")
		if !found {
			continue
		}
		key = strings.TrimSpace(key)
		value = strings.Trim(strings.TrimSpace(value), `"'`)
		if _, exists := os.LookupEnv(key); !exists {
			os.Setenv(key, value)
		}
	}
	return scanner.Err()
}

func getEnv(key, fallback string) string {
	if value := strings.TrimSpace(os.Getenv(key)); value != "" {
		return value
	}
	return fallback
}

func getBool(key string, fallback bool) bool {
	value, err := strconv.ParseBool(os.Getenv(key))
	if err != nil {
		return fallback
	}
	return value
}
