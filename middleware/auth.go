package middleware

import (
	"12306/services"
	"github.com/gin-gonic/gin"
)

// AuthRequired 需要登录的中间件
func AuthRequired() gin.HandlerFunc {
	return func(c *gin.Context) {
		// 从Header中获取token
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			Unauthorized(c)
			c.Abort()
			return
		}

		// 解析Bearer token
		var token string
		if len(authHeader) > 7 && authHeader[:7] == "Bearer " {
			token = authHeader[7:]
		} else {
			token = authHeader
		}

		// 验证token
		user, err := services.UserSrv.GetUserByToken(token)
		if err != nil {
			Unauthorized(c)
			c.Abort()
			return
		}

		// 将用户信息存储到上下文中
		c.Set("user_id", user.ID)
		c.Set("user", user)
		c.Next()
	}
}
