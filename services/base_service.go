package services

import (
	"12306/database"
	"12306/models"
)

type BaseService struct{}

var BaseSrv = new(BaseService)

// 获取所有车站
func (bs *BaseService) GetAllStations() ([]models.Station, error) {
	db := database.GetDB()

	var stations []models.Station
	if err := db.Find(&stations).Error; err != nil {
		return nil, err
	}

	return stations, nil
}

// 根据ID获取车站
func (bs *BaseService) GetStationByID(id uint) (*models.Station, error) {
	db := database.GetDB()

	var station models.Station
	if err := db.First(&station, id).Error; err != nil {
		return nil, err
	}

	return &station, nil
}

// 获取所有座位类型
func (bs *BaseService) GetAllSeatTypes() ([]models.SeatType, error) {
	db := database.GetDB()

	var seatTypes []models.SeatType
	if err := db.Find(&seatTypes).Error; err != nil {
		return nil, err
	}

	return seatTypes, nil
}
