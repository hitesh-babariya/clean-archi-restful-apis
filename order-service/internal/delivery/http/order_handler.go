package http

import (
	"github.com/hitesh-babariya/clean-archi-restful-apis/order/internal/entity"
	"github.com/hitesh-babariya/clean-archi-restful-apis/order/internal/usecase"

	"github.com/gofiber/fiber/v2"
)

type OrderHandler struct {
	uc *usecase.OrderUsecase
}

func NewOrderHandler(uc *usecase.OrderUsecase) *OrderHandler {
	return &OrderHandler{uc: uc}
}

func (h *OrderHandler) CreateOrder(c *fiber.Ctx) error {
	var req entity.Order
	if err := c.BodyParser(&req); err != nil {
		return fiber.ErrBadRequest
	}

	if err := h.uc.CreateOrder(c.Context(), &req); err != nil {
		return fiber.ErrInternalServerError
	}

	return c.JSON(req)
}
