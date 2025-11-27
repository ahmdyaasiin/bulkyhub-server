package seeder

import (
	"github.com/ahmdyaasiin/bulkyhub-server/domain/entity"
	"github.com/google/uuid"
)

var WasteTypes = []entity.WasteType{
	{
		Id:   uuid.MustParse("019ab60e-7c93-74d4-b16d-64c930452f1a"),
		Name: "Furnitur & Perabot",
	},
	{
		Id:   uuid.MustParse("019ab60e-7c93-72cc-948c-8c3e72a45d87"),
		Name: "Elektronik Besar",
	},
	{
		Id:   uuid.MustParse("019ab60e-7c93-79d3-8003-31f02d70b2cc"),
		Name: "Puing Ringan",
	},
	{
		Id:   uuid.MustParse("019ab60e-7c93-7471-b70e-6920612fcf15"),
		Name: "Lain-lain",
	},
}
