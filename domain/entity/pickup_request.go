package entity

import (
	"time"

	"github.com/google/uuid"
)

type PickupRequest struct {
	ID             uuid.UUID  `db:"id"`
	BookingCode    string     `db:"booking_code"`
	Name           string     `db:"name"`
	Email          string     `db:"email"`
	WhatsappNumber string     `db:"whatsapp_number"`
	FullAddress    string     `db:"full_address"`
	PhotoURL       string     `db:"photo_url"`
	Status         string     `db:"status"`
	CreatedAt      time.Time  `db:"created_at"`
	UpdatedAt      time.Time  `db:"updated_at"`
	PickupSlotID   uuid.UUID  `db:"pickup_schedule_slot_id"`
	TruckID        *uuid.UUID `db:"truck_id"`

	ScheduleDate        time.Time `db:"schedule_date"`
	ScheduleStartTime   time.Time `db:"schedule_start_time"`
	ScheduleCapacity    int       `db:"schedule_capacity"`
	ScheduleIsActive    bool      `db:"schedule_is_active"`
	ScheduleServiceArea uuid.UUID `db:"schedule_service_area_id"`

	TruckName        *string    `db:"truck_name"`
	TruckEmail       *string    `db:"truck_email"`
	TruckPlateNumber *string    `db:"truck_plate_number"`
	TruckDriverName  *string    `db:"truck_driver_name"`
	TruckStatus      *string    `db:"truck_status"`
	TruckCreatedAt   *time.Time `db:"truck_created_at"`
	TruckUpdatedAt   *time.Time `db:"truck_updated_at"`

	District        string `db:"schedule_district"`
	SubDistrict     string `db:"schedule_sub_district"`
	CommunityNumber string `db:"schedule_community_number"`

	Logs  []PickupRequestLog `db:"-"`
	Items []PickupItem       `db:"-"`
}
