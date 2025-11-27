package handler

import (
	"github.com/ahmdyaasiin/bulkyhub-server/domain/dto"
	"github.com/gofiber/fiber/v2"
)

func (h *Handler) GetAllServiceArea(c *fiber.Ctx) error {
	ctx := c.UserContext()

	req := dto.GetServiceAreaParams{
		District:        c.Query("district", ""),
		SubDistrict:     c.Query("sub_district", ""),
		CommunityNumber: c.Query("community_number", ""),
		IsActive:        true,
	}

	p, err := h.usecase.GetAllServiceArea(ctx, req)
	if err != nil {

		return err
	}

	return c.JSON(fiber.Map{
		"payload": p,
	})
}
