package dto

import "github.com/google/uuid"

type PickupItem struct {
	ID       uuid.UUID `json:"id"`
	Detail   string    `json:"detail"`
	Quantity int       `json:"quantity"`
	PhotoUrl string    `json:"photo_url"`
	Type     string    `json:"type"`
}

type UpsertPickupItemRequest struct {
	WasteTypeId string `json:"waste_type_id"`
	Detail      string `json:"detail"`
	Quantity    int    `json:"quantity"`
	PhotoUrl    string `json:"photo_url"`
	BookingCode string
	ID          uuid.UUID
}

type GetPickupItemParams struct {
	Id              uuid.UUID `db:"id"`
	PickupRequestId uuid.UUID `db:"pickup_request_id"`
}
