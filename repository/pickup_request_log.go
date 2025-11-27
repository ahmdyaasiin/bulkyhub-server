package repository

import (
	"context"

	"github.com/ahmdyaasiin/bulkyhub-server/domain/entity"
	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
)

func (r *Repository) InsertPickupRequestLog(ctx context.Context, ext sqlx.ExtContext, data entity.PickupRequestLog) error {
	query := `
	INSERT INTO pickup_request_logs (
		id,
		detail,
		pickup_request_id
	) VALUES (
		:id,
		:detail,
		:pickup_request_id
	);
	`

	_, err := sqlx.NamedExecContext(ctx, ext, query, data)
	return err
}

func (r *Repository) GetPickupRequestLogCount(ctx context.Context, ext sqlx.ExtContext, pickupRequestID uuid.UUID) (int64, error) {
	const query = `
    SELECT COUNT(*) 
    FROM pickup_request_logs
    WHERE pickup_request_id = $1
`

	var count int64
	if err := sqlx.GetContext(ctx, ext, &count, query, pickupRequestID); err != nil {
		return 0, err
	}

	return count, nil
}

func (r *Repository) getPickupRequestLogs(ctx context.Context, ext sqlx.ExtContext, pickupRequestID uuid.UUID) ([]entity.PickupRequestLog, error) {
	query := `
		SELECT
			id,
			detail,
			created_at,
			pickup_request_id
		FROM
			pickup_request_logs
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

	var logs []entity.PickupRequestLog
	for rows.Next() {
		var l entity.PickupRequestLog
		if err := rows.StructScan(&l); err != nil {
			return nil, err
		}
		logs = append(logs, l)
	}

	return logs, nil
}
