package main

import (
	"12306/config"
	"12306/database"
	"12306/models"
	"fmt"
)

func main() {
	config.LoadConfig()
	database.InitDB()
	defer database.CloseDB()

	var seats []models.TrainSeat
	database.GetDB().Preload("Train").Preload("SeatType").Find(&seats)

	fmt.Println("座位价格信息：")
	for _, seat := range seats {
		fmt.Printf("车次: %s, 座位类型: %s, 价格: %.2f, 余票: %d\n",
			seat.Train.TrainNo, seat.SeatType.Name, seat.Price, seat.AvailableCount)
	}
}
