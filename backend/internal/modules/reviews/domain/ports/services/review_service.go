package services

import (
	"context"

	"github.com/javierjpv/edenBooks/internal/modules/reviews/domain/entities"
)

type ReviewService interface {
	CreateReview(ctx context.Context, review *entities.Review) error

	UpdateReview(ctx context.Context, r *entities.Review) error

	DeleteReview(ctx context.Context, id uint) error

	GetReviewByID(ctx context.Context, id uint) (*entities.Review, error)

	GetFilteredReviews(ctx context.Context, filters map[string]string) ([]entities.Review, error)
}
