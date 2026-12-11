package usecases

import (
	"context"

	"github.com/javierjpv/edenBooks/internal/modules/orders/application/dto"
)

//go:generate mockgen -source=order_usecase.go -destination=mocks/order_usecase_mock.go -package=mocks
type OrderUseCase interface {
	CheckOrder(ctx context.Context, o dto.OrderRequest, productsIDs []uint) error

	CreateOrder(ctx context.Context, o dto.OrderRequest, productsIDs []uint) error

	UpdateOrder(ctx context.Context, id uint, o dto.OrderRequest) error

	DeleteOrder(ctx context.Context, id uint) error

	GetOrderByID(ctx context.Context, id uint) (*dto.OrderResponse, error)

	GetFilteredOrders(ctx context.Context, filters map[string]string) ([]dto.OrderResponse, error)
}
