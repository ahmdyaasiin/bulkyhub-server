package dto

import "github.com/google/uuid"

type Truck struct {
	ID          uuid.UUID `json:"id"`
	Name        string    `json:"name"`
	Email       string    `json:"email"`
	PlateNumber string    `json:"plate_number"`
	DriverName  string    `json:"driver_name"`
	Status      string    `json:"status"`
}

type TruckSimple struct {
	Name        *string `json:"name,omitempty"`
	PlateNumber *string `json:"plate_number,omitempty"`
	DriverName  *string `json:"driver_name,omitempty"`
}

type CreateTruckRequest struct {
	Email       string `json:"email"`
	Password    string `json:"password"`
	DriverName  string `json:"driver_name"`
	Name        string `json:"name"`
	PlateNumber string `json:"plate_number"`
}

type UpdateTruckRequest struct {
	ID          uuid.UUID
	Email       string `json:"email"`
	Password    string `json:"password"`
	DriverName  string `json:"driver_name"`
	Name        string `json:"name"`
	PlateNumber string `json:"plate_number"`
	Status      string `json:"status"`
}

type GetTruckParams struct {
	ID          uuid.UUID `db:"id"`
	PlateNumber string    `db:"plate_number"`
	Email       string    `db:"email"`
}

type LoginTruckResponse struct {
	Token string `json:"token"`
	Truck Truck  `json:"truck"`
}
