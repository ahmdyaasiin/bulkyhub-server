package repository

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/ahmdyaasiin/bulkyhub-server/domain/dto"
	"github.com/ahmdyaasiin/bulkyhub-server/domain/entity"
	"github.com/jmoiron/sqlx"
)

func (r *Repository) GetTruck(ctx context.Context, ext sqlx.ExtContext, conditions dto.GetTruckParams) (*entity.Truck, error) {
	query := `
	SELECT
		id,
		name,
		email,
		password,
		plate_number,
		driver_name,
		status,
		created_at,
		updated_at
	FROM
		trucks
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

	e := new(entity.Truck)

	if row.Next() {
		if err := row.StructScan(e); err != nil {
			return nil, err
		}

		return e, nil
	}

	return nil, sql.ErrNoRows
}

func (r *Repository) GetTrucks(ctx context.Context, ext sqlx.ExtContext, conditions dto.GetTruckParams) ([]*entity.Truck, error) {
	query := `
	SELECT
		id,
		name,
		email,
		password,
		plate_number,
		driver_name,
		status,
		created_at,
		updated_at
	FROM
		trucks
	`

	c := r.qb.WhereConditions(conditions)
	if c != "" {
		query += fmt.Sprintf(" WHERE %s", c)
	}

	rows, err := sqlx.NamedQueryContext(ctx, ext, query, conditions)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	trucks := make([]*entity.Truck, 0)

	for rows.Next() {
		e := new(entity.Truck)
		if err := rows.StructScan(e); err != nil {
			return nil, err
		}
		trucks = append(trucks, e)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return trucks, nil
}

func (r *Repository) InsertTruck(ctx context.Context, ext sqlx.ExtContext, data *entity.Truck) error {
	query := `
	INSERT INTO trucks (
		id,
		name,
		email,
		password,
		plate_number,
		driver_name,
		status
	) VALUES (
		:id,
		:name,
		:email,
		:password,
		:plate_number,
		:driver_name,
		:status
	);
	`

	_, err := sqlx.NamedExecContext(ctx, ext, query, data)
	return err
}

func (r *Repository) UpdateTruck(ctx context.Context, ext sqlx.ExtContext, data *entity.Truck) error {
	query := `
	UPDATE
		trucks
	SET
		name = :name,
		email = :email,
		password = :password,
		plate_number = :plate_number,
		driver_name = :driver_name,
		status = :status,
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
		return fmt.Errorf("truck not found")
	}

	return nil
}

func (r *Repository) DeleteTruck(ctx context.Context, ext sqlx.ExtContext, conditions dto.GetTruckParams) error {
	query := `
	DELETE FROM
		trucks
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
		return fmt.Errorf("truck not found")
	}

	return nil
}
