package repository

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/ahmdyaasiin/bulkyhub-server/domain/dto"
	"github.com/ahmdyaasiin/bulkyhub-server/domain/entity"
	"github.com/jmoiron/sqlx"
)

func (r *Repository) GetAdmin(ctx context.Context, ext sqlx.ExtContext, conditions dto.GetAdminParams) (*entity.Admin, error) {
	query := `
	SELECT
		id,
		email,
		password,
		created_at,
		updated_at
	FROM
		admins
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

	e := new(entity.Admin)

	if row.Next() {
		if err := row.StructScan(e); err != nil {
			return nil, err
		}

		return e, nil
	}

	return nil, sql.ErrNoRows
}
