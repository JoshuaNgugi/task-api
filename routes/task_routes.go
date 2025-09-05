package routes

import (
	"github.com/JoshuaNgugi/task-api/controllers"
	"github.com/gin-gonic/gin"
)

func RegisterTaskRoutes(r *gin.Engine) {
	r.POST("/tasks", controllers.CreateTask)
}
