package common

import (
	"context"
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

var DB *gorm.DB
var Ctx context.Context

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
