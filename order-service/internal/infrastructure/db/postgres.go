package db

import (
	"context"
	"os"
	"time"

	"github.com/jackc/pgx/v5"
)

func NewPostgres() (*pgx.Conn, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	dsn := os.Getenv("ORDER_DB_DSN")
	if dsn == "" {
		panic("ORDER_DB_DSN is not set")
	}

	return pgx.Connect(ctx, dsn)
}
