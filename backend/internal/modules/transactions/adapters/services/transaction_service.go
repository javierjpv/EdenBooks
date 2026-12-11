package services

import (
	"context"

	"github.com/javierjpv/edenBooks/internal/modules/transactions/domain/entities"
	"github.com/javierjpv/edenBooks/internal/modules/transactions/domain/ports/repositories"
)

type TransactionService struct {
	repo repositories.TransactionRepository
}

func NewTransactionService(repo repositories.TransactionRepository) *TransactionService {
	return &TransactionService{repo: repo}
}

func (s *TransactionService) CreateTransaction(ctx context.Context, t *entities.Transaction) (*entities.Transaction, error) {
	return s.repo.CreateTransaction(ctx, t)
}

func (s *TransactionService) UpdateTransaction(ctx context.Context, t *entities.Transaction) error {
	return s.repo.UpdateTransaction(ctx, t)
}

func (s *TransactionService) DeleteTransaction(ctx context.Context, id uint) error {
	if _, err := s.repo.GetTransactionByID(ctx, id); err != nil {
		return err
	}
	return s.repo.DeleteTransaction(ctx, id)
}

func (s *TransactionService) GetTransactionByID(ctx context.Context, id uint) (*entities.Transaction, error) {
	return s.repo.GetTransactionByID(ctx, id)
}

func (s *TransactionService) GetFilteredTransactions(ctx context.Context, filters map[string]string) ([]entities.Transaction, error) {
	return s.repo.GetFilteredTransactions(ctx, filters)
}
