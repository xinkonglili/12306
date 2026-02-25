package models

// 统一响应结构
type Response struct {
	Code    int         `json:"code"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
}

// 分页请求参数
type PageRequest struct {
	Page     int `form:"page" binding:"min=1"`
	PageSize int `form:"page_size" binding:"min=1,max=100"`
}

// 分页响应结果
type PageResult struct {
	List      interface{} `json:"list"`
	Page      int         `json:"page"`
	PageSize  int         `json:"page_size"`
	Total     int64       `json:"total"`
	TotalPage int         `json:"total_page"`
}

// 用户相关请求
type UserRegisterRequest struct {
	Username string `json:"username" binding:"required,min=3,max=20"`
	Password string `json:"password" binding:"required,min=6"`
	Phone    string `json:"phone" binding:"required"`
	Email    string `json:"email"`
	RealName string `json:"real_name"`
	IDCard   string `json:"id_card"`
}

type UserLoginRequest struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

// 车票查询请求
type TicketQueryRequest struct {
	FromStationID uint   `json:"from_station_id" binding:"required"`
	ToStationID   uint   `json:"to_station_id" binding:"required"`
	Date          string `json:"date" binding:"required"`
	SeatTypes     []uint `json:"seat_types"` // 可选的座位类型
}

// 车票查询结果
type TicketInfo struct {
	Train     Train      `json:"train"`
	SeatInfos []SeatInfo `json:"seat_infos"`
}

type SeatInfo struct {
	SeatType       SeatType `json:"seat_type"`
	Price          float64  `json:"price"`
	AvailableCount int      `json:"available_count"`
}

// 下单请求
type CreateOrderRequest struct {
	TrainID         uint   `json:"train_id" binding:"required"`
	SeatTypeID      uint   `json:"seat_type_id" binding:"required"`
	Date            string `json:"date" binding:"required"`
	PassengerName   string `json:"passenger_name" binding:"required"`
	PassengerIDCard string `json:"passenger_id_card" binding:"required,len=18"`
}
