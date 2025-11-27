package handler

import (
	"github.com/gofiber/fiber/v2"
)

func (h *Handler) GetAllWasteType(c *fiber.Ctx) error {
	ctx := c.UserContext()

	p, err := h.usecase.GetAllWasteType(ctx)
	if err != nil {

		return err
	}

	return c.JSON(fiber.Map{
		"payload": p,
	})
}
