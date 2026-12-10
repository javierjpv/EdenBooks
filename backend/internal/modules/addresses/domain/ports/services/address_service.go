package services

import (
	"context"
	"github.com/javierjpv/edenBooks/internal/modules/addresses/domain/entities"
)

//go:generate mockgen -source=address_service.go -destination=mocks/address_service_mock.go -package=mocks

type AddressService interface {
	CreateAddress(ctx context.Context, a *entities.Address) (*entities.Address, error)

	UpdateAddress(ctx context.Context, a *entities.Address) error

	DeleteAddress(ctx context.Context, id uint) error

	GetAddressByID(ctx context.Context, id uint) (*entities.Address, error)

	CheckExistingAdress(ctx context.Context, a *entities.Address) (*entities.Address,bool, error)

	GetFilteredAddresses(ctx context.Context, filters map[string]string) ([]entities.Address, error)
}
