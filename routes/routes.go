package routes

import (
	"github.com/gin-gonic/gin"

	"task-api/handlers"
	"task-api/middleware"
	"task-api/storage"
)

// SetupRouter configures the Gin engine, middleware, and API routes.
func SetupRouter(store *storage.TaskStore) *gin.Engine {
	router := gin.New()
	router.Use(gin.Recovery())
	router.Use(middleware.RequestLogger())

	taskHandler := handlers.NewTaskHandler(store)

	v1 := router.Group("/api/v1")
	{
		tasks := v1.Group("/tasks")
		{
			tasks.GET("", taskHandler.GetTasks)
			tasks.GET("/:id", taskHandler.GetTaskByID)
			tasks.POST("", taskHandler.CreateTask)
			tasks.PUT("/:id", taskHandler.UpdateTask)
			tasks.DELETE("/:id", taskHandler.DeleteTask)
		}
	}

	return router
}
