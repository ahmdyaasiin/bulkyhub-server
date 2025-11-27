package usecase

import (
	"context"

	"github.com/ahmdyaasiin/bulkyhub-server/domain/dto"
)

func (u *Usecase) GetAllServiceArea(ctx context.Context, req dto.GetServiceAreaParams) ([]*dto.ServiceArea, error) {
	tx, err := u.tx.Begin(ctx, false)
	if err != nil {
		return nil, err
	}

	p, err := u.r.GetAllServiceAreas(ctx, tx.E, req)
	if err != nil {
		return nil, err
	}

	serviceAreas := make([]*dto.ServiceArea, len(p))
	for i, sa := range p {
		serviceAreas[i] = &dto.ServiceArea{
			Id:              sa.Id,
			District:        sa.District,
			SubDistrict:     sa.SubDistrict,
			CommunityNumber: sa.CommunityNumber,
			IsActive:        sa.IsActive,
		}
	}

	return serviceAreas, nil
}
