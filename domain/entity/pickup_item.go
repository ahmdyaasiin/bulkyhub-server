package entity

import (
	"time"

	"github.com/google/uuid"
)

type PickupItem struct {
	Id              uuid.UUID `db:"id"`
	Detail          string    `db:"detail"`
	Quantity        int       `db:"quantity"`
	PhotoUrl        string    `db:"photo_url"`
	CreatedAt       time.Time `db:"created_at"`
	UpdatedAt       time.Time `db:"updated_at"`
	PickupRequestId uuid.UUID `db:"pickup_request_id"`
	WasteTypeId     uuid.UUID `db:"waste_type_id"`
	Type            string    `db:"type"`
}
