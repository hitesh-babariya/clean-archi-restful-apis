package repository

import (
	"context"

	"github.com/hitesh-babariya/clean-archi-restful-apis/user/internal/entity"

	"github.com/jackc/pgx/v5"
)

type userRepository struct {
	db *pgx.Conn
}

func NewUserRepository(db *pgx.Conn) *userRepository {
	return &userRepository{db: db}
}

func (r *userRepository) Create(ctx context.Context, u *entity.User) error {
	return r.db.QueryRow(
		ctx,
		`INSERT INTO users(name, email) VALUES ($1,$2) RETURNING id`,
		u.Name, u.Email,
	).Scan(&u.ID)
}

func (r *userRepository) GetByID(ctx context.Context, id int64) (*entity.User, error) {
	u := &entity.User{}
	err := r.db.QueryRow(
		ctx,
		`SELECT id, name, email FROM users WHERE id=$1`,
		id,
	).Scan(&u.ID, &u.Name, &u.Email)

	return u, err
}
