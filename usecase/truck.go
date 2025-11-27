package usecase

import (
	"context"

	"github.com/ahmdyaasiin/bulkyhub-server/domain/dto"
	"github.com/ahmdyaasiin/bulkyhub-server/domain/entity"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

func (u *Usecase) LoginTruck(ctx context.Context, req dto.LoginRequest) (*dto.LoginTruckResponse, error) {
	tx, err := u.tx.Begin(ctx, false)
	if err != nil {
		return nil, err
	}

	params := dto.GetTruckParams{
		Email: req.Email,
	}

	_truck, err := u.r.GetTruck(ctx, tx.E, params)
	if err != nil {
		return nil, err
	}

	if err := bcrypt.CompareHashAndPassword([]byte(_truck.Password), []byte(req.Password)); err != nil {
		return nil, err
	}

	accessToken, err := u.jwt.Encode(_truck.Id, _truck.Email, "employee")
	if err != nil {
		return nil, err
	}

	return &dto.LoginTruckResponse{
		Token: accessToken,
		Truck: dto.Truck{
			ID:          _truck.Id,
			Name:        _truck.Name,
			Email:       _truck.Email,
			PlateNumber: _truck.PlateNumber,
			DriverName:  _truck.DriverName,
			Status:      _truck.Status,
		},
	}, nil
}

func (u *Usecase) CreateTruck(ctx context.Context, req dto.CreateTruckRequest) (*dto.Truck, error) {
	tx, err := u.tx.Begin(ctx, false)
	if err != nil {
		return nil, err
	}

	uuidTruck, err := uuid.NewV7()
	if err != nil {
		return nil, err
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), 10)
	if err != nil {
		return nil, err
	}

	_truck := &entity.Truck{
		Id:          uuidTruck,
		Name:        req.Name,
		Email:       req.Email,
		Password:    string(hashedPassword),
		PlateNumber: req.PlateNumber,
		DriverName:  req.DriverName,
		Status:      "active",
	}

	if err := u.r.InsertTruck(ctx, tx.E, _truck); err != nil {
		return nil, err
	}

	return &dto.Truck{
		ID:          _truck.Id,
		Name:        _truck.Name,
		Email:       _truck.Email,
		PlateNumber: _truck.PlateNumber,
		DriverName:  _truck.DriverName,
		Status:      _truck.Status,
	}, nil
}

func (u *Usecase) UpdateTruck(ctx context.Context, req dto.UpdateTruckRequest) (*dto.Truck, error) {
	tx, err := u.tx.Begin(ctx, false)
	if err != nil {
		return nil, err
	}

	_truck, err := u.r.GetTruck(ctx, tx.E, dto.GetTruckParams{
		ID: req.ID,
	})
	if err != nil {
		return nil, err
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), 10)
	if err != nil {
		return nil, err
	}

	_truck = &entity.Truck{
		Id:          _truck.Id,
		Name:        req.Name,
		Email:       req.Email,
		Password:    string(hashedPassword),
		PlateNumber: req.PlateNumber,
		DriverName:  req.DriverName,
		Status:      req.Status,
	}

	if err := u.r.UpdateTruck(ctx, tx.E, _truck); err != nil {
		return nil, err
	}

	return &dto.Truck{
		ID:          _truck.Id,
		Name:        _truck.Name,
		Email:       _truck.Email,
		PlateNumber: _truck.PlateNumber,
		DriverName:  _truck.DriverName,
		Status:      _truck.Status,
	}, nil
}

func (u *Usecase) GetTruck(ctx context.Context, req dto.GetTruckParams) (*dto.Truck, error) {
	tx, err := u.tx.Begin(ctx, false)
	if err != nil {
		return nil, err
	}

	_truck, err := u.r.GetTruck(ctx, tx.E, req)
	if err != nil {
		return nil, err
	}

	return &dto.Truck{
		ID:          _truck.Id,
		Name:        _truck.Name,
		Email:       _truck.Email,
		PlateNumber: _truck.PlateNumber,
		DriverName:  _truck.DriverName,
		Status:      _truck.Status,
	}, nil
}

func (u *Usecase) GetAllTrucks(ctx context.Context, req dto.GetTruckParams) ([]*dto.Truck, error) {
	tx, err := u.tx.Begin(ctx, false)
	if err != nil {
		return nil, err
	}

	p, err := u.r.GetTrucks(ctx, tx.E, req)
	if err != nil {
		return nil, err
	}

	trucks := make([]*dto.Truck, len(p))
	for i, _truck := range p {
		trucks[i] = &dto.Truck{
			ID:          _truck.Id,
			Name:        _truck.Name,
			Email:       _truck.Email,
			PlateNumber: _truck.PlateNumber,
			DriverName:  _truck.DriverName,
			Status:      _truck.Status,
		}
	}

	return trucks, nil
}

func (u *Usecase) DeleteTruck(ctx context.Context, req dto.GetTruckParams) error {
	tx, err := u.tx.Begin(ctx, false)
	if err != nil {
		return err
	}

	if err := u.r.DeleteTruck(ctx, tx.E, req); err != nil {
		return err
	}

	return nil
}
