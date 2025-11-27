package entity

import (
	"time"

	"github.com/google/uuid"
)

type Truck struct {
	Id          uuid.UUID `db:"id"`
	Name        string    `db:"name"`
	Email       string    `db:"email"`
	Password    string    `db:"password"`
	PlateNumber string    `db:"plate_number"`
	DriverName  string    `db:"driver_name"`
	Status      string    `db:"status"`
	CreatedAt   time.Time `db:"created_at"`
	UpdatedAt   time.Time `db:"updated_at"`
}
