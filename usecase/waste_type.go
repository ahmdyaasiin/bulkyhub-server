package usecase

import (
	"context"

	"github.com/ahmdyaasiin/bulkyhub-server/domain/dto"
)

func (u *Usecase) GetAllWasteType(ctx context.Context) ([]*dto.WasteType, error) {
	tx, err := u.tx.Begin(ctx, false)
	if err != nil {
		return nil, err
	}

	p, err := u.r.GetAllWasteType(ctx, tx.E)
	if err != nil {
		return nil, err
	}

	wasteTypes := make([]*dto.WasteType, len(p))
	for i, wt := range p {
		wasteTypes[i] = &dto.WasteType{
			Id:   wt.Id,
			Name: wt.Name,
		}
	}

	return wasteTypes, nil
}
