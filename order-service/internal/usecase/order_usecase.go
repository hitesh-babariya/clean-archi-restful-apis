package usecase

import (
	"context"
	"time"

	"github.com/hitesh-babariya/clean-archi-restful-apis/order/internal/entity"
)

type OrderRepository interface {
	Create(ctx context.Context, o *entity.Order) error
}

type OrderUsecase struct {
	repo OrderRepository
}

func NewOrderUsecase(r OrderRepository) *OrderUsecase {
	return &OrderUsecase{repo: r}
}

func (u *OrderUsecase) CreateOrder(ctx context.Context, o *entity.Order) error {
	ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()

	return u.repo.Create(ctx, o)
}
