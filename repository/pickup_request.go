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

func (r *Repository) InsertPickupRequest(ctx context.Context, ext sqlx.ExtContext, data *entity.PickupRequest) error {
	query := `
	INSERT INTO pickup_requests (
		id,
		booking_code,
		name,
		email,
		whatsapp_number,
		full_address,
		photo_url,
		pickup_schedule_slot_id
	) VALUES (
		:id,
		:booking_code,
		:name,
		:email,
		:whatsapp_number,
		:full_address,
		:photo_url,
		:pickup_schedule_slot_id
	);
	`

	_, err := sqlx.NamedExecContext(ctx, ext, query, data)
	return err
}

func (r *Repository) GetPickupRequest(ctx context.Context, ext sqlx.ExtContext, conditions dto.GetPickupParams) (*entity.PickupRequest, error) {
	query := `
	SELECT
		pr.id,
		pr.booking_code,
		pr.name,
		pr.email,
		pr.whatsapp_number,
		pr.full_address,
		pr.photo_url,
		pr.status,
		pr.created_at,
		pr.updated_at,
		pr.pickup_schedule_slot_id,
		pr.truck_id,

		pss.schedule_date           AS schedule_date,
		pss.start_time              AS schedule_start_time,
		pss.capacity                AS schedule_capacity,
		pss.is_active               AS schedule_is_active,
		pss.service_area_id         AS schedule_service_area_id,

		t.name                      AS truck_name,
		t.email                     AS truck_email,
		t.plate_number              AS truck_plate_number,
		t.driver_name               AS truck_driver_name,
		t.status                    AS truck_status,
		t.created_at                AS truck_created_at,
		t.updated_at                AS truck_updated_at,

		sa.district                 AS schedule_district,
		sa.sub_district             AS schedule_sub_district,
		sa.community_number         AS schedule_community_number
	FROM
		pickup_requests pr
		LEFT JOIN pickup_schedule_slots pss
			ON pr.pickup_schedule_slot_id = pss.id
		LEFT JOIN trucks t
			ON pr.truck_id = t.id
		LEFT JOIN service_areas sa
        	ON pss.service_area_id = sa.id
	`

	c := r.qb.WhereConditions(conditions)
	if c != "" {
		c = strings.ReplaceAll(c, "id = ", "pr.id = ")
		c = strings.ReplaceAll(c, "booking_code = ", "pr.booking_code = ")

		query += fmt.Sprintf(" WHERE %s", c)
	}

	rows, err := sqlx.NamedQueryContext(ctx, ext, query, conditions)
	if err != nil {
		return nil, err
	}

	e := new(entity.PickupRequest)

	if !rows.Next() {
		rows.Close()
		return nil, sql.ErrNoRows
	}

	if err := rows.StructScan(e); err != nil {
		rows.Close()
		return nil, err
	}

	rows.Close()

	logs, err := r.getPickupRequestLogs(ctx, ext, e.ID)
	if err != nil {
		return nil, err
	}
	e.Logs = logs

	items, err := r.getPickupItems(ctx, ext, e.ID)
	if err != nil {
		return nil, err
	}
	e.Items = items

	return e, nil
}

func (r *Repository) GetAllPickupRequests(ctx context.Context, ext sqlx.ExtContext, conditions dto.GetPickupParams) ([]*entity.PickupRequest, error) {
	query := `
    SELECT
        pr.id,
        pr.booking_code,
        pr.name,
        pr.email,
        pr.whatsapp_number,
        pr.full_address,
        pr.photo_url,
        pr.status,
        pr.created_at,
        pr.updated_at,
        pr.pickup_schedule_slot_id,
        pr.truck_id,
        pss.schedule_date           AS schedule_date,
        pss.start_time              AS schedule_start_time,
        pss.capacity                AS schedule_capacity,
        pss.is_active               AS schedule_is_active,
        pss.service_area_id         AS schedule_service_area_id,
        t.name                      AS truck_name,
        t.email                     AS truck_email,
        t.plate_number              AS truck_plate_number,
        t.driver_name               AS truck_driver_name,
        t.status                    AS truck_status,
        t.created_at                AS truck_created_at,
        t.updated_at                AS truck_updated_at,
		sa.district                 AS schedule_district,
		sa.sub_district             AS schedule_sub_district,
		sa.community_number         AS schedule_community_number
    FROM
        pickup_requests pr
        LEFT JOIN pickup_schedule_slots pss
            ON pr.pickup_schedule_slot_id = pss.id
        LEFT JOIN trucks t
            ON pr.truck_id = t.id
		LEFT JOIN service_areas sa
        	ON pss.service_area_id = sa.id
    `

	c := r.qb.WhereConditions(conditions)
	if c != "" {
		c = strings.ReplaceAll(c, "id = ", "pr.id = ")
		c = strings.ReplaceAll(c, "booking_code = ", "pr.booking_code = ")
		query += fmt.Sprintf(" WHERE %s", c)
	}

	query += " ORDER BY pr.created_at DESC"

	rows, err := sqlx.NamedQueryContext(ctx, ext, query, conditions)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var pickupRequests []*entity.PickupRequest

	for rows.Next() {
		e := new(entity.PickupRequest)
		if err := rows.StructScan(e); err != nil {
			return nil, err
		}

		logs, err := r.getPickupRequestLogs(ctx, ext, e.ID)
		if err != nil {
			return nil, err
		}
		e.Logs = logs

		items, err := r.getPickupItems(ctx, ext, e.ID)
		if err != nil {
			return nil, err
		}
		e.Items = items

		pickupRequests = append(pickupRequests, e)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return pickupRequests, nil
}

func (r *Repository) GetPickupRequestCount(ctx context.Context, ext sqlx.ExtContext) (int64, error) {
	const query = `
        SELECT COUNT(*) 
        FROM pickup_requests;
    `

	var count int64
	if err := sqlx.GetContext(ctx, ext, &count, query); err != nil {
		return 0, err
	}

	return count, nil
}

func (r *Repository) UpdatePickupRequest(ctx context.Context, ext sqlx.ExtContext, data *entity.PickupRequest) error {
	query := `
	UPDATE
		pickup_requests
	SET
		status = :status,
		truck_id = :truck_id,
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
		return fmt.Errorf("pickup request not found")
	}

	return nil
}

func (r *Repository) CountPickupRequestsByScheduleSlotIDs(ctx context.Context, ext sqlx.ExtContext, ids []uuid.UUID) (int64, error) {
	if len(ids) == 0 {
		return 0, nil
	}

	query, args, err := sqlx.In("SELECT COUNT(*) FROM pickup_requests WHERE pickup_schedule_slot_id IN (?)", ids)
	if err != nil {
		return 0, err
	}

	query = ext.Rebind(query)
	var count int64
	if err := sqlx.GetContext(ctx, ext, &count, query, args...); err != nil {
		return 0, err
	}

	return count, nil
}