package models

import (
	"time"
)

// User 用户模型
type User struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	Username  string    `gorm:"size:50;not null;uniqueIndex" json:"username"`
	Password  string    `gorm:"size:255;not null" json:"-"`
	Phone     string    `gorm:"size:20;not null;uniqueIndex" json:"phone"`
	Email     string    `gorm:"size:100" json:"email"`
	RealName  string    `gorm:"size:50" json:"real_name"`
	IDCard    string    `gorm:"size:20;uniqueIndex" json:"id_card"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// TableName 指定表名
func (User) TableName() string {
	return "users"
}

// Station 车站模型
type Station struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	Name      string    `gorm:"size:50;not null;uniqueIndex" json:"name"`
	City      string    `gorm:"size:50;not null" json:"city"`
	Code      string    `gorm:"size:10;not null;uniqueIndex" json:"code"`
	CreatedAt time.Time `json:"created_at"`
}

func (Station) TableName() string {
	return "stations"
}

// Train 列车模型
type Train struct {
	ID             uint      `gorm:"primaryKey" json:"id"`
	TrainNo        string    `gorm:"size:20;not null;uniqueIndex" json:"train_no"`
	TrainType      string    `gorm:"size:1;not null" json:"train_type"` // G/D/C/Z/T/K
	StartStationID uint      `gorm:"not null" json:"start_station_id"`
	EndStationID   uint      `gorm:"not null" json:"end_station_id"`
	DepartureTime  string    `gorm:"not null" json:"departure_time"`
	ArrivalTime    string    `gorm:"not null" json:"arrival_time"`
	Duration       int       `gorm:"not null" json:"duration"` // 运行时长(分钟)
	CreatedAt      time.Time `json:"created_at"`

	// 关联关系
	StartStation Station `gorm:"foreignKey:StartStationID" json:"start_station"`
	EndStation   Station `gorm:"foreignKey:EndStationID" json:"end_station"`
}

func (Train) TableName() string {
	return "trains"
}

// SeatType 座位类型模型
type SeatType struct {
	ID   uint   `gorm:"primaryKey" json:"id"`
	Name string `gorm:"size:20;not null;uniqueIndex" json:"name"`
	Code string `gorm:"size:10;not null;uniqueIndex" json:"code"`
}

func (SeatType) TableName() string {
	return "seat_types"
}

// TrainSeat 列车座位库存模型
type TrainSeat struct {
	ID             uint      `gorm:"primaryKey" json:"id"`
	TrainID        uint      `gorm:"not null;uniqueIndex:uk_train_seat_date" json:"train_id"`
	SeatTypeID     uint      `gorm:"not null;uniqueIndex:uk_train_seat_date" json:"seat_type_id"`
	Date           time.Time `gorm:"not null;uniqueIndex:uk_train_seat_date" json:"date"`
	TotalCount     int       `gorm:"not null;default:0" json:"total_count"`
	AvailableCount int       `gorm:"not null;default:0" json:"available_count"`
	Price          float64   `gorm:"type:decimal(10,2);not null" json:"price"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`

	// 关联关系
	Train    Train    `gorm:"foreignKey:TrainID" json:"train"`
	SeatType SeatType `gorm:"foreignKey:SeatTypeID" json:"seat_type"`
}

func (TrainSeat) TableName() string {
	return "train_seats"
}

// Order 订单模型
type Order struct {
	ID              uint      `gorm:"primaryKey" json:"id"`
	OrderNo         string    `gorm:"size:50;not null;uniqueIndex" json:"order_no"`
	UserID          uint      `gorm:"not null;index" json:"user_id"`
	TrainID         uint      `gorm:"not null" json:"train_id"`
	SeatTypeID      uint      `gorm:"not null" json:"seat_type_id"`
	Date            time.Time `gorm:"not null" json:"date"`
	PassengerName   string    `gorm:"size:50;not null" json:"passenger_name"`
	PassengerIDCard string    `gorm:"size:20;not null" json:"passenger_id_card"`
	Price           float64   `gorm:"type:decimal(10,2);not null" json:"price"`
	Status          string    `gorm:"size:20;default:'pending'" json:"status"` // pending/paid/cancelled/refunded
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`

	// 关联关系
	User     User     `gorm:"foreignKey:UserID" json:"user"`
	Train    Train    `gorm:"foreignKey:TrainID" json:"train"`
	SeatType SeatType `gorm:"foreignKey:SeatTypeID" json:"seat_type"`
}

func (Order) TableName() string {
	return "orders"
}
