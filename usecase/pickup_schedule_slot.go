package usecase

import (
	"context"
	"fmt"
	"time"

	"github.com/ahmdyaasiin/bulkyhub-server/domain/dto"
	"github.com/ahmdyaasiin/bulkyhub-server/domain/entity"
	"github.com/google/uuid"
)

func (u *Usecase) GetAllPickupScheduleSlots(ctx context.Context, req dto.GetScheduleSlotParams) ([]*dto.PickupScheduleSlot, error) {
	tx, err := u.tx.Begin(ctx, false)
	if err != nil {
		return nil, err
	}

	p, err := u.r.GetAllPickupScheduleSlots(ctx, tx.E, req)
	if err != nil {
		return nil, err
	}

	slots := make([]*dto.PickupScheduleSlot, len(p))
	for i, s := range p {
		slots[i] = &dto.PickupScheduleSlot{
			Id:           s.Id,
			ScheduleDate: s.ScheduleDate.String(),
			StartTime:    s.StartTime.String(),
			Capacity:     s.Capacity,
			IsActive:     s.IsActive,
		}
	}

	return slots, nil
}

func (u *Usecase) GetOrCreatePickupSchedule(ctx context.Context, serviceAreaID uuid.UUID, startDate time.Time) ([]*dto.PickupScheduleSlot, error) {
	tx, err := u.tx.Begin(ctx, true)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	// Validate service area
	_, err = u.r.GetServiceArea(ctx, tx.E, dto.GetServiceAreaParams{Id: serviceAreaID})
	if err != nil {
		return nil, fmt.Errorf("service area not found")
	}

	endDate := startDate.AddDate(0, 0, 6)

	existingSlots, err := u.r.GetPickupScheduleSlotsByServiceAreaAndDateRange(ctx, tx.E, serviceAreaID, startDate.Format("2006-01-02"), endDate.Format("2006-01-02"))
	if err != nil {
		return nil, err
	}

	// Create a map for easy lookup
	existingSlotsMap := make(map[string]bool)
	for _, s := range existingSlots {
		key := fmt.Sprintf("%s-%s", s.ScheduleDate.Format("2006-01-02"), s.StartTime.Format("15:04:05"))
		existingSlotsMap[key] = true
	}

	newSlots := make([]*entity.PickupScheduleSlot, 0)
	timeSlots := []string{"09:00:00", "11:00:00", "13:00:00", "15:00:00", "17:00:00"}

	for i := 0; i < 7; i++ {
		scheduleDate := startDate.AddDate(0, 0, i)
		for _, ts := range timeSlots {
			key := fmt.Sprintf("%s-%s", scheduleDate.Format("2006-01-02"), ts)
			if !existingSlotsMap[key] {
				slotID, err := uuid.NewV7()
				if err != nil {
					return nil, err
				}
				startTime, err := time.Parse("15:04:05", ts)
				if err != nil {
					return nil, err
				}
				newSlots = append(newSlots, &entity.PickupScheduleSlot{
					Id:            slotID,
					ScheduleDate:  scheduleDate,
					StartTime:     startTime,
					Capacity:      10,
					IsActive:      true,
					ServiceAreaId: serviceAreaID,
				})
			}
		}
	}

	if len(newSlots) > 0 {
		if err := u.r.InsertManyPickupScheduleSlots(ctx, tx.E, newSlots); err != nil {
			return nil, err
		}
	}

	allSlots, err := u.r.GetPickupScheduleSlotsByServiceAreaAndDateRange(ctx, tx.E, serviceAreaID, startDate.Format("2006-01-02"), endDate.Format("2006-01-02"))
	if err != nil {
		return nil, err
	}

	slotDTOs := make([]*dto.PickupScheduleSlot, len(allSlots))
	for i, s := range allSlots {
		slotDTOs[i] = &dto.PickupScheduleSlot{
			Id:           s.Id,
			ScheduleDate: s.ScheduleDate.String(),
			StartTime:    s.StartTime.String(),
			Capacity:     s.Capacity,
			IsActive:     s.IsActive,
		}
	}

	if err := tx.Commit(); err != nil {
		return nil, err
	}

	return slotDTOs, nil
}
