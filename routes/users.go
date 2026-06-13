package routes

import (
	"my-gorm/common"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func RegiterUserRoutes(rg *gin.RouterGroup) {
	apiUsers := rg.Group("/users")
	{
		apiUsers.POST("/", CreateUser)
		apiUsers.GET("/", GetUser)
		apiUsers.PUT("/", UpdateUser)
		apiUsers.DELETE("/", DeleteUser)
	}
}

func CreateUser(c *gin.Context) {
	var user common.User
	if err := c.ShouldBindJSON(&user); err != nil {
		common.Error(c, "参数错误："+err.Error())
		return
	}

	if err := gorm.G[common.User](common.DB).Create(common.Ctx, &user); err != nil {
		common.Error(c, "新增失败："+err.Error())
		return
	}
	common.Success(c, user)
}

func DeleteUser(c *gin.Context) {
	var user common.User
	if err := c.ShouldBindJSON(&user); err != nil {
		common.Error(c, "参数错误："+err.Error())
		return
	}
	if _, err := gorm.G[common.User](common.DB).Where("id = ?", user.ID).Delete(common.Ctx); err != nil {
		common.Error(c, "删除失败："+err.Error())
		return
	}
	common.Success(c, nil)
}

func UpdateUser(c *gin.Context) {
	var user common.User
	if err := c.ShouldBindJSON(&user); err != nil {
		common.Error(c, "参数错误："+err.Error())
		return
	}

	if _, err := gorm.G[common.User](common.DB).Where("id = ?", user.ID).Updates(common.Ctx, user); err != nil {
		common.Error(c, "修改失败："+err.Error())
		return
	}
	common.Success(c, nil)
}

func GetUser(c *gin.Context) {
	var user common.User
	if err := c.ShouldBindJSON(&user); err != nil {
		common.Error(c, "参数错误："+err.Error())
		return
	}

	if user.ID == 0 {
		allUsers, err := gorm.G[common.User](common.DB).Find(common.Ctx)
		if err != nil {
			common.Error(c, "获取失败："+err.Error())
			return
		}
		common.Success(c, allUsers)
		return
	}

	findUser, err := gorm.G[common.User](common.DB).Where("id = ?", user.ID).First(common.Ctx)
	if err != nil {
		common.Error(c, "获取失败："+err.Error())
		return
	}
	common.Success(c, findUser)
}
