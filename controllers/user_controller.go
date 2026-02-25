package controllers

import (
	"12306/middleware"
	"12306/models"
	"12306/services"
	"github.com/gin-gonic/gin"
)

type UserController struct{}

var UserCtrl = new(UserController)

// Register 用户注册
func (uc *UserController) Register(c *gin.Context) {
	var req models.UserRegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		middleware.ParamError(c, "参数错误: "+err.Error())
		return
	}

	user, err := services.UserSrv.Register(&req)
	if err != nil {
		middleware.Error(c, 400, err.Error())
		return
	}

	middleware.Success(c, user)
}

// Login 用户登录
func (uc *UserController) Login(c *gin.Context) {
	var req models.UserLoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		middleware.ParamError(c, "参数错误: "+err.Error())
		return
	}

	token, user, err := services.UserSrv.Login(&req)
	if err != nil {
		middleware.Error(c, 400, err.Error())
		return
	}

	response := map[string]interface{}{
		"token": token,
		"user":  user,
	}

	middleware.Success(c, response)
}

// GetUserInfo 获取用户信息
func (uc *UserController) GetUserInfo(c *gin.Context) {
	userID := c.MustGet("user_id").(uint)

	user, err := services.UserSrv.GetUserByID(userID)
	if err != nil {
		middleware.ServerError(c, err)
		return
	}

	middleware.Success(c, user)
}
