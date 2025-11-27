package dto

import "github.com/google/uuid"

type PickupScheduleSlot struct {
	Id           uuid.UUID `json:"id"`
	ScheduleDate string    `json:"schedule_date"`
	StartTime    string    `json:"start_time"`
	Capacity     int       `json:"capacity"`
	IsActive     bool      `json:"is_active"`
}

type PickupScheduleSlotSimple struct {
	ScheduleDate string `json:"schedule_date"`
	StartTime    string `json:"start_time"`
}

type GetScheduleSlotParams struct {
	Id            uuid.UUID `db:"id"`
	ServiceAreaId uuid.UUID `db:"service_area_id"`
	ScheduleDate  string    `db:"schedule_date"`
}
