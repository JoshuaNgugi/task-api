package controllers

import (
	"net/http"
	"time"

	"github.com/JoshuaNgugi/task-api/config"
	"github.com/JoshuaNgugi/task-api/models"
	"github.com/gin-gonic/gin"
)

// Create Task
func CreateTask(c *gin.Context) {
	var task models.Task
	if err := c.ShouldBindJSON(&task); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Title is required and must be unique
	if task.Title == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Title is required"})
		return
	}

	// DueDate must be in the future
	if task.DueDate.Before(time.Now()) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Due date must be in the future"})
		return
	}

	config.DB.Create(&task)
	c.JSON(http.StatusCreated, task)
}
