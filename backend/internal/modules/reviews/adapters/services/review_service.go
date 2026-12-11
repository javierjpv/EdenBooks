package services

import (
	"context"

	"github.com/javierjpv/edenBooks/internal/modules/reviews/domain/entities"
	"github.com/javierjpv/edenBooks/internal/modules/reviews/domain/ports/repositories"
)

type ReviewService struct {
	repo repositories.ReviewRepository
}

func NewReviewService(repo repositories.ReviewRepository) *ReviewService {
	return &ReviewService{repo: repo}
}

func (s *ReviewService) CreateReview(ctx context.Context, r *entities.Review) error {
	return s.repo.CreateReview(ctx, r)
}

func (s *ReviewService) UpdateReview(ctx context.Context, r *entities.Review) error {
	return s.repo.UpdateReview(ctx, r)
}
func (s *ReviewService) DeleteReview(ctx context.Context, id uint) error {
	if _, err := s.repo.GetReviewByID(ctx, id); err != nil {
	}
	return s.repo.DeleteReview(ctx, id)
}
func (s *ReviewService) GetReviewByID(ctx context.Context, id uint) (*entities.Review, error) {
	return s.repo.GetReviewByID(ctx, id)
}
func (s *ReviewService) GetFilteredReviews(ctx context.Context, filters map[string]string) ([]entities.Review, error) {
	return s.repo.GetFilteredReviews(ctx, filters)
}
