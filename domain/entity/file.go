package entity

import (
	"time"

	"github.com/google/uuid"
)

type File struct {
	Id        uuid.UUID `db:"id"`
	Key       string    `db:"key"`
	CreatedAt time.Time `db:"created_at"`
}
