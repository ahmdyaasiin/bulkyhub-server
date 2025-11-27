package entity

import (
	"time"

	"github.com/google/uuid"
)

type PickupRequestLog struct {
	Id              uuid.UUID `db:"id"`
	Detail          string    `db:"detail"`
	CreatedAt       time.Time `db:"created_at"`
	PickupRequestId uuid.UUID `db:"pickup_request_id"`
}
