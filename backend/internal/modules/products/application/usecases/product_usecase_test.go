package usecases_test

import (
	"context"
	"errors"
	"reflect"
	"testing"

	"github.com/javierjpv/edenBooks/internal/modules/products/application/dto"
	"github.com/javierjpv/edenBooks/internal/modules/products/application/usecases"
	productEntities "github.com/javierjpv/edenBooks/internal/modules/products/domain/entities"
	serviceMocks "github.com/javierjpv/edenBooks/internal/modules/products/domain/ports/services/mocks"
	"go.uber.org/mock/gomock"
)

func TestProductUseCase_CreateProduct(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockService := serviceMocks.NewMockProductService(ctrl)
	useCase := usecases.NewProductUseCase(mockService)
	ctx, _ := context.WithCancel(context.Background())

	tests := []struct {
		name        string
		req         dto.ProductRequest
		expectCall  bool
		expectedErr error
	}{
		{
			name: "Success: Datos válidos",
			req: dto.ProductRequest{
				Name: "Clean Architecture", Description: "Libro top", Price: 45.0,
				CategoryID: 1, UserID: 10, ImageURL: "http://img.com",
			},
			expectCall:  true,
			expectedErr: nil,
		},
		{
			name: "Error: Falta nombre",
			req: dto.ProductRequest{
				Name: "", Description: "Libro", Price: 10.0,
				CategoryID: 1, UserID: 1, ImageURL: "url",
			},
			expectCall:  false,
			expectedErr: usecases.ErrMissingFields,
		},
		{
			name: "Error: Falta descripción",
			req: dto.ProductRequest{
				Name: "Libro", Description: "", Price: 10.0,
				CategoryID: 1, UserID: 1, ImageURL: "url",
			},
			expectCall:  false,
			expectedErr: usecases.ErrMissingFields,
		},
		{
			name: "Error: Precio <= 0",
			req: dto.ProductRequest{
				Name: "Libro", Description: "Desc", Price: 0,
				CategoryID: 1, UserID: 1, ImageURL: "url",
			},
			expectCall:  false,
			expectedErr: errors.New("price can not be <= 0"),
		},
		{
			name: "Error: CategoryID es 0",
			req: dto.ProductRequest{
				Name: "Libro", Description: "Desc", Price: 10.0,
				CategoryID: 0, UserID: 1, ImageURL: "url",
			},
			expectCall:  false,
			expectedErr: usecases.ErrInvalid,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.expectCall {
				mockService.EXPECT().CreateProduct(ctx, gomock.Any()).Return(nil)
			}

			err := useCase.CreateProduct(ctx, tt.req)

			if (err != nil && tt.expectedErr != nil && err.Error() != tt.expectedErr.Error()) ||
				(err != nil && tt.expectedErr == nil) ||
				(err == nil && tt.expectedErr != nil) {
				t.Errorf("CreateProduct() error = %v, expectedErr %v", err, tt.expectedErr)
			}
		})
	}
}

func TestProductUseCase_GetFilteredProducts(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockService := serviceMocks.NewMockProductService(ctrl)
	useCase := usecases.NewProductUseCase(mockService)
	ctx, _ := context.WithCancel(context.Background())

	tests := []struct {
		name            string
		inputFilters    map[string]string
		expectedFilters map[string]string
		expectedErr     error
	}{
		{
			name: "Success: Filtros válidos se pasan igual",
			inputFilters: map[string]string{
				"name": "Go", "order": "desc", "sort_by": "price",
			},
			expectedFilters: map[string]string{
				"name": "Go", "order": "desc", "sort_by": "price",
			},
			expectedErr: nil,
		},
		{
			name: "Success: Corrige 'order' inválido a 'asc'",
			inputFilters: map[string]string{
				"name": "Java", "order": "random_gibberish",
			},
			expectedFilters: map[string]string{
				"name": "Java", "order": "asc",
			},
			expectedErr: nil,
		},
		{
			name: "Success: Elimina 'sort_by' no permitido",
			inputFilters: map[string]string{
				"name": "Python", "sort_by": "author",
			},
			expectedFilters: map[string]string{
				"name": "Python",
			},
			expectedErr: nil,
		},
		{
			name:            "Success: Mapa vacío no falla",
			inputFilters:    map[string]string{},
			expectedFilters: map[string]string{},
			expectedErr:     nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			filtersToPass := make(map[string]string)
			for k, v := range tt.inputFilters {
				filtersToPass[k] = v
			}

			mockService.EXPECT().
				GetFilteredProducts(ctx, tt.expectedFilters).
				Return([]productEntities.Product{}, nil)

			_, err := useCase.GetFilteredProducts(ctx, filtersToPass)

			if err != nil && tt.expectedErr == nil {
				t.Errorf("GetFilteredProducts() unexpected error = %v", err)
			}

			if !reflect.DeepEqual(filtersToPass, tt.expectedFilters) {
				t.Errorf("Filtros no saneados correctamente.\nEsperado: %v\nObtenido: %v", tt.expectedFilters, filtersToPass)
			}
		})
	}
}

func TestProductUseCase_GetProductByID(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockService := serviceMocks.NewMockProductService(ctrl)
	useCase := usecases.NewProductUseCase(mockService)
	ctx, _ := context.WithCancel(context.Background())

	tests := []struct {
		name        string
		id          uint
		userID      uint
		mockProduct *productEntities.Product
		mockIsFav   bool
		mockErr     error
		expectedErr error
		expectCall  bool
	}{
		{
			name:        "Error: ID es 0",
			id:          0,
			userID:      1,
			expectCall:  false,
			expectedErr: usecases.ErrInvalid,
		},
		{
			name:        "Error: Servicio devuelve error",
			id:          1,
			userID:      1,
			mockErr:     errors.New("db connection failed"),
			expectCall:  true,
			expectedErr: errors.New("db connection failed"),
		},
		{
			name:        "Success: Devuelve DTO correctamente",
			id:          1,
			userID:      1,
			mockProduct: &productEntities.Product{ID: 1, Name: "Libro Go", Price: 30.0},
			mockIsFav:   true,
			expectCall:  true,
			expectedErr: nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.expectCall {
				mockService.EXPECT().
					GetProductByIDWithFavorite(ctx, tt.id, tt.userID).
					Return(tt.mockProduct, tt.mockIsFav, tt.mockErr)
			}

			resp, err := useCase.GetProductByID(ctx, tt.id, tt.userID)

			if (err != nil && tt.expectedErr != nil && err.Error() != tt.expectedErr.Error()) ||
				(err != nil && tt.expectedErr == nil) ||
				(err == nil && tt.expectedErr != nil) {
				t.Errorf("GetProductByID() error = %v, expectedErr %v", err, tt.expectedErr)
			}

			if tt.expectedErr == nil && resp == nil {
				t.Errorf("GetProductByID() expected response, got nil")
			}

			// Verificación extra del mapeo a DTO
			if tt.expectedErr == nil && resp.Name != tt.mockProduct.Name {
				t.Errorf("GetProductByID() DTO name mismatch: got %v, want %v", resp.Name, tt.mockProduct.Name)
			}
		})
	}
}

func TestProductUseCase_FavoritesOperations(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockService := serviceMocks.NewMockProductService(ctrl)
	useCase := usecases.NewProductUseCase(mockService)
	ctx, _ := context.WithCancel(context.Background())

	tests := []struct {
		name        string
		userID      uint
		productID   uint
		expectCall  bool
		expectedErr error
		operation   string
	}{

		{name: "Add: Error UserID 0", userID: 0, productID: 1, operation: "add", expectedErr: usecases.ErrInvalid, expectCall: false},
		{name: "Add: Error ProductID 0", userID: 1, productID: 0, operation: "add", expectedErr: usecases.ErrInvalid, expectCall: false},
		{name: "Add: Success", userID: 1, productID: 1, operation: "add", expectedErr: nil, expectCall: true},

		{name: "Remove: Error UserID 0", userID: 0, productID: 1, operation: "remove", expectedErr: usecases.ErrInvalid, expectCall: false},
		{name: "Remove: Success", userID: 1, productID: 1, operation: "remove", expectedErr: nil, expectCall: true},

		{name: "Get: Error UserID 0", userID: 0, productID: 0, operation: "get", expectedErr: usecases.ErrInvalid, expectCall: false},
		{name: "Get: Success", userID: 1, productID: 0, operation: "get", expectedErr: nil, expectCall: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.expectCall {
				switch tt.operation {
				case "add":
					mockService.EXPECT().AddToFavorites(ctx, tt.userID, tt.productID).Return(nil)
				case "remove":
					mockService.EXPECT().RemoveFromFavorites(ctx, tt.userID, tt.productID).Return(nil)
				case "get":
					mockService.EXPECT().GetFavorites(ctx, tt.userID).Return([]productEntities.Product{}, nil)
				}
			}

			var err error
			switch tt.operation {
			case "add":
				err = useCase.AddToFavorites(ctx, tt.userID, tt.productID)
			case "remove":
				err = useCase.RemoveFromFavorites(ctx, tt.userID, tt.productID)
			case "get":
				_, err = useCase.GetFavorites(ctx, tt.userID)
			}

			if (err != nil && tt.expectedErr != nil && err.Error() != tt.expectedErr.Error()) ||
				(err != nil && tt.expectedErr == nil) ||
				(err == nil && tt.expectedErr != nil) {
				t.Errorf("Operation %s error = %v, expectedErr %v", tt.operation, err, tt.expectedErr)
			}
		})
	}
}
