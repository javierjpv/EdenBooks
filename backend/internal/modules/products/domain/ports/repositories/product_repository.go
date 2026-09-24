package repositories

import (
	"github.com/javierjpv/edenBooks/internal/modules/products/domain/entities"
)

//go:generate mockgen -source=product_repository.go -destination=mocks/product_repository_mock.go -package=mocks

type ProductRepository interface {
	CreateProduct(product *entities.Product) error
	UpdateProduct(product *entities.Product) error
	DeleteProduct(id uint) error
	GetProductByID(id uint) (*entities.Product, error)
	GetProductByIDWithFavorite(id uint, userID uint) (*entities.Product, bool, error)
	AddToFavorites(userID uint, productID uint) error
	RemoveFromFavorites(userID uint, productID uint) error
	GetFavorites(userID uint) ([]entities.Product, error)
	GetFilteredProducts(filters map[string]string) ([]entities.Product, error)
	GetProductsWithFavorites(userID uint, filters map[string]string) ([]entities.Product, []bool, error)
}
