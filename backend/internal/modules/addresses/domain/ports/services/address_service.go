package services

import (
	"github.com/javierjpv/edenBooks/internal/modules/addresses/domain/entities"
)

//go:generate mockgen -source=address_service.go -destination=mocks/address_service_mock.go -package=mocks

type AddressService interface {
	CreateAddress(a *entities.Address) (*entities.Address, error)

	UpdateAddress(a *entities.Address) error

	DeleteAddress(id uint) error

	GetAddressByID(id uint) (*entities.Address, error)

	CheckExistingAdress(a entities.Address) (bool, error)

	GetFilteredAddresses(filters map[string]string) ([]entities.Address, error)
}
