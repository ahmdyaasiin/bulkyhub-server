package seeder

import (
	"github.com/ahmdyaasiin/bulkyhub-server/domain/entity"
	"github.com/google/uuid"
)

var Admins = []entity.Admin{
	{
		Id:       uuid.MustParse("019ab7a7-dbe6-773b-9414-20a74209e9f3"),
		Email:    "admin@bulkyhub.id",
		Password: "123123123",
	},
}
