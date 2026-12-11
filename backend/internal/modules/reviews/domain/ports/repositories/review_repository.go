package repositories

import (
	"context"

	"github.com/javierjpv/edenBooks/internal/modules/reviews/domain/entities"
)

type ReviewRepository interface{
	CreateReview(ctx context.Context, review *entities.Review)error

	UpdateReview(ctx context.Context, review *entities.Review)error

	DeleteReview(ctx context.Context, id uint)error

	GetReviewByID(ctx context.Context, id uint)(*entities.Review,error)
	
	GetFilteredReviews(ctx context.Context, filters map[string]string) ([]entities.Review, error)
}