package seeder

import (
	"github.com/ahmdyaasiin/bulkyhub-server/domain/entity"
	"github.com/google/uuid"
)

var Trucks = []entity.Truck{
	{
		Id:          uuid.MustParse("019ab8b7-f311-7192-9ceb-19ef0802fb18"),
		Name:        "Truk A",
		Email:       "boegeng-sutejo@gmail.com",
		Password:    "123123123",
		PlateNumber: "N 1234 BW",
		DriverName:  "Boegeng Sutejo",
		Status:      "active",
	},
	{
		Id:          uuid.MustParse("019ab8b7-f311-7324-ae42-3ee0d4aeacc0"),
		Name:        "Truk B",
		Email:       "budi-sudarsono@gmail.com",
		Password:    "123123123",
		PlateNumber: "N 6969 DR",
		DriverName:  "Budi Sudarsono",
		Status:      "active",
	},
	{
		Id:          uuid.MustParse("019ab8b7-f311-72c3-960f-e95735fc8a7f"),
		Name:        "Truk C",
		Email:       "jundi-romadhon@gmail.com",
		Password:    "123123123",
		PlateNumber: "H 4646 EW",
		DriverName:  "Jundi Romadhon",
		Status:      "active",
	},
}
