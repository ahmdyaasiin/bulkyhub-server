package dto

import "github.com/google/uuid"

type UpsertPickupRequest struct {
	Name           string `json:"name" validate:"required"`
	Email          string `json:"email" validate:"required,email"`
	WhatsappNumber string `json:"whatsapp_number" validate:"required"`
	FullAddress    string `json:"full_address" validate:"required"`
	ScheduleSlotId string `json:"schedule_slot_id" validate:"required"`
	PhotoUrl       string `json:"photo_url" validate:"required"`
}

type UpdatePickupRequest struct {
	BookingCode string
	Status      string `json:"status"`
	TruckID     string `json:"truck_id"`
}

type PickupRequestResponse struct {
	BookingCode     string                   `json:"booking_code"`
	Name            string                   `json:"name"`
	Email           string                   `json:"email"`
	WhatsappNumber  string                   `json:"whatsapp_number"`
	FullAddress     string                   `json:"full_address"`
	District        string                   `json:"district"`
	SubDistrict     string                   `json:"sub_district"`
	CommunityNumber string                   `json:"community_number"`
	PhotoUrl        string                   `json:"photo_url"`
	Status          string                   `json:"status"`
	Truck           TruckSimple              `json:"truck"`
	ScheduleSlot    PickupScheduleSlotSimple `json:"schedule_slot"`
	Logs            []PickupRequestLogSimple `json:"logs"`
	Items           []PickupItem             `json:"items"`
}

type GetPickupParams struct {
	Id          uuid.UUID `db:"id"`
	BookingCode string    `db:"booking_code"`
}
