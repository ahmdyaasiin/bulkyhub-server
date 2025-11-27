package dto

import "github.com/google/uuid"

type ServiceArea struct {
	Id              uuid.UUID `json:"id"`
	District        string    `json:"district"`
	SubDistrict     string    `json:"sub_district"`
	CommunityNumber string    `json:"community_number"`
	IsActive        bool      `json:"is_active"`
}

type GetServiceAreaParams struct {
	Id              uuid.UUID `db:"id"`
	District        string    `db:"district"`
	SubDistrict     string    `db:"sub_district"`
	CommunityNumber string    `db:"community_number"`
	IsActive        bool      `db:"is_active"`
}
