package api

import (
	"12306/controllers"
	"12306/middleware"
	"github.com/gin-gonic/gin"
)

func RegisterRoutes(r *gin.Engine) {
	// 允许跨域
	r.Use(func(c *gin.Context) {
		c.Header("Access-Control-Allow-Origin", "*")
		c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS, HEAD")
		c.Header("Access-Control-Allow-Headers", "Origin, Content-Type, Accept, Authorization, X-Requested-With")
		c.Header("Access-Control-Allow-Credentials", "true")

		if c.Request.Method == "OPTIONS" {
			c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS, HEAD")
			c.Header("Access-Control-Allow-Headers", "Origin, Content-Type, Accept, Authorization, X-Requested-With")
			c.Header("Access-Control-Allow-Credentials", "true")
			c.AbortWithStatus(204)
			return
		}

		c.Next()
	})

	// 基础路由组
	base := r.Group("/api/base")
	{
		base.GET("/stations", controllers.BaseCtrl.GetStations)
		base.GET("/seat-types", controllers.BaseCtrl.GetSeatTypes)
	}

	// 用户路由组
	user := r.Group("/api/user")
	{
		user.POST("/register", controllers.UserCtrl.Register)
		user.POST("/login", controllers.UserCtrl.Login)
		user.GET("/info", middleware.AuthRequired(), controllers.UserCtrl.GetUserInfo)
	}

	// 车票路由组
	ticket := r.Group("/api/ticket")
	ticket.Use(middleware.AuthRequired())
	{
		ticket.POST("/query", controllers.TicketCtrl.QueryTickets)
		ticket.POST("/order", controllers.TicketCtrl.CreateOrder)
		ticket.GET("/orders", controllers.TicketCtrl.GetUserOrders)
		ticket.DELETE("/order/:id", controllers.TicketCtrl.CancelOrder)
	}

	// 支付路由组
	payment := r.Group("/api/payment")
	payment.Use(middleware.AuthRequired())
	{
		payment.POST("/success", controllers.PaymentCtrl.PaymentSuccess)
		payment.POST("/cancel", controllers.PaymentCtrl.PaymentCancel)
		payment.GET("/status", controllers.PaymentCtrl.GetPaymentStatus)
	}

	// 公共车票查询接口（无需认证）
	r.POST("/api/tickets", controllers.TicketCtrl.PublicQueryTickets)

	// 健康检查
	r.GET("/health", func(c *gin.Context) {
		middleware.Success(c, gin.H{"status": "ok"})
	})

	// 静态文件服务（前端页面）
	r.Static("/static", "./frontend")
	r.StaticFile("/", "./frontend/index.html") // 直接提供根页面

}
