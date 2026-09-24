package usecases

import (
	"github.com/javierjpv/edenBooks/internal/modules/products/application/dto"
	"github.com/javierjpv/edenBooks/internal/modules/products/domain/entities"
)
//go:generate mockgen -source=product_usecase.go -destination=mocks/product_usecase_mock.go -package=mocks

type ProductUseCase interface {
	CreateProduct(p dto.ProductRequest) error
	UpdateProduct(id uint, p dto.ProductRequest) error
	DeleteProduct(id uint) error
	GetProductByID(id uint, userID uint) (*dto.ProductResponse, error)
	AddToFavorites(userID uint, productID uint) error
	RemoveFromFavorites(userID uint, productID uint) error
	GetFavorites(userID uint) ([]entities.Product, error)
	GetFilteredProducts(filters map[string]string) ([]entities.Product, error)
	GetProductsWithFavorites(userID uint, filters map[string]string) ([]dto.ProductResponse, error)
}