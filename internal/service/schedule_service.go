package service

import (
	"jadwal/internal/model"
	"time"

	"github.com/google/uuid"
)

var schedules []model.Shedule

func GetSchedules() []model.Shedule {
	return schedules
}

func CreateSchedule(schedule model.Shedule) model.Shedule {
	newSchedule := model.Shedule{
		ID:          uuid.New().String(),
		Title:       schedule.Title,
		Description: schedule.Description,
		Date:        schedule.Date,
		IsImportant: schedule.IsImportant,
	}

	schedules = append(schedules, newSchedule)
	return newSchedule
}

func GetTodayImportantSchedules() []model.Shedule {
	today := time.Now().Format("2026-01-02")
	var todayImportantSchedules []model.Shedule

	for _, schedule := range schedules {
		if schedule.Date == today && schedule.IsImportant {
			todayImportantSchedules = append(todayImportantSchedules, schedule)
		}
	}

	return todayImportantSchedules
}
