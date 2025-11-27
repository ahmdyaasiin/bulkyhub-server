package handler

import (
	"github.com/ahmdyaasiin/bulkyhub-server/domain/dto"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

func (h *Handler) LoginTruck(c *fiber.Ctx) error {
	ctx := c.UserContext()

	var req dto.LoginRequest
	if err := c.BodyParser(&req); err != nil {

		return err
	}

	p, err := h.usecase.LoginTruck(ctx, req)
	if err != nil {

		return err
	}

	return c.JSON(fiber.Map{
		"payload": p,
	})
}

func (h *Handler) CreateTruck(c *fiber.Ctx) error {
	ctx := c.UserContext()

	var req dto.CreateTruckRequest
	if err := c.BodyParser(&req); err != nil {

		return err
	}

	p, err := h.usecase.CreateTruck(ctx, req)
	if err != nil {

		return err
	}

	return c.JSON(fiber.Map{
		"payload": p,
	})
}

func (h *Handler) UpdateTruck(c *fiber.Ctx) error {
	ctx := c.UserContext()

	var req dto.UpdateTruckRequest
	if err := c.BodyParser(&req); err != nil {

		return err
	}

	idStr := c.Params("truck_id", "")

	id, err := uuid.Parse(idStr)
	if err != nil {
		return err
	}

	req.ID = id

	p, err := h.usecase.UpdateTruck(ctx, req)
	if err != nil {
		return err
	}

	return c.JSON(fiber.Map{
		"payload": p,
	})
}
func (h *Handler) GetTruck(c *fiber.Ctx) error {
	ctx := c.UserContext()

	idStr := c.Params("truck_id", "")

	id, err := uuid.Parse(idStr)
	if err != nil {
		return err
	}

	req := dto.GetTruckParams{
		ID: id,
	}

	p, err := h.usecase.GetTruck(ctx, req)
	if err != nil {

		return err
	}

	return c.JSON(fiber.Map{
		"payload": p,
	})
}

func (h *Handler) GetAllTruck(c *fiber.Ctx) error {
	ctx := c.UserContext()

	p, err := h.usecase.GetAllTrucks(ctx, dto.GetTruckParams{})
	if err != nil {
		return err
	}

	return c.JSON(fiber.Map{
		"payload": p,
	})
}

func (h *Handler) DeleteTruck(c *fiber.Ctx) error {
	ctx := c.UserContext()

	id, err := uuid.Parse(c.Params("truck_id", ""))
	if err != nil {
		return err
	}

	req := dto.GetTruckParams{
		ID: id,
	}

	if err := h.usecase.DeleteTruck(ctx, req); err != nil {
		return err
	}

	return c.JSON(fiber.Map{
		"payload": nil,
	})
}
