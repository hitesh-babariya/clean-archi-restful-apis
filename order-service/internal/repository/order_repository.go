package repository

import (
	"context"

	"github.com/hitesh-babariya/clean-archi-restful-apis/order/internal/entity"

	"github.com/jackc/pgx/v5"
)

type orderRepository struct {
	db *pgx.Conn
}

func NewOrderRepository(db *pgx.Conn) *orderRepository {
	return &orderRepository{db: db}
}

func (r *orderRepository) Create(ctx context.Context, o *entity.Order) error {
	return r.db.QueryRow(
		ctx,
		`INSERT INTO orders(user_id, amount) VALUES ($1,$2) RETURNING id`,
		o.UserID, o.Amount,
	).Scan(&o.ID)
}
