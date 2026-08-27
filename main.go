package main

import (
	"fmt"
	"github.com/gin-gonic/gin"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"os"
)

type Resource struct {
	gorm.Model
	Name        string  `json:"name"`
	Description string  `json:"description"`
	Value       float64 `json:"value"`
}

var db *gorm.DB

func main() {
	var err error
	// Local defaults keep the example easy to run; deployment values come from the environment.
	dsn := fmt.Sprintf(
		"host=%s user=%s password=%s dbname=%s port=%s sslmode=%s",
		getenv("TUTORING_DB_HOST", "localhost"),
		getenv("TUTORING_DB_USER", "postgres"),
		getenv("TUTORING_DB_PASSWORD", "local-only-password"),
		getenv("TUTORING_DB_NAME", "postgres"),
		getenv("TUTORING_DB_PORT", "5432"),
		getenv("TUTORING_DB_SSLMODE", "disable"),
	)
	db, err = gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		panic("Failed to connect to database")
	}

	// Migrate the schema
	err = db.AutoMigrate(&Resource{})
	if err != nil {
		return
	}

	// Set up Gin
	r := gin.Default()
	r.GET("/resources/:name", getResource)
	r.POST("/resources", createResource)
	r.PUT("/resources/:name", updateResource)
	r.DELETE("/resources/:name", deleteResource)

	err = r.Run()
	if err != nil {
		return
	} // By default, it serves on :8080
}

func getenv(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}

func getResource(c *gin.Context) {
	name := c.Param("name")
	var resource Resource
	result := db.Where("name = ?", name).First(&resource)

	if result.Error != nil {
		c.JSON(404, gin.H{"message": "Resource not found"})
		return
	}

	c.JSON(200, resource)
}

func createResource(c *gin.Context) {
	var newResource Resource
	if err := c.BindJSON(&newResource); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}

	db.Create(&newResource)
	c.JSON(201, newResource)
}

func updateResource(c *gin.Context) {
	name := c.Param("name")
	var updatedResource Resource

	if err := c.BindJSON(&updatedResource); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}

	var resource Resource
	if db.Where("name = ?", name).First(&resource).Error != nil {
		c.JSON(404, gin.H{"message": "Resource not found"})
		return
	}

	db.Model(&resource).Updates(updatedResource)
	c.JSON(200, updatedResource)
}

func deleteResource(c *gin.Context) {
	name := c.Param("name")
	var resource Resource
	if db.Where("name = ?", name).First(&resource).Error != nil {
		c.JSON(404, gin.H{"message": "Resource not found"})
		return
	}

	db.Delete(&resource)
	c.JSON(200, gin.H{"message": "Resource deleted"})
}
