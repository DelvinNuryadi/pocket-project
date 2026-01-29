package main

import (
	"log"

	"github.com/delvinnuryadi/pocket/internal/config"
	"github.com/delvinnuryadi/pocket/internal/models"
	"github.com/delvinnuryadi/pocket/internal/seeders"
	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Fatal("Error loading .env file")
	}

	config.ConnectDatabase()

	// migrate
	config.DB.AutoMigrate(&models.User{})

	// run seeder
	seeders.UserSeeder(config.DB)

	r := gin.Default()
	// routes.RegisterRoutes(r)

	r.Run(":8080")
}
