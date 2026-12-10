package usecases

import (
	"context"
	"fmt"

	"github.com/javierjpv/edenBooks/internal/modules/categories/application/dto"
	"github.com/javierjpv/edenBooks/internal/modules/categories/domain/entities"
	"github.com/javierjpv/edenBooks/internal/modules/categories/domain/ports/services"
)

var (
	ErrMissingFields = fmt.Errorf("all fields are required")
	ErrInvalid       = fmt.Errorf("invalid ID")
)

type CategoryUseCase struct {
	service services.CategoryService
}

func NewCategoryUseCase(service services.CategoryService) *CategoryUseCase {
	return &CategoryUseCase{service: service}
}

func (u *CategoryUseCase) CreateCategory(ctx context.Context, c dto.CategoryRequest) error {
	if c.Name == "" || c.Description == "" {
		return ErrMissingFields
	}
	categoryEntity:=entities.NewCategory(c.Name,c.Description)
	return u.service.CreateCategory(ctx,categoryEntity)
}

func (u *CategoryUseCase) UpdateCategory(ctx context.Context, id uint, c dto.CategoryRequest) error {
	if id == 0 {
		return ErrInvalid
	}
	if c.Name == "" || c.Description == "" {
		return ErrMissingFields
	}
	categoryEntity := entities.NewCategory(c.Name, c.Description)
    categoryEntity.ID = id
	
	return u.service.UpdateCategory(ctx,categoryEntity)
}

func (u *CategoryUseCase) DeleteCategory(ctx context.Context, id uint) error {
	if id == 0 {
		return ErrInvalid
	}
	return u.service.DeleteCategory(ctx,id)
}

func (u *CategoryUseCase) GetCategoryByID(ctx context.Context, id uint) (*dto.CategoryResponse, error) {
	if id == 0 {
		return nil, ErrInvalid
	}
	category, err := u.service.GetCategoryByID(ctx,id)
	if err != nil {
		return nil, err
	}
	categoryResponse := dto.NewCategoryResponse(category.ID, category.Name,category.Description)
	return categoryResponse, nil
}
func (u *CategoryUseCase) GetAllCategories(ctx context.Context, ) ([]dto.CategoryResponse, error) {

	categories, err := u.service.GetAllCategories(ctx)
	if err != nil {
		return nil, err
	}

	// Convertir cada Category a CategoryResponse
	var categoryResponses []dto.CategoryResponse
	for _, category := range categories {
		categoryResponses = append(categoryResponses, *dto.NewCategoryResponse(
			category.ID,category.Name,category.Description))
	}

	return categoryResponses, nil
}
