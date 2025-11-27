package seeder

import (
	"github.com/ahmdyaasiin/bulkyhub-server/domain/entity"
	"github.com/google/uuid"
)

var ServiceAreas = []entity.ServiceArea{
	{
		Id:              uuid.MustParse("019ab607-667a-7631-9b1e-88f88ae2f8b3"),
		District:        "Blimbing",
		SubDistrict:     "Arjosari",
		CommunityNumber: "01",
		IsActive:        true,
	},
	{
		Id:              uuid.MustParse("019ab8b3-01e7-72f0-a037-c377dcc65923"),
		District:        "Blimbing",
		SubDistrict:     "Arjosari",
		CommunityNumber: "02",
		IsActive:        true,
	},
	{
		Id:              uuid.MustParse("019ab8b3-01e7-7e0f-9f4f-1962da8c40ac"),
		District:        "Blimbing",
		SubDistrict:     "Arjosari",
		CommunityNumber: "03",
		IsActive:        true,
	},
	{
		Id:              uuid.MustParse("019ab607-d70a-7b5b-b5de-8acd6b952248"),
		District:        "Lowokwaru",
		SubDistrict:     "Ketawanggede",
		CommunityNumber: "01",
		IsActive:        true,
	},
	{
		Id:              uuid.MustParse("019ab8b3-67c5-7390-a2cf-6e4f1732611c"),
		District:        "Lowokwaru",
		SubDistrict:     "Ketawanggede",
		CommunityNumber: "02",
		IsActive:        true,
	},
	{
		Id:              uuid.MustParse("019ab8b3-67c5-764d-82e1-0c7ae5a4d400"),
		District:        "Lowokwaru",
		SubDistrict:     "Ketawanggede",
		CommunityNumber: "03",
		IsActive:        true,
	},
}
