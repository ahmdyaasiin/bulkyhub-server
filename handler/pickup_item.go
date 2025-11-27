package handler

import (
	"github.com/ahmdyaasiin/bulkyhub-server/domain/dto"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

func (h *Handler) AddPickupItem(c *fiber.Ctx) error {
	ctx := c.UserContext()

	var req dto.UpsertPickupItemRequest
	if err := c.BodyParser(&req); err != nil {

		return err
	}

	req.BookingCode = c.Params("booking_code", "")

	p, err := h.usecase.AddPickupItem(ctx, req)
	if err != nil {
		return err
	}

	return c.JSON(fiber.Map{
		"payload": p,
	})
}

func (h *Handler) PutPickupItem(c *fiber.Ctx) error {
	ctx := c.UserContext()

	var req dto.UpsertPickupItemRequest
	if err := c.BodyParser(&req); err != nil {

		return err
	}

	id, err := uuid.Parse(c.Params("item_id", ""))
	if err != nil {
		return err
	}

	req.ID = id
	req.BookingCode = c.Params("booking_code", "")

	if err := h.usecase.PutPickupItem(ctx, req); err != nil {
		return err
	}

	return c.JSON(fiber.Map{
		"payload": nil,
	})
}

func (h *Handler) DeletePickupItem(c *fiber.Ctx) error {
	ctx := c.UserContext()

	id, err := uuid.Parse(c.Params("item_id", ""))
	if err != nil {
		return err
	}

	req := dto.GetPickupItemParams{
		Id: id,
	}

	if err := h.usecase.DeletePickupItem(ctx, req); err != nil {
		return err
	}

	return c.JSON(fiber.Map{
		"payload": nil,
	})
}
