package usecases_test

import (
	"context"
	"testing"

	"github.com/javierjpv/edenBooks/internal/modules/orders/application/dto"
	"github.com/javierjpv/edenBooks/internal/modules/orders/application/usecases"
	"github.com/javierjpv/edenBooks/internal/modules/orders/domain/entities"
	serviceMocks "github.com/javierjpv/edenBooks/internal/modules/orders/domain/ports/services/mocks"
	"go.uber.org/mock/gomock"
)

func TestOrderUseCase_CreateOrder(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockService := serviceMocks.NewMockOrderService(ctrl)
	useCase := usecases.NewOrderUseCase(mockService)
    ctx:=context.Background()
	
	tests := []struct {
		name        string
		req         dto.OrderRequest
		productIDs  []uint
		expectCall  bool
		expectedErr error
	}{
		{
			name: "Success: Datos válidos",
			req:  dto.OrderRequest{State: "pending", UserID: 1, AddressID: 1, CarrierID: 1, TransactionID: 1},
			productIDs: []uint{10, 20},
			expectCall: true,
			expectedErr: nil,
		},
		{
			name: "Error: Missing Fields (State vacío)",
			req:  dto.OrderRequest{State: "", UserID: 1, AddressID: 1, CarrierID: 1, TransactionID: 1},
			productIDs: []uint{10},
			expectCall: false,
			expectedErr: usecases.ErrMissingFields,
		},
		{
			name: "Error: Invalid ID (AddressID = 0)",
			req:  dto.OrderRequest{State: "pending", UserID: 1, AddressID: 0, CarrierID: 1, TransactionID: 1},
			productIDs: []uint{10},
			expectCall: false,
			expectedErr: usecases.ErrInvalid,
		},
		{
			name: "Error: Invalid Product ID (0 en la lista)",
			req:  dto.OrderRequest{State: "pending", UserID: 1, AddressID: 1, CarrierID: 1, TransactionID: 1},
			productIDs: []uint{10, 0},
			expectCall: false,
			expectedErr: usecases.ErrInvalid,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.expectCall {
				mockService.EXPECT().CreateOrder(ctx, gomock.Any(), gomock.Any()).Return(nil)
			}

			err := useCase.CreateOrder(ctx, tt.req, tt.productIDs)

			if (err != nil && tt.expectedErr != nil && err.Error() != tt.expectedErr.Error()) ||
				(err != nil && tt.expectedErr == nil) ||
				(err == nil && tt.expectedErr != nil) {
				t.Errorf("CreateOrder() error = %v, expectedErr %v", err, tt.expectedErr)
			}
		})
	}
}

func TestOrderUseCase_GetFilteredOrders(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockService := serviceMocks.NewMockOrderService(ctrl)
	useCase := usecases.NewOrderUseCase(mockService)
    ctx:=context.Background()

	t.Run("Success: Sanea filtros y mapea a DTO", func(t *testing.T) {
		filters := map[string]string{
			"state":   "pending",
			"order":   "random_invalid", 
			"sort_by": "carrier_id",     
		}

		expectedFilters := map[string]string{
			"state":   "pending",
			"order":   "asc",
			"sort_by": "carrier_id",
		}

		serviceOrders := []entities.Order{
			{ID: 1, State: "pending", UserID: 1, AddressID: 1, CarrierID: 1, TransactionID: 1},
		}
		
		mockService.EXPECT().GetFilteredOrders(ctx, expectedFilters).Return(&serviceOrders, nil)

		responses, err := useCase.GetFilteredOrders(ctx, filters)

		if err != nil {
			t.Fatalf("error inesperado: %v", err)
		}
		if len(responses) != 1 {
			t.Errorf("se esperaba 1 respuesta, se obtuvieron %d", len(responses))
		}
		if responses[0].State != "pending" {
			t.Errorf("mapeo incorrecto, estado: %s", responses[0].State)
		}
		
		// verificar que el mapa original fue mutado (saneado)
		if filters["order"] != "asc" {
			t.Errorf("se esperaba que order se corrigiera a 'asc', se quedó en: %s", filters["order"])
		}
	})
}