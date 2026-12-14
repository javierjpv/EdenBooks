package services_test

import (
	"context"
	"testing"

	"github.com/javierjpv/edenBooks/internal/modules/orders/adapters/services"
	"github.com/javierjpv/edenBooks/internal/modules/orders/domain/entities"
	repoMocks "github.com/javierjpv/edenBooks/internal/modules/orders/domain/ports/repositories/mocks"

	addressMocks "github.com/javierjpv/edenBooks/internal/modules/addresses/domain/ports/services/mocks"
	carrierMocks "github.com/javierjpv/edenBooks/internal/modules/carriers/domain/ports/services/mocks"
	userMocks "github.com/javierjpv/edenBooks/internal/modules/users/domain/ports/services/mocks"

	productEntities "github.com/javierjpv/edenBooks/internal/modules/products/domain/entities"
	productMocks "github.com/javierjpv/edenBooks/internal/modules/products/domain/ports/services/mocks"
	"go.uber.org/mock/gomock"
)

type mockEventBus struct{}

func (m *mockEventBus) Publish(topic string, data interface{}) error                 { return nil }
func (m *mockEventBus) Subscribe(topic string, handler func(data interface{})) error { return nil }

func TestOrderService_CreateOrder(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockRepo := repoMocks.NewMockOrderRepository(ctrl)
	mockProduct := productMocks.NewMockProductService(ctrl)
	mockUser := userMocks.NewMockUserService(ctrl)
	mockAddress := addressMocks.NewMockAddressService(ctrl)
	mockCarrier := carrierMocks.NewMockCarrierService(ctrl)
	eventBus := &mockEventBus{}
	svc := services.NewOrderService(mockRepo, mockProduct, mockAddress, mockCarrier, mockUser, eventBus)
    ctx:=context.Background()
	
	t.Run("Success: Crea orden y actualiza productos", func(t *testing.T) {
		order := &entities.Order{ID: 1, State: "pending", UserID: 10, AddressID: 20, CarrierID: 30, TransactionID: 40}
		productIDs := []uint{100, 101}

		mockUser.EXPECT().GetUserByID(ctx, order.UserID).Return(nil, nil)
		mockAddress.EXPECT().GetAddressByID(ctx, order.AddressID).Return(nil, nil)
		mockCarrier.EXPECT().GetCarrierByID(ctx, order.CarrierID).Return(nil, nil)
		mockProduct.EXPECT().GetProductByID(ctx, uint(100)).Return(&productEntities.Product{ID: 100, Sold: false}, nil)
		mockProduct.EXPECT().GetProductByID(ctx, uint(101)).Return(&productEntities.Product{ID: 101, Sold: false}, nil)

		mockRepo.EXPECT().CreateOrder(ctx, gomock.Any()).Return(uint(1), nil)
		mockRepo.EXPECT().GetOrderByID(ctx, uint(1)).Return(order, nil)
		mockProduct.EXPECT().GetProductByID(ctx, uint(100)).Return(&productEntities.Product{ID: 100, Sold: false}, nil)
		mockProduct.EXPECT().UpdateProduct(ctx, gomock.Any()).Return(nil)
		mockProduct.EXPECT().GetProductByID(ctx, uint(101)).Return(&productEntities.Product{ID: 101, Sold: false}, nil)
		mockProduct.EXPECT().UpdateProduct(ctx, gomock.Any()).Return(nil)

		err := svc.CreateOrder(ctx, order, productIDs)
		if err != nil {
			t.Fatalf("se esperaba nil, se obtuvo: %v", err)
		}
	})

	t.Run("Error: Producto ya vendido (CheckOrder falla)", func(t *testing.T) {
		order := &entities.Order{UserID: 10, AddressID: 20, CarrierID: 30}

		mockUser.EXPECT().GetUserByID(ctx, order.UserID).Return(nil, nil)
		mockAddress.EXPECT().GetAddressByID(ctx, order.AddressID).Return(nil, nil)
		mockCarrier.EXPECT().GetCarrierByID(ctx, order.CarrierID).Return(nil, nil)
		mockProduct.EXPECT().GetProductByID(ctx, uint(100)).Return(&productEntities.Product{ID: 100, Sold: true}, nil)

		err := svc.CreateOrder(ctx, order, []uint{100})
		if err == nil || err.Error() != "product has already been sold" {
			t.Errorf("se esperaba error de producto vendido, se obtuvo: %v", err)
		}
	})
}

func TestOrderService_GetFilteredOrders(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockRepo := repoMocks.NewMockOrderRepository(ctrl)
	svc := services.NewOrderService(mockRepo, nil, nil, nil, nil, &mockEventBus{})
    ctx:=context.Background()

	t.Run("Success: Devuelve órdenes filtradas", func(t *testing.T) {
		filters := map[string]string{"state": "pending"}
		expectedOrders := []entities.Order{{ID: 1, State: "pending"}}

		mockRepo.EXPECT().GetFilteredOrders(ctx, filters).Return(&expectedOrders, nil)

		orders, err := svc.GetFilteredOrders(ctx, filters)
		if err != nil {
			t.Fatalf("error inesperado: %v", err)
		}
		if len(*orders) != 1 || (*orders)[0].State != "pending" {
			t.Errorf("resultado inesperado: %+v", orders)
		}
	})
}
