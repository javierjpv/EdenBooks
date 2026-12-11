package usecases

import (
	"context"
	"fmt"

	"github.com/javierjpv/edenBooks/internal/modules/products/application/dto"
	"github.com/javierjpv/edenBooks/internal/modules/products/domain/entities"
	"github.com/javierjpv/edenBooks/internal/modules/products/domain/ports/services"
)

var (
	ErrMissingFields = fmt.Errorf("all fields are required")
	ErrInvalid       = fmt.Errorf("invalid ID")
)

type ProductUseCase struct {
	service services.ProductService
}

func NewProductUseCase(service services.ProductService) *ProductUseCase {
	return &ProductUseCase{service: service}
}

func (u *ProductUseCase) CreateProduct(ctx context.Context, p dto.ProductRequest) error {
	if p.Name == "" || p.Description == "" || p.ImageURL == "" {
		return ErrMissingFields
	}
	if p.Price <= 0 {
		return fmt.Errorf("price can not be <= 0")
	}
	if p.CategoryID == 0 || p.UserID == 0 {
		return ErrInvalid
	}
	productEntity := entities.NewProduct(p.Name, p.Description, p.Price, p.CategoryID, p.UserID, p.ImageURL)
	return u.service.CreateProduct(ctx, productEntity)
}

func (u *ProductUseCase) UpdateProduct(ctx context.Context, id uint, p dto.ProductRequest) error {
	if p.Name == "" || p.Description == "" || p.ImageURL == "" {
		return ErrMissingFields
	}
	if p.Price <= 0 {
		return fmt.Errorf("price can not be <= 0")
	}
	if p.CategoryID == 0 || p.UserID == 0 {
		return ErrInvalid
	}

	productEntity := entities.NewProduct(p.Name, p.Description, p.Price, p.CategoryID, p.UserID, p.ImageURL)

	productEntity.ID = id

	return u.service.UpdateProduct(ctx, productEntity)
}

func (u *ProductUseCase) DeleteProduct(ctx context.Context, id uint) error {
	if id == 0 {
		return ErrInvalid
	}
	return u.service.DeleteProduct(ctx, id)
}

// func (u *ProductUseCase)GetProductByID(id uint)(*entities.Product,error){
// 	if  id==0  {
// 		return nil,ErrInvalid
// 	}
// 	return u.service.GetProductByID(id)
// }

func (u *ProductUseCase) GetProductByID(ctx context.Context, id uint, userID uint) (*dto.ProductResponse, error) {
	if id == 0 {
		return nil, ErrInvalid
	}

	product, isFavorite, err := u.service.GetProductByIDWithFavorite(ctx, id, userID)
	if err != nil {
		return nil, err
	}

	return dto.NewProductResponse(product, isFavorite), nil
}
func (u *ProductUseCase) AddToFavorites(ctx context.Context, userID uint, productID uint) error {
	if userID == 0 || productID == 0 {
		return ErrInvalid
	}
	return u.service.AddToFavorites(ctx, userID, productID)
}

func (u *ProductUseCase) RemoveFromFavorites(ctx context.Context, userID uint, productID uint) error {
	if userID == 0 || productID == 0 {
		return ErrInvalid
	}
	return u.service.RemoveFromFavorites(ctx, userID, productID)
}
func (u *ProductUseCase) GetFavorites(ctx context.Context, userID uint) ([]entities.Product, error) {
	if userID == 0 {
		return nil, ErrInvalid
	}
	return u.service.GetFavorites(ctx, userID)
}
func (u *ProductUseCase) GetFilteredProducts(ctx context.Context, filters map[string]string) ([]entities.Product, error) {
	// Validar el orden si está presente
	if order, exists := filters["order"]; exists {
		if order != "asc" && order != "desc" {
			filters["order"] = "asc" // Valor por defecto
		}
	}

	// Validar columna de orden si está presente
	if sortBy, exists := filters["sort_by"]; exists {
		validSortColumns := map[string]bool{"price": true, "name": true}
		if !validSortColumns[sortBy] {
			delete(filters, "sort_by") // Eliminar si no es válido
		}
	}

	return u.service.GetFilteredProducts(ctx, filters)
}
func (u *ProductUseCase) GetProductsWithFavorites(ctx context.Context, userID uint, filters map[string]string) ([]dto.ProductResponse, error) {
	if order, exists := filters["order"]; exists {
		if order != "asc" && order != "desc" {
			filters["order"] = "asc"
		}
	}

	if sortBy, exists := filters["sort_by"]; exists {
		validSortColumns := map[string]bool{"price": true, "name": true}
		if !validSortColumns[sortBy] {
			delete(filters, "sort_by")
		}
	}

	products, favFlags, err := u.service.GetProductsWithFavorites(ctx, userID, filters)
	if err != nil {
		return nil, err
	}

	responses := make([]dto.ProductResponse, len(products))
	for i := range products {
		responses[i] = *dto.NewProductResponse(&products[i], favFlags[i])
	}

	return responses, nil
}
