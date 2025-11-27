package entity

import (
	"time"

	"github.com/google/uuid"
)

type PickupScheduleSlot struct {
	Id            uuid.UUID `db:"id"`
	ScheduleDate  time.Time `db:"schedule_date"`
	StartTime     time.Time `db:"start_time"`
	Capacity      int       `db:"capacity"`
	IsActive      bool      `db:"is_active"`
	CreatedAt     time.Time `db:"created_at"`
	UpdatedAt     time.Time `db:"updated_at"`
	ServiceAreaId uuid.UUID `db:"service_area_id"`
}
