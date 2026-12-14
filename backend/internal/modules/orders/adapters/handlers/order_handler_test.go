package handlers_test

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"testing"

	"github.com/javierjpv/edenBooks/internal/modules/orders/adapters/handlers"
	"github.com/javierjpv/edenBooks/internal/modules/orders/application/dto"
	usecaseMocks "github.com/javierjpv/edenBooks/internal/modules/orders/domain/ports/usecases/mocks"
	"github.com/javierjpv/edenBooks/internal/shared/echotest"
	"go.uber.org/mock/gomock"
)


func TestOrderHandler_CreateOrder(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockUseCase := usecaseMocks.NewMockOrderUseCase(ctrl)
	handler := handlers.NewOrderHandler(mockUseCase)
	ctx:=context.Background()

	tests := []struct {
		name               string
		reqBody            interface{}
		setupMock          func()
		expectedStatusCode int
		expectedBody       string
	}{
		{
			name: "Success: 201 Created",
			reqBody: map[string]interface{}{
				"order":       dto.OrderRequest{State: "pending", UserID: 1, AddressID: 1, CarrierID: 1, TransactionID: 1},
				"product_ids": []uint{1, 2, 3},
			},
			setupMock:          func() { mockUseCase.EXPECT().CreateOrder(ctx, gomock.Any(), gomock.Any()).Return(nil) },
			expectedStatusCode: http.StatusCreated,
			expectedBody:       "order creado correctamente",
		},
		{
			name:               "Error: 400 Bad Request (JSON inválido)",
			reqBody:            "json equivocado",
			setupMock:          func() {},
			expectedStatusCode: http.StatusBadRequest,
			expectedBody:       "error al recoger los datos",
		},
		{
			name: "Error: 400 Bad Request (Sin productos)",
			reqBody: map[string]interface{}{
				"order":       dto.OrderRequest{State: "pending", UserID: 1, AddressID: 1, CarrierID: 1, TransactionID: 1},
				"product_ids": []uint{},
			},
			setupMock:          func() {},
			expectedStatusCode: http.StatusBadRequest,
			expectedBody:       "Debe incluir al menos un producto en la orden",
		},
		{
			name: "Error: 500 Internal Server Error",
			reqBody: map[string]interface{}{
				"order":       dto.OrderRequest{State: "pending", UserID: 1, AddressID: 1, CarrierID: 1, TransactionID: 1},
				"product_ids": []uint{1},
			},
			setupMock:          func() { mockUseCase.EXPECT().CreateOrder(ctx, gomock.Any(), gomock.Any()).Return(errors.New("db error")) },
			expectedStatusCode: http.StatusInternalServerError,
			expectedBody:       "Error al crear el order",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.setupMock()
			c, rec := echotest.CreateEchoContext(http.MethodPost, "/orders", tt.reqBody, nil, "")
			err := handler.CreateOrder(c)

			if err != nil {
				t.Fatalf("handler devolvió error inesperado: %v", err)
			}
			if rec.Code != tt.expectedStatusCode {
				t.Errorf("Expected status %d, got %d", tt.expectedStatusCode, rec.Code)
			}
			if !strings.Contains(rec.Body.String(), tt.expectedBody) {
				t.Errorf("Expected body to contain '%s', got: %s", tt.expectedBody, rec.Body.String())
			}
		})
	}
}


func TestOrderHandler_UpdateOrder(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockUseCase := usecaseMocks.NewMockOrderUseCase(ctrl)
	handler := handlers.NewOrderHandler(mockUseCase)
	ctx:=context.Background()

	tests := []struct {
		name               string
		params             map[string]string
		reqBody            interface{}
		setupMock          func()
		expectedStatusCode int
		expectedBody       string
	}{
		{
			name:             "Error: 400 Bad Request (ID inválido)",
			params:           map[string]string{"id": "abc"},
			reqBody:          dto.OrderRequest{State: "state", UserID: 1, AddressID: 1, CarrierID: 1, TransactionID: 1},
			setupMock:        func() {},
			expectedStatusCode: http.StatusBadRequest,
			expectedBody:       "ID inválido",
		},
		{
			name:             "Error: 400 Bad Request (JSON inválido)",
			params:           map[string]string{"id": "1"},
			reqBody:          "json equivocado",
			setupMock:        func() {},
			expectedStatusCode: http.StatusBadRequest,
			expectedBody:       "error al recoger los datos",
		},
		{
			name:             "Success: 200 OK",
			params:           map[string]string{"id": "1"},
			reqBody:          dto.OrderRequest{State: "shipped", UserID: 1, AddressID: 1, CarrierID: 1, TransactionID: 1},
			setupMock:        func() { mockUseCase.EXPECT().UpdateOrder(ctx, uint(1), gomock.Any()).Return(nil) },
			expectedStatusCode: http.StatusOK,
			expectedBody:       "order actualizado correctamente",
		},
		{
			name:             "Error: 500 Internal Server Error",
			params:           map[string]string{"id": "1"},
			reqBody:          dto.OrderRequest{State: "shipped", UserID: 1, AddressID: 1, CarrierID: 1, TransactionID: 1},
			setupMock:        func() { mockUseCase.EXPECT().UpdateOrder(ctx, uint(1), gomock.Any()).Return(errors.New("db error")) },
			expectedStatusCode: http.StatusInternalServerError,
			expectedBody:       "Error al actualizar el order",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.setupMock()
			c, rec := echotest.CreateEchoContext(http.MethodPut, "/orders/1", tt.reqBody, tt.params, "")
			err := handler.UpdateOrder(c)

			if err != nil {
				t.Fatalf("handler devolvió error inesperado: %v", err)
			}
			if rec.Code != tt.expectedStatusCode {
				t.Errorf("Expected status %d, got %d", tt.expectedStatusCode, rec.Code)
			}
			if !strings.Contains(rec.Body.String(), tt.expectedBody) {
				t.Errorf("Expected body to contain '%s', got: %s", tt.expectedBody, rec.Body.String())
			}
		})
	}
}


func TestOrderHandler_DeleteOrder(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockUseCase := usecaseMocks.NewMockOrderUseCase(ctrl)
	handler := handlers.NewOrderHandler(mockUseCase)
    ctx:=context.Background()

	tests := []struct {
		name               string
		params             map[string]string
		setupMock          func()
		expectedStatusCode int
		expectedBody       string
	}{
		{
			name:             "Error: 400 Bad Request (ID inválido)",
			params:           map[string]string{"id": "abc"},
			setupMock:        func() {},
			expectedStatusCode: http.StatusBadRequest,
			expectedBody:       "ID inválido",
		},
		{
			name:             "Success: 200 OK",
			params:           map[string]string{"id": "1"},
			setupMock:        func() { mockUseCase.EXPECT().DeleteOrder(ctx, uint(1)).Return(nil) },
			expectedStatusCode: http.StatusOK,
			expectedBody:       "order borrado correctamente",
		},
		{
			name:             "Error: 500 Internal Server Error",
			params:           map[string]string{"id": "1"},
			setupMock:        func() { mockUseCase.EXPECT().DeleteOrder(ctx, uint(1)).Return(errors.New("db error")) },
			expectedStatusCode: http.StatusInternalServerError,
			expectedBody:       "Error al borrar el order",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.setupMock()
			c, rec := echotest.CreateEchoContext(http.MethodDelete, "/orders/1", nil, tt.params, "")
			err := handler.DeleteOrder(c)

			if err != nil {
				t.Fatalf("handler devolvió error inesperado: %v", err)
			}
			if rec.Code != tt.expectedStatusCode {
				t.Errorf("Expected status %d, got %d", tt.expectedStatusCode, rec.Code)
			}
			if !strings.Contains(rec.Body.String(), tt.expectedBody) {
				t.Errorf("Expected body to contain '%s', got: %s", tt.expectedBody, rec.Body.String())
			}
		})
	}
}


func TestOrderHandler_GetOrderByID(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockUseCase := usecaseMocks.NewMockOrderUseCase(ctrl)
	handler := handlers.NewOrderHandler(mockUseCase)
    ctx:=context.Background()

	tests := []struct {
		name               string
		params             map[string]string
		setupMock          func()
		expectedStatusCode int
		expectedBody       string
	}{
		{
			name:             "Error: 400 Bad Request (ID inválido)",
			params:           map[string]string{"id": "abc"},
			setupMock:        func() {},
			expectedStatusCode: http.StatusBadRequest,
			expectedBody:       "ID inválido",
		},
		{
			name:             "Error: 404 Not Found",
			params:           map[string]string{"id": "99"},
			setupMock:        func() { mockUseCase.EXPECT().GetOrderByID(ctx, uint(99)).Return(nil, errors.New("not found")) },
			expectedStatusCode: http.StatusNotFound,
			expectedBody:       "Error al obtener el order",
		},
		{
			name:             "Success: 200 OK",
			params:           map[string]string{"id": "1"},
			setupMock:        func() { mockUseCase.EXPECT().GetOrderByID(ctx, uint(1)).Return(&dto.OrderResponse{}, nil) },
			expectedStatusCode: http.StatusOK,
			expectedBody:       "{", 
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.setupMock()
			c, rec := echotest.CreateEchoContext(http.MethodGet, "/orders/1", nil, tt.params, "")
			err := handler.GetOrderByID(c)

			if err != nil {
				t.Fatalf("handler devolvió error inesperado: %v", err)
			}
			if rec.Code != tt.expectedStatusCode {
				t.Errorf("Expected status %d, got %d", tt.expectedStatusCode, rec.Code)
			}
			if !strings.Contains(rec.Body.String(), tt.expectedBody) {
				t.Errorf("Expected body to contain '%s', got: %s", tt.expectedBody, rec.Body.String())
			}
		})
	}
}

func TestOrderHandler_GetFilteredOrders(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockUseCase := usecaseMocks.NewMockOrderUseCase(ctrl)
	handler := handlers.NewOrderHandler(mockUseCase)
	ctx:=context.Background()
	validToken := echotest.GenerateTestToken(t, 10, "supersecret")

	tests := []struct {
		name               string
		queryParams        string
		authToken          string
		setupMock          func()
		expectedStatusCode int
		expectedBody       string
	}{
		{
			name:               "Error: 401 Unauthorized (Sin Token)",
			queryParams:        "",
			authToken:          "",
			setupMock:          func() {},
			expectedStatusCode: http.StatusUnauthorized,
			expectedBody:       "Token no proporcionado",
		},
		{
			name:               "Error: 401 Unauthorized (Token Inválido)",
			queryParams:        "",
			authToken:          "Bearer token_falso",
			setupMock:          func() {},
			expectedStatusCode: http.StatusUnauthorized,
			expectedBody:       "Token inválido",
		},
		{
			name:        "Success: 200 OK con filtros",
			queryParams: "?state=pending&page=1",
			authToken:   validToken,
			setupMock: func() {
				expectedFilters := map[string]string{
					"state":   "pending",
					"page":    "1",
					"user_id": "10",
				}
				mockUseCase.EXPECT().GetFilteredOrders(ctx, expectedFilters).Return([]dto.OrderResponse{{}}, nil)
			},
			expectedStatusCode: http.StatusOK,
			expectedBody:       "[", 
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.setupMock()
			target := "/orders/filter" + tt.queryParams
			c, rec := echotest.CreateEchoContext(http.MethodGet, target, nil, nil, tt.authToken)
			err := handler.GetFilteredOrders(c)

			if err != nil {
				t.Fatalf("handler devolvió error inesperado: %v", err)
			}
			if rec.Code != tt.expectedStatusCode {
				t.Errorf("Expected status %d, got %d", tt.expectedStatusCode, rec.Code)
			}
			if !strings.Contains(rec.Body.String(), tt.expectedBody) {
				t.Errorf("Expected body to contain '%s', got: %s", tt.expectedBody, rec.Body.String())
			}
		})
	}
}