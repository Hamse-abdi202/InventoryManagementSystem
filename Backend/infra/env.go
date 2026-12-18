package infra

import (
	"log"
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

type AppConfig struct {
	Port                  string
	DBHost                string
	DBUser                string
	DBPassword            string
	DBPort                string
	DBName                string
	AccessJwtTokenSecret  string
	RefreshJwtTokenSecret string
	AccessTokenTTLMinutes int
	RefreshTokenTTLHours  int
}

var Configurations AppConfig

func InitEnv() {
	if err := godotenv.Load(); err != nil {
		log.Print("No .env file found; using environment variables")
	}

	Configurations = AppConfig{
		Port:                  os.Getenv("PORT"),
		DBHost:                os.Getenv("DB_HOST"),
		DBUser:                os.Getenv("DB_USER"),
		DBPassword:            os.Getenv("DB_PASSWORD"),
		DBPort:                os.Getenv("DB_PORT"),
		DBName:                os.Getenv("DB_NAME"),
		AccessJwtTokenSecret:  os.Getenv("ACCESS_TOKEN_JWT_SECRET"),
		RefreshJwtTokenSecret: os.Getenv("REFRESH_TOKEN_JWT_SECRET"),
		AccessTokenTTLMinutes: getIntEnv("ACCESS_TOKEN_TTL_MINUTES", 15),
		RefreshTokenTTLHours:  getIntEnv("REFRESH_TOKEN_TTL_HOURS", 72),
	}

	if Configurations.Port == "" {
		Configurations.Port = "5000"
	}
}

func getIntEnv(key string, fallback int) int {
	value, err := strconv.Atoi(os.Getenv(key))
	if err != nil || value <= 0 {
		return fallback
	}
	return value
}
