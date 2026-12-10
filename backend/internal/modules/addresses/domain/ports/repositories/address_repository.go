package repositories

import (
	"context"

	"github.com/javierjpv/edenBooks/internal/modules/addresses/domain/entities"
)

//go:generate mockgen -source=address_repository.go -destination=mocks/address_repository_mock.go -package=mocks

type AddressRepository interface {
	CreateAddress(ctx context.Context, address *entities.Address) (*entities.Address, error)

	UpdateAddress(ctx context.Context, address *entities.Address) error

	DeleteAddress(ctx context.Context, id uint) error

	GetAddressByID(ctx context.Context, id uint) (*entities.Address, error)

	CheckExistingAddress(ctx context.Context, address *entities.Address) (*entities.Address, bool, error)

	GetFilteredAddresses(ctx context.Context, filters map[string]string) ([]entities.Address, error)
}
