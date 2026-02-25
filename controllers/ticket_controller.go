package controllers

import (
	"12306/middleware"
	"12306/models"
	"12306/services"
	"github.com/gin-gonic/gin"
	"strconv"
)

type TicketController struct{}

var TicketCtrl = new(TicketController)

// QueryTickets 查询车票
func (tc *TicketController) QueryTickets(c *gin.Context) {
	var req models.TicketQueryRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		middleware.ParamError(c, "参数错误: "+err.Error())
		return
	}

	tickets, err := services.TicketSrv.QueryTickets(&req)
	if err != nil {
		middleware.ServerError(c, err)
		return
	}

	middleware.Success(c, tickets)
}

// CreateOrder 创建订单（抢票）
func (tc *TicketController) CreateOrder(c *gin.Context) {
	userID := c.MustGet("user_id").(uint)

	var req models.CreateOrderRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		middleware.ParamError(c, "参数错误: "+err.Error())
		return
	}

	order, err := services.TicketSrv.CreateOrder(userID, &req)
	if err != nil {
		middleware.Error(c, 400, err.Error())
		return
	}

	middleware.Success(c, order)
}

// GetUserOrders 获取用户订单列表
func (tc *TicketController) GetUserOrders(c *gin.Context) {
	// 1. 获取user_id
	userIDInterface, exists := c.Get("user_id")
	if !exists {
		c.JSON(401, gin.H{
			"code":    401,
			"message": "未登录或token无效",
		})
		return
	}

	// 2. 类型转换（兼容多种类型）
	var userID uint
	switch v := userIDInterface.(type) {
	case uint:
		userID = v
	case int:
		userID = uint(v)
	case int64:
		userID = uint(v)
	case uint64:
		userID = uint(v)
	case float64:
		userID = uint(v)
	default:
		c.JSON(500, gin.H{
			"code":    500,
			"message": "用户ID格式错误",
		})
		return
	}

	// 3. 解析分页参数
	pageStr := c.DefaultQuery("page", "1")
	pageSizeStr := c.DefaultQuery("page_size", "10")

	page, err := strconv.Atoi(pageStr)
	if err != nil || page < 1 {
		page = 1
	}

	pageSize, err := strconv.Atoi(pageSizeStr)
	if err != nil || pageSize < 1 || pageSize > 100 {
		pageSize = 10
	}

	pageReq := &models.PageRequest{
		Page:     page,
		PageSize: pageSize,
	}

	// 4. 调用Service查询订单（✅ 修复：直接使用userID，不要再.(uint)）
	result, err := services.TicketSrv.GetUserOrders(userID, pageReq)
	if err != nil {
		middleware.ServerError(c, err)
		return
	}

	// 5. 转换为前端期望的格式
	var frontendOrders []map[string]interface{}

	if orders, ok := result.List.([]models.Order); ok {
		for _, order := range orders {
			// 安全地获取关联数据
			trainNumber := ""
			fromStation := ""
			toStation := ""
			seatTypeName := ""

			// 获取车次信息
			if order.Train.ID != 0 {
				trainNumber = order.Train.TrainNo

				// 获取起始站和终点站
				if order.Train.StartStation.ID != 0 {
					fromStation = order.Train.StartStation.Name
				}
				if order.Train.EndStation.ID != 0 {
					toStation = order.Train.EndStation.Name
				}
			}

			// 获取座位类型
			if order.SeatType.ID != 0 {
				seatTypeName = order.SeatType.Name
			}

			frontendOrder := map[string]interface{}{
				"orderNo":       order.OrderNo,
				"status":        order.Status,
				"trainNumber":   trainNumber,
				"fromStation":   fromStation,
				"toStation":     toStation,
				"seatType":      seatTypeName,
				"passengerName": order.PassengerName,
				"price":         order.Price,
				"createdAt":     order.CreatedAt.Format("2006-01-02 15:04:05"),
			}
			frontendOrders = append(frontendOrders, frontendOrder)
		}
	} else {
		// 如果类型断言失败，返回空列表
		frontendOrders = []map[string]interface{}{}
	}

	// 6. 构造前端需要的分页结构
	frontendResult := struct {
		List      []map[string]interface{} `json:"list"`
		Page      int                      `json:"page"`
		PageSize  int                      `json:"page_size"`
		Total     int64                    `json:"total"`
		TotalPage int                      `json:"total_page"`
	}{
		List:      frontendOrders,
		Page:      result.Page,
		PageSize:  result.PageSize,
		Total:     result.Total,
		TotalPage: result.TotalPage,
	}

	middleware.Success(c, frontendResult)
}

// CancelOrder 取消订单
func (tc *TicketController) CancelOrder(c *gin.Context) {
	userID := c.MustGet("user_id").(uint)

	orderIDStr := c.Param("id")
	orderID, err := strconv.ParseUint(orderIDStr, 10, 64)
	if err != nil {
		middleware.ParamError(c, "订单ID格式错误")
		return
	}

	err = services.TicketSrv.CancelOrder(uint(orderID), userID)
	if err != nil {
		middleware.Error(c, 400, err.Error())
		return
	}

	middleware.Success(c, "订单取消成功")
}

// PublicQueryTickets 公共查询车票接口（无需认证）
func (tc *TicketController) PublicQueryTickets(c *gin.Context) {
	// 定义公共查询请求结构
	var req struct {
		FromStation string `json:"fromStation" binding:"required"`
		ToStation   string `json:"toStation" binding:"required"`
		TravelDate  string `json:"travelDate" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		middleware.ParamError(c, "参数错误: "+err.Error())
		return
	}

	// 将字符串转换为ID（这里简化处理，实际应该查询数据库）
	var fromStationID, toStationID uint
	switch req.FromStation {
	case "1":
		fromStationID = 1
	case "2":
		fromStationID = 2
	case "3":
		fromStationID = 3
	default:
		fromStationID = 1
	}

	switch req.ToStation {
	case "1":
		toStationID = 1
	case "2":
		toStationID = 2
	case "3":
		toStationID = 3
	default:
		toStationID = 2
	}

	// 构造标准查询请求
	standardReq := &models.TicketQueryRequest{
		FromStationID: fromStationID,
		ToStationID:   toStationID,
		Date:          req.TravelDate,
	}

	tickets, err := services.TicketSrv.QueryTickets(standardReq)
	if err != nil {
		middleware.ServerError(c, err)
		return
	}

	// 转换为前端期望的格式
	result := make([]map[string]interface{}, 0)
	for _, ticket := range tickets {
		item := map[string]interface{}{
			"trainNumber":       ticket.Train.TrainNo,
			"fromStation":       ticket.Train.StartStation.Name,
			"toStation":         ticket.Train.EndStation.Name,
			"departureTime":     ticket.Train.DepartureTime,
			"arrivalTime":       ticket.Train.ArrivalTime,
			"businessSeatPrice": 0.0,
			"firstClassPrice":   0.0,
			"secondClassPrice":  0.0,
		}

		// 设置各座位类型价格
		for _, seatInfo := range ticket.SeatInfos {
			switch seatInfo.SeatType.Code {
			case "SWZ": // 商务座
				item["businessSeatPrice"] = seatInfo.Price
			case "ZY": // 一等座
				item["firstClassPrice"] = seatInfo.Price
			case "ZE": // 二等座
				item["secondClassPrice"] = seatInfo.Price
			}
		}

		result = append(result, item)
	}

	middleware.Success(c, gin.H{
		"tickets": result,
	})
}
