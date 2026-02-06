package db

import (
	"context"
	"os"

	"github.com/jackc/pgx/v5"
)

func NewPostgres() (*pgx.Conn, error) {
	return pgx.Connect(context.Background(), os.Getenv("USER_DB_DSN"))
}
