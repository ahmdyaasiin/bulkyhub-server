package repository

import (
	"context"

	"github.com/ahmdyaasiin/bulkyhub-server/domain/entity"
	"github.com/jmoiron/sqlx"
)

func (r *Repository) GetAllWasteType(ctx context.Context, ext sqlx.ExtContext) ([]*entity.WasteType, error) {
	query := `
        SELECT
            id,
            name,
            created_at,
            updated_at
        FROM
            waste_types
    `

	var wasteTypes []*entity.WasteType
	if err := sqlx.SelectContext(ctx, ext, &wasteTypes, query); err != nil {
		return nil, err
	}

	return wasteTypes, nil
}
