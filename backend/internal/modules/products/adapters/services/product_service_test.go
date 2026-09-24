package services_test

import (
	"errors"
	"github.com/javierjpv/edenBooks/internal/modules/products/adapters/services"
	"github.com/javierjpv/edenBooks/internal/modules/products/domain/entities"
	repoMocks "github.com/javierjpv/edenBooks/internal/modules/products/domain/ports/repositories/mocks"
	eventMocks "github.com/javierjpv/edenBooks/internal/shared/domain/services/mocks"
	"go.uber.org/mock/gomock"
	"testing"
)

func TestProductService_AddToFavorites(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockRepo := repoMocks.NewMockProductRepository(ctrl)
	mockEventBus := eventMocks.NewMockEventBus(ctrl)
	svc := services.NewProductService(mockRepo, mockEventBus)

	t.Run("Success: El producto existe y se añade a favoritos", func(t *testing.T) {
		userID := uint(1)
		productID := uint(10)
		mockProduct := &entities.Product{ID: productID, Name: "Libro de Go"}

		mockRepo.EXPECT().
			GetProductByID(productID).
			Return(mockProduct, nil)

		mockRepo.EXPECT().
			AddToFavorites(userID, productID).
			Return(nil)

		err := svc.AddToFavorites(userID, productID)

		if err != nil {
			t.Errorf("se esperaba ningún error, pero se obtuvo: %v", err)
		}
	})

	t.Run("Error: El producto no existe, NO se debe intentar añadir a favoritos", func(t *testing.T) {
		userID := uint(1)
		productID := uint(99)
		expectedErr := errors.New("product with ID 99 not found")

		mockRepo.EXPECT().
			GetProductByID(productID).
			Return(nil, expectedErr)

		err := svc.AddToFavorites(userID, productID)

		if !errors.Is(err, expectedErr) {
			t.Errorf("se esperaba el error %v, pero se obtuvo: %v", expectedErr, err)
		}
	})
}
