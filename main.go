package main

import (
	"encoding/json"
	"net/http"
	"os"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
)

// Task مدل تسک‌ها
type Task struct {
	ID        int       `json:"id"`
	Title     string    `json:"title"`
	Done      bool      `json:"done"`
	Priority  int       `json:"priority"`
	Due       string    `json:"due,omitempty"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

var dbPath = "tasks.json"

// loadTasks بارگذاری تسک‌ها
func loadTasks() []Task {
	file, err := os.ReadFile(dbPath)
	if err != nil {
		return []Task{}
	}
	var tasks []Task
	json.Unmarshal(file, &tasks)
	return tasks
}

// saveTasks ذخیره تسک‌ها
func saveTasks(tasks []Task) {
	data, _ := json.MarshalIndent(tasks, "", "  ")
	os.WriteFile(dbPath, data, 0644)
}

func main() {
	r := gin.Default()

	// سرو استاتیک
	r.StaticFile("/", "./static/index.html")
	r.Static("/static", "./static")

	// --- API ---
	r.GET("/api/tasks", func(c *gin.Context) {
		c.JSON(http.StatusOK, loadTasks())
	})

	r.POST("/api/tasks", func(c *gin.Context) {
		var input Task
		if err := c.ShouldBindJSON(&input); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		tasks := loadTasks()
		input.ID = len(tasks) + 1
		input.CreatedAt = time.Now()
		input.UpdatedAt = time.Now()
		tasks = append(tasks, input)
		saveTasks(tasks)
		c.JSON(http.StatusOK, input)
	})

	r.PUT("/api/tasks/:id", func(c *gin.Context) {
		id, _ := strconv.Atoi(c.Param("id"))
		tasks := loadTasks()
		for i := range tasks {
			if tasks[i].ID == id {
				var input Task
				if err := c.ShouldBindJSON(&input); err != nil {
					c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
					return
				}
				if input.Title != "" {
					tasks[i].Title = input.Title
				}
				tasks[i].Done = input.Done
				if input.Priority > 0 {
					tasks[i].Priority = input.Priority
				}
				if input.Due != "" {
					tasks[i].Due = input.Due
				}
				tasks[i].UpdatedAt = time.Now()
				saveTasks(tasks)
				c.JSON(http.StatusOK, tasks[i])
				return
			}
		}
		c.JSON(http.StatusNotFound, gin.H{"error": "Task not found"})
	})

	r.DELETE("/api/tasks/:id", func(c *gin.Context) {
		id, _ := strconv.Atoi(c.Param("id"))
		tasks := loadTasks()
		newTasks := []Task{}
		for _, t := range tasks {
			if t.ID != id {
				newTasks = append(newTasks, t)
			}
		}
		saveTasks(newTasks)
		c.JSON(http.StatusOK, gin.H{"status": "deleted"})
	})

	r.Run(":8080")
}
