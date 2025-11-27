package repository

import (
	"context"

	"github.com/ahmdyaasiin/bulkyhub-server/domain/dto"
	"github.com/ahmdyaasiin/bulkyhub-server/domain/entity"
	querybuilder "github.com/ahmdyaasiin/bulkyhub-server/pkg/query_builder"
	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
)

type Repository struct {
	qb querybuilder.IQB
}

type IRepository interface {
	InsertPickupRequest(ctx context.Context, ext sqlx.ExtContext, data *entity.PickupRequest) error
	InsertPickupItem(ctx context.Context, ext sqlx.ExtContext, data *entity.PickupItem) error
	InsertPickupRequestLog(ctx context.Context, ext sqlx.ExtContext, data entity.PickupRequestLog) error
	GetPickupRequest(ctx context.Context, ext sqlx.ExtContext, conditions dto.GetPickupParams) (*entity.PickupRequest, error)
	GetServiceArea(ctx context.Context, ext sqlx.ExtContext, conditions dto.GetServiceAreaParams) (*entity.ServiceArea, error)
	GetAllServiceAreas(ctx context.Context, ext sqlx.ExtContext, conditions dto.GetServiceAreaParams) ([]*entity.ServiceArea, error)
	GetPickupScheduleSlot(ctx context.Context, ext sqlx.ExtContext, conditions dto.GetScheduleSlotParams) (*entity.PickupScheduleSlot, error)
	GetAllPickupScheduleSlots(ctx context.Context, ext sqlx.ExtContext, conditions dto.GetScheduleSlotParams) ([]*entity.PickupScheduleSlot, error)
	UpdatePickupScheduleSlot(ctx context.Context, ext sqlx.ExtContext, data *entity.PickupScheduleSlot) error
	GetPickupRequestCount(ctx context.Context, ext sqlx.ExtContext) (int64, error)
	GetAllWasteType(ctx context.Context, ext sqlx.ExtContext) ([]*entity.WasteType, error)
	UpdatePickupItem(ctx context.Context, ext sqlx.ExtContext, data *entity.PickupItem) error
	GetPickupItem(ctx context.Context, ext sqlx.ExtContext, conditions dto.GetPickupItemParams) (*entity.PickupItem, error)
	DeletePickupItem(ctx context.Context, ext sqlx.ExtContext, conditions dto.GetPickupItemParams) error
	UpdatePickupRequest(ctx context.Context, ext sqlx.ExtContext, data *entity.PickupRequest) error
	GetAdmin(ctx context.Context, ext sqlx.ExtContext, conditions dto.GetAdminParams) (*entity.Admin, error)
	GetAllPickupRequests(ctx context.Context, ext sqlx.ExtContext, conditions dto.GetPickupParams) ([]*entity.PickupRequest, error)
	InsertTruck(ctx context.Context, ext sqlx.ExtContext, data *entity.Truck) error
	UpdateTruck(ctx context.Context, ext sqlx.ExtContext, data *entity.Truck) error
	GetTruck(ctx context.Context, ext sqlx.ExtContext, conditions dto.GetTruckParams) (*entity.Truck, error)
	GetTrucks(ctx context.Context, ext sqlx.ExtContext, conditions dto.GetTruckParams) ([]*entity.Truck, error)
	DeleteTruck(ctx context.Context, ext sqlx.ExtContext, conditions dto.GetTruckParams) error
	GetPickupScheduleSlotsByServiceAreaAndDateRange(ctx context.Context, ext sqlx.ExtContext, serviceAreaID uuid.UUID, startDate string, endDate string) ([]*entity.PickupScheduleSlot, error)
	InsertManyPickupScheduleSlots(ctx context.Context, ext sqlx.ExtContext, slots []*entity.PickupScheduleSlot) error
	CountPickupRequestsByScheduleSlotIDs(ctx context.Context, ext sqlx.ExtContext, ids []uuid.UUID) (int64, error)
	DeletePickupScheduleSlotsByServiceAreaAndDateRange(ctx context.Context, ext sqlx.ExtContext, serviceAreaID uuid.UUID, startDate string, endDate string) error
	GetPickupRequestLogCount(ctx context.Context, ext sqlx.ExtContext, pickupRequestID uuid.UUID) (int64, error)
}

func New(qb querybuilder.IQB) IRepository {
	return &Repository{
		qb: qb,
	}
}
