package usecases

import (
	"context"
	"fmt"

	"github.com/javierjpv/edenBooks/internal/modules/carriers/application/dto"
	"github.com/javierjpv/edenBooks/internal/modules/carriers/domain/entities"
	"github.com/javierjpv/edenBooks/internal/modules/carriers/domain/ports/services"
)

var (
	ErrMissingFields = fmt.Errorf("all fields are required")
	ErrInvalidID     = fmt.Errorf("invalid Carrier ID")
)

type CarrierUseCase struct {
	service services.CarrierService
}

func NewCarrierUseCase(service services.CarrierService) *CarrierUseCase {
	return &CarrierUseCase{service: service}
}

func (u *CarrierUseCase) CreateCarrier(ctx context.Context,c dto.CarrierRequest) error {
	if c.Contact == "" || c.Name == "" {
		return ErrMissingFields
	}
	carrierEntity:=entities.NewCarrier(c.Name,c.Contact)
	return u.service.CreateCarrier(ctx,carrierEntity)
}

func (u *CarrierUseCase) UpdateCarrier(ctx context.Context,id uint, c dto.CarrierRequest) error {
	if id == 0 {
		return ErrInvalidID
	}
	if c.Contact == "" || c.Name == "" {
		return ErrMissingFields
	}
	carrierEntity:=entities.NewCarrier(c.Name,c.Contact)
	carrierEntity.ID=id
	return u.service.UpdateCarrier(ctx,carrierEntity)
}

func (u *CarrierUseCase) DeleteCarrier(ctx context.Context,id uint) error {
	if id == 0 {
		return ErrInvalidID
	}
	return u.service.DeleteCarrier(ctx,id)
}

func (u *CarrierUseCase) GetCarrierByID(ctx context.Context,id uint) (*dto.CarrierResponse, error) {
	if id == 0 {
		return nil, ErrInvalidID
	}
	carrier, err := u.service.GetCarrierByID(ctx,id)
	if err != nil {
		return nil, err
	}
	carrierResponse := dto.NewCarrierResponse(carrier.ID, carrier.Name, carrier.Contact)
	return carrierResponse, nil
}
func (u *CarrierUseCase) GetFilteredCarrieres(ctx context.Context,filters map[string]string) ([]dto.CarrierResponse, error) {
	// Validar el orden si está presente
	if order, exists := filters["order"]; exists {
		if order != "asc" && order != "desc" {
			filters["order"] = "asc" // Valor por defecto
		}
	}

	// Validar columna de orden si está presente
	if sortBy, exists := filters["sort_by"]; exists {
		validSortColumns := map[string]bool{"created_at": true, "updated_at": true, "name": true, "contact": true}
		if !validSortColumns[sortBy] {
			delete(filters, "sort_by") // Eliminar si no es válido
		}
	}

	// return u.service.GetFilteredCarrieres(filters)
	carrieres, err := u.service.GetFilteredCarrieres(ctx,filters)
	if err != nil {
		return nil, err
	}

	// Convertir cada Carrier a CarrierResponse
	var carrierResponses []dto.CarrierResponse
	for _, carrier := range carrieres {
		carrierResponses = append(carrierResponses, *dto.NewCarrierResponse(
			carrier.ID,carrier.Name,carrier.Contact))
	}

	return carrierResponses, nil
}
