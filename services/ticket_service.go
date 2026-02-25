package services

import (
	"12306/database"
	"12306/models"
	"12306/utils"
	"errors"
	"fmt"
	"gorm.io/gorm"
	"sync"
	"time"
)

type TicketService struct {
	lock sync.Mutex // 简单的互斥锁用于并发控制
}

var TicketSrv = new(TicketService)

// 查询可用车票
func (ts *TicketService) QueryTickets(req *models.TicketQueryRequest) ([]*models.TicketInfo, error) {
	db := database.GetDB()

	// 查询符合条件的列车
	var trains []models.Train
	if err := db.Where("start_station_id = ? AND end_station_id = ?", req.FromStationID, req.ToStationID).
		Find(&trains).Error; err != nil {
		return nil, err
	}

	var results []*models.TicketInfo

	for _, train := range trains {
		// 查询该列车指定日期的座位信息
		var trainSeats []models.TrainSeat
		query := db.Where("train_id = ? AND date = ?", train.ID, req.Date)

		// 如果指定了座位类型，进行过滤
		if len(req.SeatTypes) > 0 {
			query = query.Where("seat_type_id IN ?", req.SeatTypes)
		}

		if err := query.Preload("SeatType").Find(&trainSeats).Error; err != nil {
			continue
		}

		if len(trainSeats) == 0 {
			continue
		}

		// 构造返回结果
		ticketInfo := &models.TicketInfo{
			Train: train,
		}

		for _, seat := range trainSeats {
			seatInfo := models.SeatInfo{
				SeatType:       seat.SeatType,
				Price:          seat.Price,
				AvailableCount: seat.AvailableCount,
			}
			ticketInfo.SeatInfos = append(ticketInfo.SeatInfos, seatInfo)
		}

		results = append(results, ticketInfo)
	}

	return results, nil
}

// 创建订单（抢票核心逻辑）
func (ts *TicketService) CreateOrder(userID uint, req *models.CreateOrderRequest) (*models.Order, error) {
	ts.lock.Lock()
	defer ts.lock.Unlock()

	db := database.GetDB()

	// 开启事务
	tx := db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	// 1. 检查座位库存
	var trainSeat models.TrainSeat
	if err := tx.Where("train_id = ? AND seat_type_id = ? AND date = ?",
		req.TrainID, req.SeatTypeID, req.Date).First(&trainSeat).Error; err != nil {
		tx.Rollback()
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("未找到对应的座位信息")
		}
		return nil, err
	}

	// 2. 检查是否有余票
	if trainSeat.AvailableCount <= 0 {
		tx.Rollback()
		return nil, errors.New("该座位类型已售完")
	}

	// 3. 减少库存（关键步骤）
	if err := tx.Model(&trainSeat).Update("available_count", trainSeat.AvailableCount-1).Error; err != nil {
		tx.Rollback()
		return nil, fmt.Errorf("更新座位库存失败: %v", err)
	}

	// 4. 创建订单
	order := &models.Order{
		OrderNo:         utils.GenerateOrderNo(),
		UserID:          userID,
		TrainID:         req.TrainID,
		SeatTypeID:      req.SeatTypeID,
		Date:            time.Now(),
		PassengerName:   req.PassengerName,
		PassengerIDCard: req.PassengerIDCard,
		Price:           trainSeat.Price,
		Status:          "pending",
	}

	if err := tx.Create(order).Error; err != nil {
		tx.Rollback()
		return nil, fmt.Errorf("创建订单失败: %v", err)
	}

	// 5. 提交事务
	if err := tx.Commit().Error; err != nil {
		return nil, fmt.Errorf("提交事务失败: %v", err)
	}

	// 6. 预加载关联数据
	if err := db.Preload("User").Preload("Train").Preload("SeatType").First(&order, order.ID).Error; err != nil {
		return order, nil // 即使预加载失败也返回订单
	}

	return order, nil
}

// 获取用户订单列表
func (ts *TicketService) GetUserOrders(userID uint, pageReq *models.PageRequest) (*models.PageResult, error) {
	db := database.GetDB()

	var total int64
	var orders []models.Order

	// 计算总数
	db.Model(&models.Order{}).Where("user_id = ?", userID).Count(&total)

	// 分页查询
	offset := (pageReq.Page - 1) * pageReq.PageSize
	if err := db.Where("user_id = ?", userID).
		Preload("Train").
		Preload("SeatType").
		Offset(offset).
		Limit(pageReq.PageSize).
		Order("created_at DESC").
		Find(&orders).Error; err != nil {
		return nil, err
	}

	totalPage := int((total + int64(pageReq.PageSize) - 1) / int64(pageReq.PageSize))

	result := &models.PageResult{
		List:      orders,
		Page:      pageReq.Page,
		PageSize:  pageReq.PageSize,
		Total:     total,
		TotalPage: totalPage,
	}

	return result, nil
}

// 取消订单
func (ts *TicketService) CancelOrder(orderID, userID uint) error {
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
	if err := tx.Where("id = ? AND user_id = ?", orderID, userID).First(&order).Error; err != nil {
		tx.Rollback()
		return errors.New("订单不存在或无权限操作")
	}

	// 检查订单状态
	if order.Status != "pending" {
		tx.Rollback()
		return errors.New("只能取消待支付的订单")
	}

	// 更新订单状态
	if err := tx.Model(&order).Update("status", "cancelled").Error; err != nil {
		tx.Rollback()
		return err
	}

	// 恢复座位库存
	if err := tx.Model(&models.TrainSeat{}).
		Where("train_id = ? AND seat_type_id = ? AND date = ?",
			order.TrainID, order.SeatTypeID, order.Date).
		Update("available_count", gorm.Expr("available_count + 1")).Error; err != nil {
		tx.Rollback()
		return err
	}

	// 提交事务
	return tx.Commit().Error
}
