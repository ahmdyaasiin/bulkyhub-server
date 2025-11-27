package handler

import (
	"github.com/ahmdyaasiin/bulkyhub-server/domain/dto"
	"github.com/gofiber/fiber/v2"
)

func (h *Handler) CreateFile(c *fiber.Ctx) error {
	ctx := c.UserContext()

	var req dto.CreateFileRequest
	if err := c.BodyParser(&req); err != nil {

		return err
	}

	p, err := h.usecase.CreateFile(ctx, req)
	if err != nil {

		return err
	}

	return c.JSON(fiber.Map{
		"payload": p,
	})
}
