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

func (r *Repository) GetPickupScheduleSlot(ctx context.Context, ext sqlx.ExtContext, conditions dto.GetScheduleSlotParams) (*entity.PickupScheduleSlot, error) {
	query := `
	SELECT
		id,
		schedule_date,
		start_time,
		capacity,
		is_active,
		created_at,
		updated_at,
		service_area_id
	FROM
		pickup_schedule_slots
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

	e := new(entity.PickupScheduleSlot)

	if row.Next() {
		if err := row.StructScan(e); err != nil {
			return nil, err
		}

		return e, nil
	}

	return nil, sql.ErrNoRows
}

func (r *Repository) GetAllPickupScheduleSlots(ctx context.Context, ext sqlx.ExtContext, conditions dto.GetScheduleSlotParams) ([]*entity.PickupScheduleSlot, error) {
	query := `
        SELECT
            id,
            schedule_date,
            start_time,
            capacity,
            is_active,
            created_at,
            updated_at,
            service_area_id
        FROM
            pickup_schedule_slots 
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

	slots := make([]*entity.PickupScheduleSlot, 0)

	for rows.Next() {
		e := new(entity.PickupScheduleSlot)
		if err := rows.StructScan(e); err != nil {
			return nil, err
		}
		slots = append(slots, e)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return slots, nil
}

func (r *Repository) UpdatePickupScheduleSlot(ctx context.Context, ext sqlx.ExtContext, data *entity.PickupScheduleSlot) error {
	query := `
	UPDATE
		pickup_schedule_slots
	SET
		schedule_date = :schedule_date,
		start_time = :start_time,
		capacity = :capacity,
		is_active = :is_active,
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
		return fmt.Errorf("pickup schedule slot not found")
	}

	return nil
}

func (r *Repository) GetPickupScheduleSlotsByServiceAreaAndDateRange(ctx context.Context, ext sqlx.ExtContext, serviceAreaID uuid.UUID, startDate string, endDate string) ([]*entity.PickupScheduleSlot, error) {
	query := `
	SELECT
		id,
		schedule_date,
		start_time,
		capacity,
		is_active,
		created_at,
		updated_at,
		service_area_id
	FROM
		pickup_schedule_slots
	WHERE
		service_area_id = $1
		AND schedule_date >= $2
		AND schedule_date <= $3
	ORDER BY
		schedule_date, start_time
	`

	rows, err := ext.QueryxContext(ctx, query, serviceAreaID, startDate, endDate)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	slots := make([]*entity.PickupScheduleSlot, 0)

	for rows.Next() {
		e := new(entity.PickupScheduleSlot)
		if err := rows.StructScan(e); err != nil {
			return nil, err
		}
		slots = append(slots, e)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return slots, nil
}

func (r *Repository) InsertManyPickupScheduleSlots(ctx context.Context, ext sqlx.ExtContext, slots []*entity.PickupScheduleSlot) error {
	if len(slots) == 0 {
		return nil
	}

	query := `
	INSERT INTO pickup_schedule_slots (
		id,
		schedule_date,
		start_time,
		capacity,
		is_active,
		service_area_id
	) VALUES
	`

	valueStrings := make([]string, 0, len(slots))
	valueArgs := make([]interface{}, 0, len(slots)*6)
	i := 1
	for _, s := range slots {
		valueStrings = append(valueStrings, fmt.Sprintf("($%d, $%d, $%d, $%d, $%d, $%d)", i, i+1, i+2, i+3, i+4, i+5))
		valueArgs = append(valueArgs, s.Id)
		valueArgs = append(valueArgs, s.ScheduleDate)
		valueArgs = append(valueArgs, s.StartTime)
		valueArgs = append(valueArgs, s.Capacity)
		valueArgs = append(valueArgs, s.IsActive)
		valueArgs = append(valueArgs, s.ServiceAreaId)
		i += 6
	}

	stmt := fmt.Sprintf("%s %s", query, strings.Join(valueStrings, ","))
	_, err := ext.ExecContext(ctx, stmt, valueArgs...)
	return err
}

func (r *Repository) DeletePickupScheduleSlotsByServiceAreaAndDateRange(ctx context.Context, ext sqlx.ExtContext, serviceAreaID uuid.UUID, startDate string, endDate string) error {
	query := `
	DELETE FROM
		pickup_schedule_slots
	WHERE
		service_area_id = $1
		AND schedule_date >= $2
		AND schedule_date <= $3
	`

	_, err := ext.ExecContext(ctx, query, serviceAreaID, startDate, endDate)
	return err
}