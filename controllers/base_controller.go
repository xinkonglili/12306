package controllers

import (
	"12306/middleware"
	"12306/services"
	"github.com/gin-gonic/gin"
)

type BaseController struct{}

var BaseCtrl = new(BaseController)

// GetStations 获取所有车站
func (bc *BaseController) GetStations(c *gin.Context) {
	stations, err := services.BaseSrv.GetAllStations()
	if err != nil {
		middleware.ServerError(c, err)
		return
	}

	middleware.Success(c, stations)
}

// GetSeatTypes 获取所有座位类型
func (bc *BaseController) GetSeatTypes(c *gin.Context) {
	seatTypes, err := services.BaseSrv.GetAllSeatTypes()
	if err != nil {
		middleware.ServerError(c, err)
		return
	}

	middleware.Success(c, seatTypes)
}
