package main

import (
	"jadwal/internal/handler"

	"github.com/labstack/echo/v4"
)

func main() {

	e := echo.New()

	e.GET("/health", handler.HealthCheck)
	e.GET("/schedules", handler.GetSchedules)
	e.POST("/schedules", handler.CreateSchedule)

	e.Logger.Fatal(e.Start(":8080"))
}
