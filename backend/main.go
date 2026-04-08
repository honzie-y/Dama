package main

import (
	"fmt"
	"log"
	"os"
	"strings"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/honzie-y/horse-coin/backend/database"
	routes "github.com/honzie-y/horse-coin/backend/transport/routes"
	"github.com/joho/godotenv"
	"gorm.io/gorm"
)

func main() {
	router := gin.Default()

	err := godotenv.Load(".env")
	if err != nil {
		log.Println("Warning: unable to load .env file")
	}

	allowedOrigins := os.Getenv("ALLOWED_ORIGINS")

	var origins []string
	if allowedOrigins != "" {
		origins = strings.Split(allowedOrigins, ",")
		for i := range origins {
			origins[i] = strings.TrimSpace(origins[i])
			log.Println("Allowed origin:", origins[i])
		}
	} else {
		origins = []string{"http://localhost:5173"}
		log.Println("Allowed Origin: http://localhost:5173")
	}

	config := cors.Config{
		AllowOrigins: origins,
		AllowMethods: []string{"GET", "POST", "PATCH", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders: []string{"Origin", "Content-Type", "Authorization"},
		ExposeHeaders: []string{"Content-Length"},
		AllowCredentials: true,
		MaxAge: 12 * time.Hour,
	}

	router.Use(cors.New(config))
	router.Use(gin.Logger())

	var db *gorm.DB = database.ConnectDB()

	postgresDB, err := db.DB()

	if err != nil {
		log.Fatal("failed to get database instance:", err)
	}

	if err := postgresDB.Ping(); err != nil {
		log.Fatal("failed to reach database server:", err)
	}

	defer postgresDB.Close()

	routes.SetupRoutes(router, db)

	if err := router.Run(":8080"); err != nil {
		fmt.Println("Failed to start server", err)
	}
}