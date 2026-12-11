package services

import (
	"context"

	"github.com/javierjpv/edenBooks/internal/modules/transactions/domain/entities"
)

type TransactionService interface {
	CreateTransaction(ctx context.Context, transaction *entities.Transaction) (*entities.Transaction, error)

	UpdateTransaction(ctx context.Context, transaction *entities.Transaction) error

	DeleteTransaction(ctx context.Context, id uint) error

	GetTransactionByID(ctx context.Context, id uint) (*entities.Transaction, error)

	GetFilteredTransactions(ctx context.Context, filters map[string]string) ([]entities.Transaction, error)
}
