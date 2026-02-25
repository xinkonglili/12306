package services

import (
	"12306/database"
	"12306/models"
	"errors"
	"fmt"
	"gorm.io/gorm"
	"time"
)

type PaymentService struct{}

var PaymentSrv = new(PaymentService)

// ProcessPaymentSuccess 处理支付成功
func (ps *PaymentService) ProcessPaymentSuccess(orderNo, paymentMethod string, amount float64) error {
	db := database.GetDB()

	// 先检查订单是否存在
	var order models.Order
	if err := db.Where("order_no = ?", orderNo).First(&order).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return fmt.Errorf("订单不存在，请先创建订单。订单号: %s", orderNo)
		}
		return fmt.Errorf("查询订单失败: %v", err)
	}

	// 添加详细日志
	fmt.Printf("[支付成功] 订单号: %s, 用户ID: %d, 状态: %s, 金额: %.2f\n",
		orderNo, order.UserID, order.Status, order.Price)

	// 验证支付金额是否匹配
	if order.Price != amount {
		return fmt.Errorf("支付金额不匹配！订单金额: %.2f, 支付金额: %.2f", order.Price, amount)
	}

	// 开启事务
	tx := db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	// 再次检查订单（在事务中）
	var orderInTx models.Order
	if err := tx.Where("order_no = ?", orderNo).First(&orderInTx).Error; err != nil {
		tx.Rollback()
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errors.New("订单不存在，请先创建订单")
		}
		return fmt.Errorf("事务中查询订单失败: %v", err)
	}

	// 检查订单状态
	if orderInTx.Status != "pending" {
		tx.Rollback()
		return errors.New("订单状态异常，无法完成支付")
	}

	// 更新订单状态为已支付
	if err := tx.Model(&orderInTx).Updates(map[string]interface{}{
		"status":     "paid",
		"updated_at": time.Now(),
	}).Error; err != nil {
		tx.Rollback()
		return fmt.Errorf("更新订单状态失败: %v", err)
	}

	// 提交事务
	if err := tx.Commit().Error; err != nil {
		return fmt.Errorf("提交事务失败: %v", err)
	}

	return nil
}

// ProcessPaymentCancel 处理支付取消
func (ps *PaymentService) ProcessPaymentCancel(orderNo string) error {
	db := database.GetDB()

	// 开启事务
	tx := db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	// 查找订单
	var order models.Order
	if err := tx.Where("order_no = ?", orderNo).First(&order).Error; err != nil {
		tx.Rollback()
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errors.New("订单不存在")
		}
		return fmt.Errorf("查询订单失败: %v", err)
	}

	// 检查订单状态
	if order.Status != "pending" {
		tx.Rollback()
		return errors.New("订单状态异常，无法取消支付")
	}

	// 更新订单状态为已取消
	if err := tx.Model(&order).Updates(map[string]interface{}{
		"status":     "cancelled",
		"updated_at": time.Now(),
	}).Error; err != nil {
		tx.Rollback()
		return fmt.Errorf("更新订单状态失败: %v", err)
	}

	// 恢复座位库存
	if err := tx.Model(&models.TrainSeat{}).
		Where("train_id = ? AND seat_type_id = ? AND date = ?",
			order.TrainID, order.SeatTypeID, order.Date).
		Update("available_count", gorm.Expr("available_count + 1")).Error; err != nil {
		tx.Rollback()
		return fmt.Errorf("恢复座位库存失败: %v", err)
	}

	// 提交事务
	if err := tx.Commit().Error; err != nil {
		return fmt.Errorf("提交事务失败: %v", err)
	}

	return nil
}

// GetPaymentStatus 获取支付状态
func (ps *PaymentService) GetPaymentStatus(orderNo string) (map[string]interface{}, error) {
	db := database.GetDB()

	var order models.Order
	if err := db.Where("order_no = ?", orderNo).First(&order).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("订单不存在")
		}
		return nil, fmt.Errorf("查询订单失败: %v", err)
	}

	statusInfo := map[string]interface{}{
		"orderNo":   order.OrderNo,
		"status":    order.Status,
		"amount":    order.Price,
		"createdAt": order.CreatedAt,
	}

	// 添加状态描述
	switch order.Status {
	case "pending":
		statusInfo["statusDesc"] = "待支付"
	case "paid":
		statusInfo["statusDesc"] = "已支付"
	case "cancelled":
		statusInfo["statusDesc"] = "已取消"
	case "refunded":
		statusInfo["statusDesc"] = "已退款"
	default:
		statusInfo["statusDesc"] = "未知状态"
	}

	return statusInfo, nil
}

// ValidatePayment 验证支付信息
func (ps *PaymentService) ValidatePayment(orderNo string, expectedAmount float64) error {
	db := database.GetDB()

	var order models.Order
	if err := db.Where("order_no = ?", orderNo).First(&order).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errors.New("订单不存在")
		}
		return fmt.Errorf("查询订单失败: %v", err)
	}

	// 验证金额
	if order.Price != expectedAmount {
		return fmt.Errorf("支付金额不匹配，订单金额: %.2f, 支付金额: %.2f", order.Price, expectedAmount)
	}

	// 验证订单状态
	if order.Status != "pending" {
		return errors.New("订单状态不允许支付")
	}

	return nil
}
