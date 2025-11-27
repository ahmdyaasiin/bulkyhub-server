package usecase

import (
	"context"
	"time"

	"github.com/ahmdyaasiin/bulkyhub-server/domain/dto"
	"github.com/ahmdyaasiin/bulkyhub-server/pkg/storage"
	"github.com/ahmdyaasiin/bulkyhub-server/pkg/token"
	"github.com/ahmdyaasiin/bulkyhub-server/pkg/transactor"
	"github.com/ahmdyaasiin/bulkyhub-server/repository"
	"github.com/google/uuid"
)

type Usecase struct {
	s3  storage.IS3
	tx  transactor.ITransactor
	jwt token.IJWT
	r   repository.IRepository
}

type IUsecase interface {
	CreateFile(ctx context.Context, req dto.CreateFileRequest) (*dto.CreateFileResponse, error)
	CreatePickupRequest(ctx context.Context, req dto.UpsertPickupRequest) (*dto.PickupRequestResponse, error)
	AddPickupItem(ctx context.Context, req dto.UpsertPickupItemRequest) (*dto.PickupItem, error)
	GetAllServiceArea(ctx context.Context, req dto.GetServiceAreaParams) ([]*dto.ServiceArea, error)
	GetAllPickupScheduleSlots(ctx context.Context, req dto.GetScheduleSlotParams) ([]*dto.PickupScheduleSlot, error)
	GetAllWasteType(ctx context.Context) ([]*dto.WasteType, error)
	GetPickupRequest(ctx context.Context, req dto.GetPickupParams) (*dto.PickupRequestResponse, error)
	PutPickupItem(ctx context.Context, req dto.UpsertPickupItemRequest) error
	DeletePickupItem(ctx context.Context, req dto.GetPickupItemParams) error
	UpdatePickupRequest(ctx context.Context, req dto.UpdatePickupRequest) error
	LoginAdmin(ctx context.Context, req dto.LoginRequest) (*dto.LoginAdminResponse, error)
	GetAllPickupRequests(ctx context.Context) ([]*dto.PickupRequestResponse, error)
	CreateTruck(ctx context.Context, req dto.CreateTruckRequest) (*dto.Truck, error)
	UpdateTruck(ctx context.Context, req dto.UpdateTruckRequest) (*dto.Truck, error)
	GetTruck(ctx context.Context, req dto.GetTruckParams) (*dto.Truck, error)
	GetAllTrucks(ctx context.Context, req dto.GetTruckParams) ([]*dto.Truck, error)
	DeleteTruck(ctx context.Context, req dto.GetTruckParams) error
	LoginTruck(ctx context.Context, req dto.LoginRequest) (*dto.LoginTruckResponse, error)
	GetOrCreatePickupSchedule(ctx context.Context, serviceAreaID uuid.UUID, startDate time.Time) ([]*dto.PickupScheduleSlot, error)
}

func New(s3 storage.IS3, tx transactor.ITransactor, jwt token.IJWT, r repository.IRepository) IUsecase {
	return &Usecase{
		s3:  s3,
		tx:  tx,
		jwt: jwt,
		r:   r,
	}
}