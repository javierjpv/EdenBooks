package repositories

import (
	"context"

	"github.com/javierjpv/edenBooks/internal/modules/carriers/domain/entities"
)

//go:generate mockgen -source=carrier_repository.go -destination=mocks/carrier_repository_mock.go -package=mocks

type CarrierRepository interface {
	CreateCarrier(ctx context.Context, carrier *entities.Carrier) error

	UpdateCarrier(ctx context.Context, carrier *entities.Carrier) error

	DeleteCarrier(ctx context.Context, id uint) error

	GetCarrierByID(ctx context.Context, id uint) (*entities.Carrier, error)

	GetFilteredCarrieres(ctx context.Context, filters map[string]string) ([]entities.Carrier, error)
}
