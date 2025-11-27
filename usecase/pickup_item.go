package usecase

import (
	"context"

	"github.com/ahmdyaasiin/bulkyhub-server/domain/dto"
	"github.com/ahmdyaasiin/bulkyhub-server/domain/entity"
	"github.com/google/uuid"
)

func (u *Usecase) AddPickupItem(ctx context.Context, req dto.UpsertPickupItemRequest) (*dto.PickupItem, error) {
	tx, err := u.tx.Begin(ctx, false)
	if err != nil {
		return nil, err
	}

	pickupItemId, err := uuid.NewV7()
	if err != nil {
		return nil, err
	}

	params := dto.GetPickupParams{
		BookingCode: req.BookingCode,
	}

	_pickupRequest, err := u.r.GetPickupRequest(ctx, tx.E, params)
	if err != nil {
		return nil, err
	}

	wasteId, err := uuid.Parse(req.WasteTypeId)
	if err != nil {
		return nil, err
	}

	_pickupItem := &entity.PickupItem{
		Id:              pickupItemId,
		Detail:          req.Detail,
		Quantity:        req.Quantity,
		PhotoUrl:        req.PhotoUrl,
		WasteTypeId:     wasteId,
		PickupRequestId: _pickupRequest.ID,
	}

	if err := u.r.InsertPickupItem(ctx, tx.E, _pickupItem); err != nil {
		return nil, err
	}

	paramsItem := dto.GetPickupItemParams{
		Id: _pickupItem.Id,
	}

	_pickupItem, err = u.r.GetPickupItem(ctx, tx.E, paramsItem)
	if err != nil {
		return nil, err
	}

	return &dto.PickupItem{
		ID:       _pickupItem.Id,
		Detail:   _pickupItem.Detail,
		Quantity: _pickupItem.Quantity,
		PhotoUrl: _pickupItem.PhotoUrl,
		Type:     _pickupItem.Type,
	}, nil
}

func (u *Usecase) PutPickupItem(ctx context.Context, req dto.UpsertPickupItemRequest) error {
	tx, err := u.tx.Begin(ctx, false)
	if err != nil {
		return err
	}

	params := dto.GetPickupParams{
		BookingCode: req.BookingCode,
	}

	_pickupRequest, err := u.r.GetPickupRequest(ctx, tx.E, params)
	if err != nil {
		return err
	}

	paramsItem := dto.GetPickupItemParams{
		Id:              req.ID,
		PickupRequestId: _pickupRequest.ID,
	}

	_pickupItem, err := u.r.GetPickupItem(ctx, tx.E, paramsItem)
	if err != nil {
		return err
	}

	wasteId, err := uuid.Parse(req.WasteTypeId)
	if err != nil {
		return err
	}

	_pickupItem = &entity.PickupItem{
		Id:          _pickupItem.Id,
		Detail:      req.Detail,
		Quantity:    req.Quantity,
		PhotoUrl:    req.PhotoUrl,
		WasteTypeId: wasteId,
	}

	if err := u.r.UpdatePickupItem(ctx, tx.E, _pickupItem); err != nil {
		return err
	}

	return nil
}

func (u *Usecase) DeletePickupItem(ctx context.Context, req dto.GetPickupItemParams) error {
	tx, err := u.tx.Begin(ctx, false)
	if err != nil {
		return err
	}

	if err := u.r.DeletePickupItem(ctx, tx.E, req); err != nil {
		return err
	}

	return nil
}
