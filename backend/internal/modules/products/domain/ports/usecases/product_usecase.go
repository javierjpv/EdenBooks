package usecases

import (
	"context"

	"github.com/javierjpv/edenBooks/internal/modules/products/application/dto"
	"github.com/javierjpv/edenBooks/internal/modules/products/domain/entities"
)

//go:generate mockgen -source=product_usecase.go -destination=mocks/product_usecase_mock.go -package=mocks

type ProductUseCase interface {
	CreateProduct(ctx context.Context, p dto.ProductRequest) error
	UpdateProduct(ctx context.Context, id uint, p dto.ProductRequest) error
	DeleteProduct(ctx context.Context, id uint) error
	GetProductByID(ctx context.Context, id uint, userID uint) (*dto.ProductResponse, error)
	AddToFavorites(ctx context.Context, userID uint, productID uint) error
	RemoveFromFavorites(ctx context.Context, userID uint, productID uint) error
	GetFavorites(ctx context.Context, userID uint) ([]entities.Product, error)
	GetFilteredProducts(ctx context.Context, filters map[string]string) ([]entities.Product, error)
	GetProductsWithFavorites(ctx context.Context, userID uint, filters map[string]string) ([]dto.ProductResponse, error)
}
