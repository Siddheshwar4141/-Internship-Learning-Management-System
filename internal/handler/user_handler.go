package handler

import (
	"strconv"

	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"

	"go-user-age-api/internal/service"
	"go-user-age-api/internal/repository"
)

type Handler struct {
	Repo *repository.UserRepository
}

var validate = validator.New()

func (h *Handler) GetUser(c *fiber.Ctx) error {
	id, _ := strconv.Atoi(c.Params("id"))
	user, err := h.Repo.Q.GetUser(c.Context(), int32(id))
	if err != nil {
		return c.SendStatus(404)
	}
	return c.JSON(fiber.Map{
		"id":   user.ID,
		"name": user.Name,
		"dob":  user.Dob,
		"age":  service.CalculateAge(user.Dob),
	})
}