package repositories

import "github.com/javierjpv/edenBooks/internal/modules/carriers/domain/entities"

//go:generate mockgen -source=carrier_repository.go -destination=mocks/carrier_repository_mock.go -package=mocks

type CarrierRepository interface{
	
	CreateCarrier(carrier *entities.Carrier) error

	UpdateCarrier(carrier *entities.Carrier) error

	DeleteCarrier(id uint) error

	GetCarrierByID(id uint) (*entities.Carrier,error)

    GetFilteredCarrieres(filters map[string]string) ([]entities.Carrier,error)

}


