package services

import (
	"context"

	"github.com/javierjpv/edenBooks/internal/modules/products/domain/entities"
	"github.com/javierjpv/edenBooks/internal/modules/products/domain/ports/repositories"
	eventBusService "github.com/javierjpv/edenBooks/internal/shared/domain/services"
)

type ProductService struct {
	repo            repositories.ProductRepository
	eventBusService eventBusService.EventBus
}

func NewProductService(repo repositories.ProductRepository, eventBusService eventBusService.EventBus) *ProductService {
	return &ProductService{repo: repo, eventBusService: eventBusService}
}

func (s *ProductService) CreateProduct(ctx context.Context, p *entities.Product) error {
	return s.repo.CreateProduct(ctx, p)
}

func (s *ProductService) UpdateProduct(ctx context.Context, p *entities.Product) error {
	return s.repo.UpdateProduct(ctx, p)
}

func (s *ProductService) DeleteProduct(ctx context.Context, id uint) error {
	return s.repo.DeleteProduct(ctx, id)
}
func (s *ProductService) GetProductByID(ctx context.Context, id uint) (*entities.Product, error) {
	return s.repo.GetProductByID(ctx, id)
}
func (s *ProductService) GetProductByIDWithFavorite(ctx context.Context, id uint, userID uint) (*entities.Product, bool, error) {
	return s.repo.GetProductByIDWithFavorite(ctx, id, userID)
}
func (s *ProductService) AddToFavorites(ctx context.Context, userID uint, productID uint) error {
	if _, err := s.repo.GetProductByID(ctx, productID); err != nil {
		return err
	}
	return s.repo.AddToFavorites(ctx, userID, productID)
}
func (s *ProductService) RemoveFromFavorites(ctx context.Context, userID uint, productID uint) error {
	if _, err := s.repo.GetProductByID(ctx, productID); err != nil {
		return err
	}
	return s.repo.RemoveFromFavorites(ctx, userID, productID)
}

func (s *ProductService) GetFavorites(ctx context.Context, userID uint) ([]entities.Product, error) {
	return s.repo.GetFavorites(ctx, userID)
}

func (s *ProductService) GetFilteredProducts(ctx context.Context, filters map[string]string) ([]entities.Product, error) {
	return s.repo.GetFilteredProducts(ctx, filters)
}
func (s *ProductService) GetProductsWithFavorites(ctx context.Context, userID uint, filters map[string]string) ([]entities.Product, []bool, error) {
	return s.repo.GetProductsWithFavorites(ctx, userID, filters)
}
