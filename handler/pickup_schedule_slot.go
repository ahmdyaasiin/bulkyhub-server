package handler

import (
	"time"

	"github.com/ahmdyaasiin/bulkyhub-server/domain/dto"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

func (h *Handler) GetAllPickupScheduleSlots(c *fiber.Ctx) error {
	ctx := c.UserContext()

	serviceAreaIDStr := c.Query("service_area_id", "")

	var serviceAreaID uuid.UUID
	if serviceAreaIDStr != "" {
		id, err := uuid.Parse(serviceAreaIDStr)
		if err != nil {
			return err
		}

		serviceAreaID = id
	}

	req := dto.GetScheduleSlotParams{
		ServiceAreaId: serviceAreaID,
		ScheduleDate:  c.Query("schedule_date", ""),
	}

	p, err := h.usecase.GetAllPickupScheduleSlots(ctx, req)
	if err != nil {

		return err
	}

	return c.JSON(fiber.Map{
		"payload": p,
	})
}

func (h *Handler) GetOrCreatePickupSchedule(c *fiber.Ctx) error {
	ctx := c.UserContext()

	serviceAreaIDStr := c.Query("service_area_id")
	if serviceAreaIDStr == "" {
		return fiber.NewError(fiber.StatusBadRequest, "service_area_id is required")
	}

	serviceAreaID, err := uuid.Parse(serviceAreaIDStr)
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "invalid service_area_id")
	}

	startDateStr := c.Query("start_date")
	var startDate time.Time
	if startDateStr == "" {
		now := time.Now()
		startDate = time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	} else {
		startDate, err = time.Parse("2006-01-02", startDateStr)
		if err != nil {
			return fiber.NewError(fiber.StatusBadRequest, "invalid start_date format, should be YYYY-MM-DD")
		}
	}

	slots, err := h.usecase.GetOrCreatePickupSchedule(ctx, serviceAreaID, startDate)
	if err != nil {
		return err
	}

	return c.JSON(fiber.Map{
		"payload": slots,
	})
}
