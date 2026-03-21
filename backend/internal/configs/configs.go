package configs

import (
	"github.com/joho/godotenv"
	"log"
	"os"
	"strconv"
	"time"
)

type Config struct {
	MONGO_URL                 string
	MONGO_DB_NAME             string
	PORT                      string
	NODE_ENV                  string
	COOKIE_NAME               string
	FRONTEND_URL              string
	JWT_SECRET                string
	JWT_EXPIRY_HOURS_REGISTER time.Duration
	JWT_EXPIRY_HOURS_LOGIN    time.Duration
}

var Configs Config

func LoadConfig() {
	if err := godotenv.Load(); err != nil {
		log.Fatalf("no .env file found 📝 : %v", err)
		return
	}

	regHours, _ := strconv.Atoi(getEnv("JWT_EXPIRY_HOURS_REGISTER", "24"))
	jwtExpiryRegister := time.Duration(regHours) * time.Hour
	loginHours, _ := strconv.Atoi(getEnv("JWT_EXPIRY_HOURS_LOGIN", "7"))
	jwtExpiryLogin := time.Duration(loginHours) * 24 * time.Hour

	Configs = Config{
		MONGO_URL:                 getEnv("MONGO_URL", "mongodb://admin:password123@localhost:27017/user_db?authSource=admin"),
		MONGO_DB_NAME:             getEnv("MONGO_DB_NAME", "notes_db"),
		PORT:                      getEnv("PORT", ":3000"),
		NODE_ENV:                  getEnv("NODE_ENV", "development"),
		COOKIE_NAME:               getEnv("COOKIE_NAME", "note-app-token"),
		FRONTEND_URL:              getEnv("FRONTEND_URL", "http://localhost:5173"),
		JWT_SECRET:                getEnv("JWT_SECRET", "super-safe-jwt-secret"),
		JWT_EXPIRY_HOURS_REGISTER: jwtExpiryRegister,
		JWT_EXPIRY_HOURS_LOGIN:    jwtExpiryLogin,
	}
}

func getEnv(key, defaultValue string) string {
	if value, exists := os.LookupEnv(key); exists {
		return value
	} else {
		return defaultValue
	}
}
