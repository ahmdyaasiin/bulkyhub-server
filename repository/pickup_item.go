package repository

import (
	"context"
	"database/sql"
	"fmt"
	"strings"

	"github.com/ahmdyaasiin/bulkyhub-server/domain/dto"
	"github.com/ahmdyaasiin/bulkyhub-server/domain/entity"
	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
)

func (r *Repository) InsertPickupItem(ctx context.Context, ext sqlx.ExtContext, data *entity.PickupItem) error {
	query := `
	INSERT INTO pickup_items (
		id,
		detail,
		quantity,
		photo_url,
		pickup_request_id,
		waste_type_id
	) VALUES (
		:id,
		:detail,
		:quantity,
		:photo_url,
		:pickup_request_id,
		:waste_type_id
	);
	`

	_, err := sqlx.NamedExecContext(ctx, ext, query, data)
	return err
}

func (r *Repository) UpdatePickupItem(ctx context.Context, ext sqlx.ExtContext, data *entity.PickupItem) error {
	query := `
	UPDATE
		pickup_items
	SET
		detail = :detail,
		quantity = :quantity,
		photo_url = :photo_url,
		waste_type_id = :waste_type_id,
		updated_at = NOW()
	WHERE
		id = :id
	`

	result, err := sqlx.NamedExecContext(ctx, ext, query, data)
	if err != nil {

		return err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {

		return err
	}

	if rowsAffected == 0 {
		return fmt.Errorf("pickup item not found")
	}

	return nil
}

func (r *Repository) getPickupItems(ctx context.Context, ext sqlx.ExtContext, pickupRequestID uuid.UUID) ([]entity.PickupItem, error) {
	query := `
		SELECT
			pi.id,
			pi.detail,
			pi.quantity,
			pi.photo_url,
			pi.created_at,
			pi.updated_at,
			pi.pickup_request_id,
			pi.waste_type_id,
			wt.name AS "type"
		FROM
			pickup_items pi
		JOIN waste_types wt
        	ON pi.waste_type_id = wt.id 
		WHERE
			pickup_request_id = :pickup_request_id
		ORDER BY
			created_at ASC
	`

	params := map[string]interface{}{
		"pickup_request_id": pickupRequestID,
	}

	rows, err := sqlx.NamedQueryContext(ctx, ext, query, params)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var items []entity.PickupItem
	for rows.Next() {
		var it entity.PickupItem
		if err := rows.StructScan(&it); err != nil {
			return nil, err
		}
		items = append(items, it)
	}

	return items, nil
}

func (r *Repository) GetPickupItem(ctx context.Context, ext sqlx.ExtContext, conditions dto.GetPickupItemParams) (*entity.PickupItem, error) {
	query := `
		SELECT
			pi.id,
			pi.detail,
			pi.quantity,
			pi.photo_url,
			pi.created_at,
			pi.updated_at,
			pi.pickup_request_id,
			pi.waste_type_id,
			wt.name AS "type"
		FROM
			pickup_items pi
		JOIN waste_types wt
        	ON pi.waste_type_id = wt.id 
	`

	c := r.qb.WhereConditions(conditions)
	if c != "" {
		c = strings.Replace(c, "id = ", "pi.id = ", 1)
		c = strings.Replace(c, "pickup_request_id = ", "pi.pickup_request_id = ", 1)

		query += fmt.Sprintf("WHERE %s", c)

		fmt.Println(query)
	}

	row, err := sqlx.NamedQueryContext(ctx, ext, query, conditions)
	if err != nil {
		return nil, err
	}
	defer row.Close()

	e := new(entity.PickupItem)

	if row.Next() {
		if err := row.StructScan(e); err != nil {
			return nil, err
		}

		return e, nil
	}

	return nil, sql.ErrNoRows
}

func (r *Repository) DeletePickupItem(ctx context.Context, ext sqlx.ExtContext, conditions dto.GetPickupItemParams) error {
	query := `
	DELETE FROM
		pickup_items
	`

	c := r.qb.WhereConditions(conditions)
	if c == "" {
		return fmt.Errorf("empty conditions - delete interest (prevent deleting all data)")
	}

	query += fmt.Sprintf(`WHERE %s`, c)

	row, err := sqlx.NamedExecContext(ctx, ext, query, conditions)
	if err != nil {
		return err
	}

	rowsAffected, err := row.RowsAffected()
	if err != nil {
		return err
	}

	if rowsAffected == 0 {
		return fmt.Errorf("pickup item not found")
	}

	return nil
}
