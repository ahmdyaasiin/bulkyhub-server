package entity

import "github.com/google/uuid"

type ServiceArea struct {
	Id              uuid.UUID `db:"id"`
	District        string    `db:"district"`
	SubDistrict     string    `db:"sub_district"`
	CommunityNumber string    `db:"community_number"`
	IsActive        bool      `db:"is_active"`
}
