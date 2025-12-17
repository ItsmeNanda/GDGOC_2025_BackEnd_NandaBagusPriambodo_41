package main

import (
	"net/http"
	"github.com/gin-gonic/gin"
)

type Task struct {
	ID     string `json:"id"`
	Title  string `json:"title"`
	Status string `json:"status"`
}

var tasks = []Task{
	{ID: "1", Title: "First Penugasan GDGOC", Status: "Selesai"},
}

func main() {
	r := gin.Default()

	//GET
	r.GET("/tasks", func(c *gin.Context) {
		c.JSON(http.StatusOK, tasks)
	})

	//POST
	r.POST("/tasks", func(c *gin.Context) {
		var newTask Task
		if err := c.ShouldBindJSON(&newTask); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		tasks = append(tasks, newTask)
		c.JSON(http.StatusCreated, newTask)
	})

	//PUT
	r.PUT("/tasks/:id", func(c *gin.Context) {
		id := c.Param("id")
		var updatedTask Task
		if err := c.ShouldBindJSON(&updatedTask); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		for i, t := range tasks {
			if t.ID == id {
				tasks[i].Title = updatedTask.Title
				tasks[i].Status = updatedTask.Status
				c.JSON(http.StatusOK, tasks[i])
				return
			}
		}
		c.JSON(http.StatusNotFound, gin.H{"message": "Tugas tidak ditemukan"})
	})

	r.Run(":9090")
}
