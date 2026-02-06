package http

import (
	"strconv"

	"github.com/hitesh-babariya/clean-archi-restful-apis/user/internal/entity"
	"github.com/hitesh-babariya/clean-archi-restful-apis/user/internal/usecase"

	"github.com/gofiber/fiber/v2"
)

type UserHandler struct {
	uc *usecase.UserUsecase
}

func NewUserHandler(uc *usecase.UserUsecase) *UserHandler {
	return &UserHandler{uc: uc}
}

func (h *UserHandler) CreateUser(c *fiber.Ctx) error {
	var req entity.User
	if err := c.BodyParser(&req); err != nil {
		return fiber.ErrBadRequest
	}

	if err := h.uc.CreateUser(c.Context(), &req); err != nil {
		return fiber.ErrInternalServerError
	}

	return c.JSON(req)
}

func (h *UserHandler) GetUser(c *fiber.Ctx) error {
	id, _ := strconv.ParseInt(c.Params("id"), 10, 64)

	user, err := h.uc.GetUser(c.Context(), id)
	if err != nil {
		return fiber.ErrNotFound
	}

	return c.JSON(user)
}
