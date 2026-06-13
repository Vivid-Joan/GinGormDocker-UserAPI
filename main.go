package main

import (
	"context"
	"fmt"
	"log"
	"my-gorm/common"
	"my-gorm/routes"
	"os"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

func env(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func dsn() string {
	host := env("DB_HOST", "mysql")
	port := env("DB_PORT", "3306")
	user := env("DB_USER", "gorm")
	password := env("DB_PASSWORD", "gorm")
	dbname := env("DB_NAME", "gorm_demo")
	return fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?charset=utf8mb4&parseTime=True&loc=Local",
		user, password, host, port, dbname)
}

func init() {
	//连接数据库
	var err error
	maxRetries := 10
	for i := 0; i < maxRetries; i++ {
		common.DB, err = gorm.Open(mysql.Open(dsn()), &gorm.Config{})
		if err == nil {
			break
		}
		log.Printf("Failed to connect to database (attempt %d/%d): %v", i+1, maxRetries, err)
		time.Sleep(3 * time.Second)
	}
	if err != nil {
		log.Fatalf("failed to connect to database after %d attempts: %v", maxRetries, err)
	}

	common.Ctx = context.Background()
	//自动迁移表结构
	if err := common.DB.AutoMigrate(&common.User{}); err != nil {
		log.Fatalf("failed to migrate database:%v", err)
	}
}

func Middleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		// ... check token, session, etc.
		c.Next()
	}
}

func main() {
	r := gin.Default()

	api := r.Group("/api")
	api.Use(Middleware())
	routes.RegiterUserRoutes(api)

	if err := r.Run(":8080"); err != nil {
		log.Fatal("server start failed:", err)
	}
}
