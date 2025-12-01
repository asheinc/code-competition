package main

import (
	"fmt"
	"log"
	"os"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

var DB *gorm.DB

func getDSN() string {
	user := os.Getenv("MYSQL_USER") 
	pass := os.Getenv("MYSQL_PASSWORD") 
	name := os.Getenv("MYSQL_DATABASE") 
	
	return fmt.Sprintf("%s:%s@tcp(db:3306)/%s?charset=utf8mb4&parseTime=True&loc=Local", user, pass, name)
}

func initDB() {
	dsn := getDSN()
	var err error

	for i := 0; i < 10; i++ {
		DB, err = gorm.Open(mysql.Open(dsn), &gorm.Config{})
		if err == nil {
			log.Println("Database connection successful!")
			return
		}
		log.Printf("Attempt %d: Failed to connect to database. Retrying in 2 seconds...", i+1)
		time.Sleep(2 * time.Second)
	}
	log.Fatalf("Failed to connect to database after multiple retries: %v", err)
}

func main() {
	initDB()

	ginMode := os.Getenv("GIN_MODE")
	if ginMode != "" {
		gin.SetMode(ginMode)
	} else {
		gin.SetMode(gin.DebugMode) 
	}
	router := gin.Default()

	router.GET("/", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "success", "message": "GO"})
	})

	router.GET("/db-test", func(c *gin.Context) {
		if DB == nil {
			c.JSON(500, gin.H{"status": "error", "message": "Database not initialized"})
			return
		}

		
		sqlDB, err := DB.DB()
		if err != nil {
			c.JSON(500, gin.H{"status": "error", "message": "Failed to get DB instance"})
			return
		}
		
		if err := sqlDB.Ping(); err != nil {
			c.JSON(500, gin.H{"status": "error", "message": fmt.Sprintf("Ping failed: %v", err)})
			return
		}

		var dbVersion string
		
		result := DB.Raw("SELECT VERSION()").Scan(&dbVersion)

		if result.Error != nil {
			c.JSON(500, gin.H{"status": "error", "message": fmt.Sprintf("Query failed: %v", result.Error)})
			return
		}

		c.JSON(200, gin.H{"status": "success", "message": "Database connection verified!", "db_version": dbVersion})
	})
    
	router.Run(":8080")
}