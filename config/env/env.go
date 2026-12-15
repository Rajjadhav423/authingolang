package env

import (
	"log"
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

func Load() {
	err := godotenv.Load()
	if err != nil {
		log.Fatal("error in loading .env")
	}
}


func GetString(key string, fallback string) string {
	if value, ok := os.LookupEnv(key); ok {
		return value
	}
	return fallback
}

func GetInt(key string, fallback int) int {

	if value, ok := os.LookupEnv(key); ok {
		if IntVal, err := strconv.Atoi(value); err == nil {
			return IntVal
		}
	}
	return fallback
}
