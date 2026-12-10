package services

import (
	"context"

	"github.com/javierjpv/edenBooks/internal/modules/categories/domain/entities"
	"github.com/javierjpv/edenBooks/internal/modules/categories/domain/ports/repositories"
)

type CategoryService struct {
	repo repositories.CategoryRepository
}

func NewCategoryService(repo repositories.CategoryRepository) *CategoryService {
	return &CategoryService{repo: repo}
}
func (s *CategoryService) CreateCategory(ctx context.Context, c *entities.Category) error {
	return s.repo.CreateCategory(ctx,c)
}

func (s *CategoryService) UpdateCategory(ctx context.Context, c *entities.Category) error {
	return s.repo.UpdateCategory(ctx,c)
}

func (s *CategoryService) DeleteCategory(ctx context.Context, id uint) error {
	return s.repo.DeleteCategory(ctx,id)
}

func (s *CategoryService) GetCategoryByID(ctx context.Context, id uint) (*entities.Category, error) {
	return s.repo.GetCategoryByID(ctx,id)
}

func (s *CategoryService) GetAllCategories(ctx context.Context, ) ([]entities.Category, error) {
	return s.repo.GetAllCategories(ctx)
}
