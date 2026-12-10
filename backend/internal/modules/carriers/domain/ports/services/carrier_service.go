package services

import (
	"context"

	"github.com/javierjpv/edenBooks/internal/modules/carriers/domain/entities"
)

//go:generate mockgen -source=carrier_service.go -destination=mocks/carrier_service_mock.go -package=mocks

type CarrierService interface {
	CreateCarrier(ctx context.Context, c *entities.Carrier) error

	UpdateCarrier(ctx context.Context, c *entities.Carrier) error

	DeleteCarrier(ctx context.Context, id uint) error

	GetCarrierByID(ctx context.Context, id uint) (*entities.Carrier, error)

	GetFilteredCarrieres(ctx context.Context, filters map[string]string) ([]entities.Carrier, error)
}
