package services

import (
	"context"

	"github.com/javierjpv/edenBooks/internal/modules/categories/domain/entities"
)

type CategoryService interface {
	CreateCategory(ctx context.Context, c *entities.Category) error

	UpdateCategory(ctx context.Context, c *entities.Category) error

	DeleteCategory(ctx context.Context, id uint) error

	GetCategoryByID(ctx context.Context, id uint) (*entities.Category, error)

	GetAllCategories(ctx context.Context) ([]entities.Category, error)
}
