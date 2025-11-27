package repository

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/ahmdyaasiin/bulkyhub-server/domain/dto"
	"github.com/ahmdyaasiin/bulkyhub-server/domain/entity"
	"github.com/jmoiron/sqlx"
)

func (r *Repository) GetServiceArea(ctx context.Context, ext sqlx.ExtContext, conditions dto.GetServiceAreaParams) (*entity.ServiceArea, error) {
	query := `
	SELECT
		id,
		district,
		sub_district,
		community_number,
		is_active
	FROM
		service_areas
	`

	c := r.qb.WhereConditions(conditions)
	if c != "" {
		query += fmt.Sprintf(`WHERE %s`, c)
	}

	row, err := sqlx.NamedQueryContext(ctx, ext, query, conditions)
	if err != nil {
		return nil, err
	}
	defer row.Close()

	e := new(entity.ServiceArea)

	if row.Next() {
		if err := row.StructScan(e); err != nil {
			return nil, err
		}

		return e, nil
	}

	return nil, sql.ErrNoRows
}

func (r *Repository) GetAllServiceAreas(ctx context.Context, ext sqlx.ExtContext, conditions dto.GetServiceAreaParams) ([]*entity.ServiceArea, error) {
	query := `
        SELECT
            id,
            district,
            sub_district,
            community_number,
            is_active
        FROM
            service_areas 
    `

	c := r.qb.WhereConditions(conditions)
	if c != "" {
		query += fmt.Sprintf(`WHERE %s`, c)
	}

	rows, err := sqlx.NamedQueryContext(ctx, ext, query, conditions)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	serviceAreas := make([]*entity.ServiceArea, 0)

	for rows.Next() {
		e := new(entity.ServiceArea)
		if err := rows.StructScan(e); err != nil {
			return nil, err
		}
		serviceAreas = append(serviceAreas, e)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return serviceAreas, nil
}
