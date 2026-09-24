package usecases

import (
	"github.com/javierjpv/edenBooks/internal/modules/orders/application/dto"
)

//go:generate mockgen -source=order_usecase.go -destination=mocks/order_usecase_mock.go -package=mocks
type OrderUseCase interface {
	CheckOrder(o dto.OrderRequest, productsIDs []uint) error

	CreateOrder(o dto.OrderRequest, productsIDs []uint) error

	UpdateOrder(id uint, o dto.OrderRequest) error

	DeleteOrder(id uint) error

	GetOrderByID(id uint) (*dto.OrderResponse, error)

	GetFilteredOrders(filters map[string]string) ([]dto.OrderResponse, error)
}
