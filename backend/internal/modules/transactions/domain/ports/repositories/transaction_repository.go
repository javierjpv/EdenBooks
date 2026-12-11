package repositories

import (
	"context"

	"github.com/javierjpv/edenBooks/internal/modules/transactions/domain/entities"
)

type TransactionRepository interface {
	CreateTransaction(ctx context.Context, t *entities.Transaction) (*entities.Transaction, error)

	UpdateTransaction(ctx context.Context, t *entities.Transaction) error

	DeleteTransaction(ctx context.Context, id uint) error

	GetTransactionByID(ctx context.Context, id uint) (*entities.Transaction, error)

	GetFilteredTransactions(ctx context.Context, filters map[string]string) ([]entities.Transaction, error)
}
