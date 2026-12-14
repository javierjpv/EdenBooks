package handlers_test

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"testing"

	"github.com/javierjpv/edenBooks/internal/modules/products/adapters/handlers"
	"github.com/javierjpv/edenBooks/internal/modules/products/application/dto"
	"github.com/javierjpv/edenBooks/internal/modules/products/domain/entities"
	usecaseMocks "github.com/javierjpv/edenBooks/internal/modules/products/domain/ports/usecases/mocks"
	"github.com/javierjpv/edenBooks/internal/shared/echotest"
	"go.uber.org/mock/gomock"
)

func TestProductHandler_CreateProduct(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockUseCase := usecaseMocks.NewMockProductUseCase(ctrl)
	handler := handlers.NewProductHandler(mockUseCase)
    ctx:=context.Background()

	tests := []struct {
		name               string
		reqBody            interface{}
		setupMock          func()
		expectedStatusCode int
		expectedBody       string
	}{
		{
			name:               "Success: 201 Created",
			reqBody:            dto.ProductRequest{Name: "Libro Go", Description: "Desc", Price: 30, CategoryID: 1, UserID: 1, ImageURL: "url"},
			setupMock:          func() { mockUseCase.EXPECT().CreateProduct(ctx, gomock.Any()).Return(nil) },
			expectedStatusCode: http.StatusCreated,
			expectedBody:       "producto creado correctamente",
		},
		{
			name:               "Error: 400 Bad Request (JSON inválido)",
			reqBody:            "esto no es un json valido",
			setupMock:          func() {},
			expectedStatusCode: http.StatusBadRequest,
			expectedBody:       "error al recoger los datos",
		},
		{
			name:               "Error: 500 Internal Server Error",
			reqBody:            dto.ProductRequest{Name: "Libro Go", Description: "Desc", Price: 30, CategoryID: 1, UserID: 1, ImageURL: "url"},
			setupMock:          func() { mockUseCase.EXPECT().CreateProduct(ctx, gomock.Any()).Return(errors.New("db error")) },
			expectedStatusCode: http.StatusInternalServerError,
			expectedBody:       "Error al crear el producto",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// (mock) programado para que responda de una forma concreta.
			tt.setupMock()

			// lo unico que hace CreateEchoContext es crear 2 objetos, uno es el contexto de echo y el
			// otro es como la caja negra de lo que pasa en context en el presente y futuro ya que es una referncia
			c, rec := echotest.CreateEchoContext(http.MethodPost, "/products", tt.reqBody, nil, "")

			// CreateProduct hace la verdadera llamada y como rec esta pasado por referencia todo lo que vaya ocurriendo se va rellenando alli
			// por esa razon usamos rec en los if
			err := handler.CreateProduct(c)
			if err != nil {
				t.Fatalf("handler devolvió error inesperado: %v", err)
			}
			// Aquí es donde realmente comprobamos que la lógica del Handler es correcta
			if rec.Code != tt.expectedStatusCode {
				t.Errorf("Expected status %d, got %d", tt.expectedStatusCode, rec.Code)
			}
			if !strings.Contains(rec.Body.String(), tt.expectedBody) {
				t.Errorf("Expected body to contain '%s', got: %s", tt.expectedBody, rec.Body.String())
			}
		})
	}
}

func TestProductHandler_UpdateProduct(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	mockUseCase := usecaseMocks.NewMockProductUseCase(ctrl)
	handler := handlers.NewProductHandler(mockUseCase)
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
			name:               "Error: 400 Bad Request (ID no numérico)",
			params:             map[string]string{"id": "abc"},
			reqBody:            dto.ProductRequest{Name: "Libro"},
			setupMock:          func() {},
			expectedStatusCode: http.StatusBadRequest,
			expectedBody:       "ID inválido",
		},
		{
			name:               "Success: 200 OK",
			params:             map[string]string{"id": "1"},
			reqBody:            dto.ProductRequest{Name: "Libro Actualizado", Price: 50, CategoryID: 1, UserID: 1, ImageURL: "url"},
			setupMock:          func() { mockUseCase.EXPECT().UpdateProduct(ctx, uint(1), gomock.Any()).Return(nil) },
			expectedStatusCode: http.StatusOK,
			expectedBody:       "producto actualizado correctamente",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.setupMock()
			c, rec := echotest.CreateEchoContext(http.MethodPut, "/products/1", tt.reqBody, tt.params, "")
			err := handler.UpdateProduct(c)
			if err != nil {
				t.Fatalf("handler devolvió error inesperado: %v", err)
			}
			if rec.Code != tt.expectedStatusCode {
				t.Errorf("Expected status %d, got %d", tt.expectedStatusCode, rec.Code)
			}
			if !strings.Contains(rec.Body.String(), tt.expectedBody) {
				t.Errorf("Expected body to contain '%s'", tt.expectedBody)
			}
		})
	}
}

func TestProductHandler_DeleteProduct(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	mockUseCase := usecaseMocks.NewMockProductUseCase(ctrl)
	handler := handlers.NewProductHandler(mockUseCase)
    ctx:=context.Background()
	
	tests := []struct {
		name               string
		params             map[string]string
		setupMock          func()
		expectedStatusCode int
		expectedBody       string
	}{
		{
			name:               "Error: 400 Bad Request (ID no numérico)",
			params:             map[string]string{"id": "abc"},
			setupMock:          func() {},
			expectedStatusCode: http.StatusBadRequest,
			expectedBody:       "ID inválido",
		},
		{
			name:               "Success: 200 OK",
			params:             map[string]string{"id": "1"},
			setupMock:          func() { mockUseCase.EXPECT().DeleteProduct(ctx, uint(1)).Return(nil) },
			expectedStatusCode: http.StatusOK,
			expectedBody:       "producto borrado correctamente",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.setupMock()
			c, rec := echotest.CreateEchoContext(http.MethodDelete, "/products/1", nil, tt.params, "")
			err := handler.DeleteProduct(c)
			if err != nil {
				t.Fatalf("handler devolvió error inesperado: %v", err)
			}
			if rec.Code != tt.expectedStatusCode {
				t.Errorf("Expected status %d, got %d", tt.expectedStatusCode, rec.Code)
			}
			if !strings.Contains(rec.Body.String(), tt.expectedBody) {
				t.Errorf("Expected body to contain '%s'", tt.expectedBody)
			}
		})
	}
}

func TestProductHandler_GetProductByID(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	mockUseCase := usecaseMocks.NewMockProductUseCase(ctrl)
	handler := handlers.NewProductHandler(mockUseCase)
    ctx:=context.Background()
	validToken := echotest.GenerateTestToken(t, 10, "supersecret")

	tests := []struct {
		name               string
		params             map[string]string
		authToken          string
		setupMock          func()
		expectedStatusCode int
		expectedBody       string
	}{
		{
			name:               "Error: 401 Unauthorized (Sin Token)",
			params:             map[string]string{"id": "1"},
			authToken:          "",
			setupMock:          func() {},
			expectedStatusCode: http.StatusUnauthorized,
			expectedBody:       "Token no proporcionado",
		},
		{
			name:               "Error: 400 Bad Request (ID no numérico)",
			params:             map[string]string{"id": "abc"},
			authToken:          validToken,
			setupMock:          func() {},
			expectedStatusCode: http.StatusBadRequest,
			expectedBody:       "ID inválido",
		},
		{
			name:      "Success: 200 OK",
			params:    map[string]string{"id": "1"},
			authToken: validToken,
			setupMock: func() {
				mockUseCase.EXPECT().GetProductByID(ctx, uint(1), uint(10)).Return(&dto.ProductResponse{
					Product:    entities.Product{ID: 1, Name: "Libro Go"},
					IsFavorite: true,
				}, nil)
			},
			expectedStatusCode: http.StatusOK,
			expectedBody:       "Libro Go",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.setupMock()
			c, rec := echotest.CreateEchoContext(http.MethodGet, "/products/1", nil, tt.params, tt.authToken)
			err := handler.GetProductByID(c)
			if err != nil {
				t.Fatalf("handler devolvió error inesperado: %v", err)
			}
			if rec.Code != tt.expectedStatusCode {
				t.Errorf("Expected status %d, got %d", tt.expectedStatusCode, rec.Code)
			}
			if !strings.Contains(rec.Body.String(), tt.expectedBody) {
				t.Errorf("Expected body to contain '%s'", tt.expectedBody)
			}
		})
	}
}

func TestProductHandler_AddToFavorites(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	mockUseCase := usecaseMocks.NewMockProductUseCase(ctrl)
	handler := handlers.NewProductHandler(mockUseCase)

	validToken := echotest.GenerateTestToken(t, 10, "supersecret")
	ctx:=context.Background()
	
	tests := []struct {
		name               string
		params             map[string]string
		authToken          string
		setupMock          func()
		expectedStatusCode int
		expectedBody       string
	}{
		{
			name:               "Success: 200 OK",
			params:             map[string]string{"id": "5"},
			authToken:          validToken,
			setupMock:          func() { mockUseCase.EXPECT().AddToFavorites(ctx,uint(10), uint(5)).Return(nil) },
			expectedStatusCode: http.StatusOK,
			expectedBody:       "Añadido a favoritos",
		},
		{
			name:               "Error: 404 Not Found",
			params:             map[string]string{"id": "99"},
			authToken:          validToken,
			setupMock:          func() { mockUseCase.EXPECT().AddToFavorites(ctx,uint(10), uint(99)).Return(errors.New("not found")) },
			expectedStatusCode: http.StatusNotFound,
			expectedBody:       "Error al añadir a favoritos",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.setupMock()
			c, rec := echotest.CreateEchoContext(http.MethodPost, "/products/5/favorites", nil, tt.params, tt.authToken)
			err := handler.AddToFavorites(c)
			if err != nil {
				t.Fatalf("handler devolvió error inesperado: %v", err)
			}
			if rec.Code != tt.expectedStatusCode {
				t.Errorf("Expected status %d, got %d", tt.expectedStatusCode, rec.Code)
			}
			if !strings.Contains(rec.Body.String(), tt.expectedBody) {
				t.Errorf("Expected body to contain '%s'", tt.expectedBody)
			}
		})
	}
}

func TestProductHandler_RemoveFromFavorites(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	mockUseCase := usecaseMocks.NewMockProductUseCase(ctrl)
	handler := handlers.NewProductHandler(mockUseCase)
    ctx:=context.Background()
	validToken := echotest.GenerateTestToken(t, 10, "supersecret")

	tests := []struct {
		name               string
		params             map[string]string
		authToken          string
		setupMock          func()
		expectedStatusCode int
		expectedBody       string
	}{
		{
			name:               "Success: 200 OK",
			params:             map[string]string{"id": "5"},
			authToken:          validToken,
			setupMock:          func() { mockUseCase.EXPECT().RemoveFromFavorites(ctx, uint(10), uint(5)).Return(nil) },
			expectedStatusCode: http.StatusOK,
			expectedBody:       "eliminado a favoritos",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.setupMock()
			c, rec := echotest.CreateEchoContext(http.MethodDelete, "/products/5/favorites", nil, tt.params, tt.authToken)
			err := handler.RemoveFromFavorites(c)
			if err != nil {
				t.Fatalf("handler devolvió error inesperado: %v", err)
			}
			if rec.Code != tt.expectedStatusCode {
				t.Errorf("Expected status %d, got %d", tt.expectedStatusCode, rec.Code)
			}
			if !strings.Contains(rec.Body.String(), tt.expectedBody) {
				t.Errorf("Expected body to contain '%s'", tt.expectedBody)
			}
		})
	}
}

func TestProductHandler_GetFavorites(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	mockUseCase := usecaseMocks.NewMockProductUseCase(ctrl)
	handler := handlers.NewProductHandler(mockUseCase)
    ctx:=context.Background()
	validToken := echotest.GenerateTestToken(t, 10, "supersecret")

	tests := []struct {
		name               string
		authToken          string
		setupMock          func()
		expectedStatusCode int
		expectedBody       string
	}{
		{
			name:               "Error: 401 Unauthorized (Sin Token)",
			authToken:          "",
			setupMock:          func() {},
			expectedStatusCode: http.StatusUnauthorized,
			expectedBody:       "Token no proporcionado",
		},
		{
			name:      "Success: 200 OK",
			authToken: validToken,
			setupMock: func() {
				mockUseCase.EXPECT().GetFavorites(ctx, uint(10)).Return([]entities.Product{{ID: 1, Name: "Libro"}}, nil)
			},
			expectedStatusCode: http.StatusOK,
			expectedBody:       "Libro",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.setupMock()
			c, rec := echotest.CreateEchoContext(http.MethodGet, "/products/favorites", nil, nil, tt.authToken)
			err := handler.GetFavorites(c)
			if err != nil {
				t.Fatalf("handler devolvió error inesperado: %v", err)
			}
			if rec.Code != tt.expectedStatusCode {
				t.Errorf("Expected status %d, got %d", tt.expectedStatusCode, rec.Code)
			}
			if !strings.Contains(rec.Body.String(), tt.expectedBody) {
				t.Errorf("Expected body to contain '%s'", tt.expectedBody)
			}
		})
	}
}

func TestProductHandler_GetProductsWithFavorites(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	mockUseCase := usecaseMocks.NewMockProductUseCase(ctrl)
	handler := handlers.NewProductHandler(mockUseCase)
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
			authToken:          "",
			setupMock:          func() {},
			expectedStatusCode: http.StatusUnauthorized,
			expectedBody:       "Token no proporcionado",
		},
		{
			name:        "Success: 200 OK con filtros",
			queryParams: "?sort_by=price&order=desc",
			authToken:   validToken,
			setupMock: func() {
				mockUseCase.EXPECT().GetProductsWithFavorites(ctx, uint(10), gomock.Any()).Return([]dto.ProductResponse{
					{Product: entities.Product{ID: 1, Name: "Libro"}, IsFavorite: true},
				}, nil)
			},
			expectedStatusCode: http.StatusOK,
			expectedBody:       "Libro",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.setupMock()
			target := "/products/with-favorites" + tt.queryParams
			c, rec := echotest.CreateEchoContext(http.MethodGet, target, nil, nil, tt.authToken)
			err := handler.GetProductsWithFavorites(c)
			if err != nil {
				t.Fatalf("handler devolvió error inesperado: %v", err)
			}
			if rec.Code != tt.expectedStatusCode {
				t.Errorf("Expected status %d, got %d", tt.expectedStatusCode, rec.Code)
			}
			if !strings.Contains(rec.Body.String(), tt.expectedBody) {
				t.Errorf("Expected body to contain '%s'", tt.expectedBody)
			}
		})
	}
}
