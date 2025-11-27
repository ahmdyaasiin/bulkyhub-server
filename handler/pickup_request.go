package handler

import (
	"github.com/ahmdyaasiin/bulkyhub-server/domain/dto"
	"github.com/gofiber/fiber/v2"
)

func (h *Handler) CreatePickupRequest(c *fiber.Ctx) error {
	ctx := c.UserContext()

	var req dto.UpsertPickupRequest
	if err := c.BodyParser(&req); err != nil {

		return err
	}

	p, err := h.usecase.CreatePickupRequest(ctx, req)
	if err != nil {

		return err
	}

	return c.JSON(fiber.Map{
		"payload": p,
	})
}

func (h *Handler) GetPickupRequest(c *fiber.Ctx) error {
	ctx := c.UserContext()

	req := dto.GetPickupParams{
		BookingCode: c.Params("booking_code", ""),
	}

	p, err := h.usecase.GetPickupRequest(ctx, req)
	if err != nil {

		return err
	}

	return c.JSON(fiber.Map{
		"payload": p,
	})
}

func (h *Handler) UpdatePickupRequest(c *fiber.Ctx) error {
	ctx := c.UserContext()

	var req dto.UpdatePickupRequest
	if err := c.BodyParser(&req); err != nil {

		return err
	}

	req.BookingCode = c.Params("booking_code", "")

	if err := h.usecase.UpdatePickupRequest(ctx, req); err != nil {
		return err
	}

	return c.JSON(fiber.Map{
		"payload": nil,
	})
}

func (h *Handler) GetAllPickupRequests(c *fiber.Ctx) error {
	ctx := c.UserContext()

	p, err := h.usecase.GetAllPickupRequests(ctx)
	if err != nil {
		return err
	}

	return c.JSON(fiber.Map{
		"payload": p,
	})
}
