package controllers

import (
	"12306/middleware"
	"12306/services"
	"github.com/gin-gonic/gin"
)

type PaymentController struct{}

var PaymentCtrl = new(PaymentController)

// PaymentSuccess 支付成功回调
func (pc *PaymentController) PaymentSuccess(c *gin.Context) {
	var req struct {
		OrderNo       string  `json:"orderNo" binding:"required"`
		PaymentMethod string  `json:"paymentMethod" binding:"required"`
		Amount        float64 `json:"amount" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		middleware.ParamError(c, "参数错误: "+err.Error())
		return
	}

	// 调用服务层处理支付成功
	err := services.PaymentSrv.ProcessPaymentSuccess(req.OrderNo, req.PaymentMethod, req.Amount)
	if err != nil {
		middleware.Error(c, 400, err.Error())
		return
	}

	middleware.Success(c, gin.H{
		"message": "支付成功",
		"orderNo": req.OrderNo,
	})
}

// PaymentCancel 支付取消
func (pc *PaymentController) PaymentCancel(c *gin.Context) {
	var req struct {
		OrderNo string `json:"orderNo" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		middleware.ParamError(c, "参数错误: "+err.Error())
		return
	}

	// 调用服务层处理支付取消
	err := services.PaymentSrv.ProcessPaymentCancel(req.OrderNo)
	if err != nil {
		middleware.Error(c, 400, err.Error())
		return
	}

	middleware.Success(c, gin.H{
		"message": "支付已取消",
		"orderNo": req.OrderNo,
	})
}

// GetPaymentStatus 获取支付状态
func (pc *PaymentController) GetPaymentStatus(c *gin.Context) {
	orderNo := c.Query("orderNo")
	if orderNo == "" {
		middleware.ParamError(c, "订单号不能为空")
		return
	}

	status, err := services.PaymentSrv.GetPaymentStatus(orderNo)
	if err != nil {
		middleware.ServerError(c, err)
		return
	}

	middleware.Success(c, status)
}
