package usecase

import (
	"context"
	"fmt"

	"github.com/ahmdyaasiin/bulkyhub-server/domain/dto"
	"github.com/ahmdyaasiin/bulkyhub-server/domain/entity"
	"github.com/google/uuid"
)

func (u *Usecase) CreatePickupRequest(ctx context.Context, req dto.UpsertPickupRequest) (*dto.PickupRequestResponse, error) {
	tx, err := u.tx.Begin(ctx, true)
	if err != nil {

		return nil, err
	}

	pickupId, err := uuid.NewV7()
	if err != nil {
		return nil, err
	}

	slotId, err := uuid.Parse(req.ScheduleSlotId)
	if err != nil {
		return nil, err
	}

	params := dto.GetScheduleSlotParams{
		Id: slotId,
	}

	slot, err := u.r.GetPickupScheduleSlot(ctx, tx.E, params)
	if err != nil {
		return nil, err
	}

	if slot.Capacity <= 0 {
		return nil, fmt.Errorf("limit exceed")
	}

	slot.Capacity -= 1
	// update capacity
	if err := u.r.UpdatePickupScheduleSlot(ctx, tx.E, slot); err != nil {
		return nil, err
	}

	count, err := u.r.GetPickupRequestCount(ctx, tx.E)
	if err != nil {
		return nil, err
	}

	next := count + 1
	bookingCode := fmt.Sprintf("BK-%03d", next)

	_pickupRequest := &entity.PickupRequest{
		ID:             pickupId,
		BookingCode:    bookingCode,
		Name:           req.Name,
		Email:          req.Email,
		WhatsappNumber: req.WhatsappNumber,
		FullAddress:    req.FullAddress,
		PhotoURL:       req.PhotoUrl,
		Status:         "waiting",
		PickupSlotID:   slotId,
	}

	if err := u.r.InsertPickupRequest(ctx, tx.E, _pickupRequest); err != nil {
		return nil, err
	}

	// add pickup logs
	pickupLogId, err := uuid.NewV7()
	if err != nil {
		return nil, err
	}

	_pickupRequestLog := entity.PickupRequestLog{
		Id:              pickupLogId,
		Detail:          "Pengajuan Berhasil Dibuat",
		PickupRequestId: pickupId,
	}

	if err := u.r.InsertPickupRequestLog(ctx, tx.E, _pickupRequestLog); err != nil {
		return nil, err
	}

	paramsPickup := dto.GetPickupParams{
		Id: _pickupRequest.ID,
	}

	_pickupRequest, err = u.r.GetPickupRequest(ctx, tx.E, paramsPickup)
	if err != nil {
		return nil, err
	}

	if err := tx.Commit(); err != nil {
		return nil, err
	}

	res := &dto.PickupRequestResponse{
		BookingCode:     _pickupRequest.BookingCode,
		Name:            _pickupRequest.Name,
		Email:           _pickupRequest.Email,
		WhatsappNumber:  _pickupRequest.WhatsappNumber,
		FullAddress:     _pickupRequest.FullAddress,
		District:        _pickupRequest.District,
		SubDistrict:     _pickupRequest.SubDistrict,
		CommunityNumber: _pickupRequest.CommunityNumber,
		PhotoUrl:        u.s3.GetPublicURL(_pickupRequest.PhotoURL),
		Status:          _pickupRequest.Status,
		Truck: dto.TruckSimple{
			Name:        _pickupRequest.TruckName,
			PlateNumber: _pickupRequest.TruckPlateNumber,
			DriverName:  _pickupRequest.TruckDriverName,
		},
		ScheduleSlot: dto.PickupScheduleSlotSimple{
			ScheduleDate: _pickupRequest.ScheduleDate.String(),
			StartTime:    _pickupRequest.ScheduleStartTime.String(),
		},
		Logs:  make([]dto.PickupRequestLogSimple, len(_pickupRequest.Logs)),
		Items: make([]dto.PickupItem, 0),
	}

	for i, l := range _pickupRequest.Logs {
		res.Logs[i] = dto.PickupRequestLogSimple{
			Detail:    l.Detail,
			CreatedAt: l.CreatedAt.String(),
		}
	}

	return res, nil
}

func (u *Usecase) GetPickupRequest(ctx context.Context, req dto.GetPickupParams) (*dto.PickupRequestResponse, error) {
	tx, err := u.tx.Begin(ctx, false)
	if err != nil {
		return nil, err
	}

	paramsPickup := dto.GetPickupParams{
		BookingCode: req.BookingCode,
	}

	_pickupRequest, err := u.r.GetPickupRequest(ctx, tx.E, paramsPickup)
	if err != nil {
		return nil, err
	}

	res := &dto.PickupRequestResponse{
		BookingCode:     _pickupRequest.BookingCode,
		Name:            _pickupRequest.Name,
		Email:           _pickupRequest.Email,
		WhatsappNumber:  _pickupRequest.WhatsappNumber,
		FullAddress:     _pickupRequest.FullAddress,
		District:        _pickupRequest.District,
		SubDistrict:     _pickupRequest.SubDistrict,
		CommunityNumber: _pickupRequest.CommunityNumber,
		PhotoUrl:        u.s3.GetPublicURL(_pickupRequest.PhotoURL),
		Status:          _pickupRequest.Status,
		Truck: dto.TruckSimple{
			Name:        _pickupRequest.TruckName,
			PlateNumber: _pickupRequest.TruckPlateNumber,
			DriverName:  _pickupRequest.TruckDriverName,
		},
		ScheduleSlot: dto.PickupScheduleSlotSimple{
			ScheduleDate: _pickupRequest.ScheduleDate.String(),
			StartTime:    _pickupRequest.ScheduleStartTime.String(),
		},
		Logs:  make([]dto.PickupRequestLogSimple, len(_pickupRequest.Logs)),
		Items: make([]dto.PickupItem, len(_pickupRequest.Items)),
	}

	for i, l := range _pickupRequest.Logs {
		res.Logs[i] = dto.PickupRequestLogSimple{
			Detail:    l.Detail,
			CreatedAt: l.CreatedAt.String(),
		}
	}

	for i, l := range _pickupRequest.Items {
		res.Items[i] = dto.PickupItem{
			ID:       l.Id,
			Detail:   l.Detail,
			Quantity: l.Quantity,
			PhotoUrl: u.s3.GetPublicURL(l.PhotoUrl),
			Type:     l.Type,
		}
	}

	return res, nil
}

func (u *Usecase) GetAllPickupRequests(ctx context.Context) ([]*dto.PickupRequestResponse, error) {
	tx, err := u.tx.Begin(ctx, false)
	if err != nil {
		return nil, err
	}

	p, err := u.r.GetAllPickupRequests(ctx, tx.E, dto.GetPickupParams{})
	if err != nil {
		return nil, err
	}

	pickups := make([]*dto.PickupRequestResponse, len(p))
	for i, _pickupRequest := range p {
		res := &dto.PickupRequestResponse{
			BookingCode:     _pickupRequest.BookingCode,
			Name:            _pickupRequest.Name,
			Email:           _pickupRequest.Email,
			WhatsappNumber:  _pickupRequest.WhatsappNumber,
			FullAddress:     _pickupRequest.FullAddress,
			District:        _pickupRequest.District,
			SubDistrict:     _pickupRequest.SubDistrict,
			CommunityNumber: _pickupRequest.CommunityNumber,
			PhotoUrl:        u.s3.GetPublicURL(_pickupRequest.PhotoURL),
			Status:          _pickupRequest.Status,
			Truck: dto.TruckSimple{
				Name:        _pickupRequest.TruckName,
				PlateNumber: _pickupRequest.TruckPlateNumber,
				DriverName:  _pickupRequest.TruckDriverName,
			},
			ScheduleSlot: dto.PickupScheduleSlotSimple{
				ScheduleDate: _pickupRequest.ScheduleDate.String(),
				StartTime:    _pickupRequest.ScheduleStartTime.String(),
			},
			Logs:  make([]dto.PickupRequestLogSimple, len(_pickupRequest.Logs)),
			Items: make([]dto.PickupItem, len(_pickupRequest.Items)),
		}

		for i, l := range _pickupRequest.Logs {
			res.Logs[i] = dto.PickupRequestLogSimple{
				Detail:    l.Detail,
				CreatedAt: l.CreatedAt.String(),
			}
		}

		for i, l := range _pickupRequest.Items {
			res.Items[i] = dto.PickupItem{
				ID:       l.Id,
				Detail:   l.Detail,
				Quantity: l.Quantity,
				PhotoUrl: u.s3.GetPublicURL(l.PhotoUrl),
				Type:     l.Type,
			}
		}

		pickups[i] = res
	}

	return pickups, nil
}

func (u *Usecase) UpdatePickupRequest(ctx context.Context, req dto.UpdatePickupRequest) error {
	tx, err := u.tx.Begin(ctx, true)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	var truckId *uuid.UUID
	if req.TruckID != "" {
		tid, err := uuid.Parse(req.TruckID)
		if err != nil {
			return err
		}

		truckId = &tid
	}

	params := dto.GetPickupParams{
		BookingCode: req.BookingCode,
	}

	_pickupRequest, err := u.r.GetPickupRequest(ctx, tx.E, params)
	if err != nil {
		return err
	}

	if _pickupRequest.Status != req.Status && req.Status != "" {
		pickupLogId, err := uuid.NewV7()
		if err != nil {
			return err
		}
		_pickupRequestLog := entity.PickupRequestLog{
			Id:              pickupLogId,
			PickupRequestId: _pickupRequest.ID,
		}

		insert := false

		if _pickupRequest.Status == "pending" && req.Status == "scheduled" {
			_pickupRequestLog.Detail = "Pengajuan Diverifikasi oleh Dinas"
			if err := u.r.InsertPickupRequestLog(ctx, tx.E, _pickupRequestLog); err != nil {
				return err
			}

			pickupLogId, err := uuid.NewV7()
			if err != nil {
				return err
			}
			_pickupRequestLog = entity.PickupRequestLog{
				Id:              pickupLogId,
				Detail:          "Proses Penjadwalan Pengajuan",
				PickupRequestId: _pickupRequest.ID,
			}
			insert = true
		} else if _pickupRequest.Status == "scheduled" && req.Status == "completed" {
			_pickupRequestLog.Detail = "Selesai"
			insert = true
		} else if _pickupRequest.Status == "pending" && req.Status == "cancelled" {
			_pickupRequestLog.Detail = "Pengajuan Ditolak oleh Dinas"
			insert = true
		}

		if insert {
			if err := u.r.InsertPickupRequestLog(ctx, tx.E, _pickupRequestLog); err != nil {
				return err
			}
		}

		_pickupRequest.Status = req.Status
	}

	if _pickupRequest.TruckID != truckId && truckId != nil {
		_pickupRequest.TruckID = truckId
	}

	if err := u.r.UpdatePickupRequest(ctx, tx.E, _pickupRequest); err != nil {
		return err
	}

	if err := tx.Commit(); err != nil {
		return err
	}

	return nil
}
