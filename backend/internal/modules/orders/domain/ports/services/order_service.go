package services

import (
	"context"

	"github.com/javierjpv/edenBooks/internal/modules/orders/domain/entities"
)

//go:generate mockgen -source=order_service.go -destination=mocks/order_service_mock.go -package=mocks
type OrderService interface {
	CheckOrder(ctx context.Context, order *entities.Order, productIDs []uint) error

	AddOrderIDToProducts(ctx context.Context, orderID uint, productsIDs []uint) error

	CreateOrder(ctx context.Context, order *entities.Order, productIDs []uint) error

	UpdateOrder(ctx context.Context, order *entities.Order) error

	DeleteOrder(ctx context.Context, id uint) error

	GetOrderByID(ctx context.Context, id uint) (*entities.Order, error)

	GetFilteredOrders(ctx context.Context, filters map[string]string) (*[]entities.Order, error)

	ListenPaymentCreated(ctx context.Context)
}
