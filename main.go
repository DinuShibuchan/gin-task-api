package main

import (
	"log"
	"os"

	"github.com/gin-gonic/gin"

	"task-api/routes"
	"task-api/storage"
)

func main() {
	if os.Getenv("GIN_MODE") == "" {
		gin.SetMode(gin.DebugMode)
	}

	store := storage.NewTaskStore()
	router := routes.SetupRouter(store)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8082"
	}

	log.Printf("Starting Task Management API server on :%s", port)
	if err := router.Run(":" + port); err != nil {
		log.Fatalf("failed to start server: %v", err)
	}
}
