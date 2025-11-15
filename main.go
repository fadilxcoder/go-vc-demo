package main

import (
	"log"
	"os"

	"github.com/joho/godotenv"
	"myapp/config"
	"myapp/offer"
	"myapp/user"
)

func main() {
	// Load environment variables from .env file
	if err := godotenv.Load(); err != nil {
		log.Println("Warning: .env file not found, using system environment variables")
	}

	// Initialize database
	db := config.InitDB()
	defer db.Close()

	// Setup user components
	userRepo := user.NewRepository(db)
	userService := user.NewService(userRepo)
	userHandler := user.NewHandler(userService)

	// Setup offer components
	offerRepo := offer.NewRepository(db)
	offerService := offer.NewService(offerRepo, userRepo)
	offerHandler := offer.NewHandler(offerService)

	// Setup router
	router := config.SetupRouter(userHandler, offerHandler)

	// Start server
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("Starting server on http://localhost:%s\n", port)
	if err := router.Run(":" + port); err != nil {
		log.Fatal("Failed to start server:", err)
	}
}
