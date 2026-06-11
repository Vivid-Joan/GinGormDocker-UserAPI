package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

type User struct {
	ID    uint   `gorm:"primaryKey;column:id"`
	Name  string `gorm:"size:255;column:name;not null" json:"name"`
	Email string `gorm:"size:255;column:email;unique;not null" json:"email"`
	Age   int    `gorm:"column:age;not null" json:"age"`
}

type Response struct {
	Code int         `json:"code"`
	Msg  string      `json:"msg"`
	Data interface{} `json:"data"`
}

func Success(c *gin.Context, data interface{}) {
	c.JSON(http.StatusOK, Response{
		Code: 200,
		Msg:  "success",
		Data: data,
	})
}

func Error(c *gin.Context, msg string) {
	c.JSON(http.StatusOK, Response{
		Code: 200,
		Msg:  msg,
	})
}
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

var DB *gorm.DB
var ctx context.Context

func init() {
	//连接数据库
	var err error
	maxRetries := 10
	for i := 0; i < maxRetries; i++ {
		DB, err = gorm.Open(mysql.Open(dsn()), &gorm.Config{})
		if err == nil {
			break
		}
		log.Printf("Failed to connect to database (attempt %d/%d): %v", i+1, maxRetries, err)
		time.Sleep(3 * time.Second)
	}
	if err != nil {
		log.Fatalf("failed to connect to database after %d attempts: %v", maxRetries, err)
	}

	ctx = context.Background()
	//自动迁移表结构
	if err := DB.AutoMigrate(&User{}); err != nil {
		log.Fatalf("failed to migrate database:%v", err)
	}
}

func CreateUser(c *gin.Context) {
	var user User
	if err := c.ShouldBindJSON(&user); err != nil {
		Error(c, "参数错误："+err.Error())
		return
	}

	if err := gorm.G[User](DB).Create(ctx, &user); err != nil {
		Error(c, "新增失败："+err.Error())
		return
	}
	Success(c, user)
}

func DeleteUser(c *gin.Context) {
	var user User
	if err := c.ShouldBindJSON(&user); err != nil {
		Error(c, "参数错误："+err.Error())
		return
	}
	if _, err := gorm.G[User](DB).Where("id = ?", user.ID).Delete(ctx); err != nil {
		Error(c, "删除失败："+err.Error())
		return
	}
	Success(c, nil)
}

func UpdateUser(c *gin.Context) {
	var user User
	if err := c.ShouldBindJSON(&user); err != nil {
		Error(c, "参数错误："+err.Error())
		return
	}

	if _, err := gorm.G[User](DB).Where("id = ?", user.ID).Updates(ctx, user); err != nil {
		Error(c, "修改失败："+err.Error())
		return
	}
	Success(c, nil)
}

func GetUser(c *gin.Context) {
	var user User
	if err := c.ShouldBindJSON(&user); err != nil {
		Error(c, "参数错误："+err.Error())
		return
	}

	if user.ID == 0 {
		allUsers, err := gorm.G[User](DB).Find(ctx)
		if err != nil {
			Error(c, "获取失败："+err.Error())
			return
		}
		Success(c, allUsers)
		return
	}

	findUser, err := gorm.G[User](DB).Where("id = ?", user.ID).First(ctx)
	if err != nil {
		Error(c, "获取失败："+err.Error())
		return
	}
	Success(c, findUser)
}

func Middleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		// ... check token, session, etc.
		c.Next()
	}
}

func main() {
	r := gin.Default()
	apiUsers := r.Group("/users")
	apiUsers.Use(Middleware())
	{
		apiUsers.POST("/", CreateUser)
		apiUsers.GET("/", GetUser)
		apiUsers.PUT("/", UpdateUser)
		apiUsers.DELETE("/", DeleteUser)
	}
	if err := r.Run(":8080"); err != nil {
		log.Fatal("server start failed:", err)
	}
}
