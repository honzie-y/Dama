package database

import (
	"log"

	"github.com/joho/godotenv"
	"github.com/redis/go-redis/v9"
)

func ConnectStore() *redis.Client {
	
	err := godotenv.Load(".env")

	if err != nil {
		log.Println("Warning: unable to load .env file")
	}

	return nil
}