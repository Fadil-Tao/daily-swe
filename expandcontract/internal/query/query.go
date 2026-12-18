package query

import (
	"context"

	"github.com/Fadil-Tao/daily-swe/expandcontract/internal/model"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Query struct {
	pool *pgxpool.Pool
}

func NewQuery(pool *pgxpool.Pool) *Query {
	return &Query{
		pool: pool,
	}
}

func (q *Query) InsertOrder(ctx context.Context, o *model.Order) error {
	// V1 old column only
	sql := `INSERT INTO orders (user_id, merchant_id, total_price, status, address)
		VALUES ($1, $2, $3, $4, $5) RETURNING id, created_at`

	// V2 starts to write to both old and new
	// sql := `INSERT INTO orders (user_id, merchant_id, total_price, total_cost, status, address)
	// 	VALUES ($1, $2, $3::bigint, $3::bigint, $4, $5) RETURNING id, created_at`

	// V3 new column only
	// sql := `INSERT INTO orders (user_id, merchant_id, total_cost, status, address)
	// 	VALUES ($1, $2, $3, $4, $5) RETURNING id, created_at`

	return q.pool.QueryRow(ctx, sql,
		o.UserID, o.MerchantID, o.TotalCost, o.Status, o.Address,
	).Scan(&o.ID, &o.CreatedAt)
}

func (q *Query) GetOrder(ctx context.Context, id int64) (model.Order, error) {
	// V1
	sql := `SELECT id, user_id, merchant_id, total_price, status, address, created_at
		FROM orders WHERE id = $1`

	// V2 and V3 : this version we read the new column version
	// sql := `SELECT id, user_id, merchant_id, total_cost, status, address, created_at
	// 	FROM orders WHERE id = $1`

	var o model.Order
	err := q.pool.QueryRow(ctx, sql, id).Scan(
		&o.ID, &o.UserID, &o.MerchantID, &o.TotalCost, &o.Status, &o.Address, &o.CreatedAt,
	)
	return o, err
}
