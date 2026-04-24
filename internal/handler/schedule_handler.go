package handler

import (
	"jadwal/internal/model"
	"jadwal/internal/service"
	"net/http"

	"github.com/labstack/echo/v4"
)

func HealthCheck(c echo.Context) error {
	return c.JSON(http.StatusOK, map[string]string{"message": "API is healthy"})
}

func GetSchedules(c echo.Context) error {
	data := service.GetSchedules()
	return c.JSON(http.StatusOK, data)
}

func CreateSchedule(c echo.Context) error {
	type Request struct {
		Title       string `json:"title"`
		Description string `json:"description"`
		Date        string `json:"date"`
		IsImportant bool   `json:"is_important"`
	}

	req := new(Request)

	if err := c.Bind(req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid request"})
	}

	result := service.CreateSchedule(model.Shedule{
		Title:       req.Title,
		Description: req.Description,
		Date:        req.Date,
		IsImportant: req.IsImportant,
	})
	return c.JSON(http.StatusCreated, result)
}
