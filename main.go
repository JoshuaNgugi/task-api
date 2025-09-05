package main

import (
	"github.com/JoshuaNgugi/task-api/config"
	"github.com/JoshuaNgugi/task-api/models"
	"github.com/JoshuaNgugi/task-api/routes"
	"github.com/gin-gonic/gin"
)

func main() {
	config.ConnectDB()

	config.DB.AutoMigrate(&models.Task{})

	r := gin.Default()
	routes.RegisterTaskRoutes(r)

	r.Run(":8080")
}
