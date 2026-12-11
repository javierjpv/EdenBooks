package services

import (
	"context"

	"github.com/javierjpv/edenBooks/internal/modules/products/domain/entities"
)

//go:generate mockgen -source=product_service.go -destination=mocks/product_service_mock.go -package=mocks

type ProductService interface {
	CreateProduct(ctx context.Context, p *entities.Product) error
	UpdateProduct(ctx context.Context, p *entities.Product) error
	DeleteProduct(ctx context.Context, id uint) error
	GetProductByID(ctx context.Context, id uint) (*entities.Product, error)
	GetProductByIDWithFavorite(ctx context.Context, id uint, userID uint) (*entities.Product, bool, error)
	AddToFavorites(ctx context.Context, userID uint, productID uint) error
	RemoveFromFavorites(ctx context.Context, userID uint, productID uint) error
	GetFavorites(ctx context.Context, userID uint) ([]entities.Product, error)
	GetFilteredProducts(ctx context.Context, filters map[string]string) ([]entities.Product, error)
	GetProductsWithFavorites(ctx context.Context, userID uint, filters map[string]string) ([]entities.Product, []bool, error)
}
