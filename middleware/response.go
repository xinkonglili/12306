package middleware

import (
	"12306/models"
	"github.com/gin-gonic/gin"
	"net/http"
)

// 统一响应格式
func Response(c *gin.Context, code int, message string, data interface{}) {
	c.JSON(http.StatusOK, models.Response{
		Code:    code,
		Message: message,
		Data:    data,
	})
}

// 成功响应
func Success(c *gin.Context, data interface{}) {
	Response(c, 0, "success", data)
}

// 错误响应
func Error(c *gin.Context, code int, message string) {
	Response(c, code, message, nil)
}

// 参数错误
func ParamError(c *gin.Context, message string) {
	Error(c, 400, message)
}

// 服务器内部错误
func ServerError(c *gin.Context, err error) {
	Error(c, 500, "服务器内部错误: "+err.Error())
}

// 未授权
func Unauthorized(c *gin.Context) {
	Error(c, 401, "未授权访问")
}

// 禁止访问
func Forbidden(c *gin.Context) {
	Error(c, 403, "禁止访问")
}
