package repositories

import (
	"context"

	"github.com/javierjpv/edenBooks/internal/modules/orders/domain/entities"
)

//go:generate mockgen -source=order_repository.go -destination=mocks/order_repository_mock.go -package=mocks
type OrderRepository interface{
	
	CreateOrder(ctx context.Context, order *entities.Order)(uint,error)

	UpdateOrder(ctx context.Context, order *entities.Order)error

	DeleteOrder(ctx context.Context, id uint)error

	GetOrderByID(ctx context.Context, id uint)(*entities.Order,error)
	
    GetFilteredOrders(ctx context.Context, filters map[string]string) (*[]entities.Order, error)
}