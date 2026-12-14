package repositories_test

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/javierjpv/edenBooks/internal/modules/orders/adapters/repositories"
	"github.com/javierjpv/edenBooks/internal/modules/orders/domain/entities"
	tcpostgres "github.com/testcontainers/testcontainers-go/modules/postgres"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/wait"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func setupOrderTestDB(t *testing.T) *gorm.DB {
	t.Helper()
	ctx := context.Background()

	postgresContainer, err := tcpostgres.Run(ctx,
		"postgres:15-alpine",
		tcpostgres.WithDatabase("testdb"),
		tcpostgres.WithUsername("testuser"),
		tcpostgres.WithPassword("testpass"),
		testcontainers.WithWaitStrategy(
			wait.ForLog("database system is ready to accept connections").
				WithOccurrence(2).
				WithStartupTimeout(15*time.Second),
		),
	)
	if err != nil {
		t.Fatalf("No se pudo iniciar Postgres: %v", err)
	}

	t.Cleanup(func() {
		if err := postgresContainer.Terminate(ctx); err != nil {
			t.Fatalf("No se pudo terminar el contenedor: %v", err)
		}
	})

	connStr, err := postgresContainer.ConnectionString(ctx, "sslmode=disable")
	if err != nil {
		t.Fatalf("No se pudo obtener la cadena de conexión: %v", err)
	}

	db, err := gorm.Open(postgres.Open(connStr), &gorm.Config{})
	if err != nil {
		t.Fatalf("No se pudo conectar a la BD de test: %v", err)
	}

	if err := db.AutoMigrate(&entities.Order{}); err != nil {
		t.Fatalf("No se pudo migrar la BD de test: %v", err)
	}

	return db
}

func TestOrderRepository_CRUD(t *testing.T) {
	db := setupOrderTestDB(t)
	repo := repositories.NewOrderRepository(db)
    ctx:=context.Background()
	t.Run("Create y GetOrderByID: Success", func(t *testing.T) {
		order := &entities.Order{State: "pending", UserID: 1, AddressID: 10, CarrierID: 2, TransactionID: 5}
		
		id, err := repo.CreateOrder(ctx, order)
		if err != nil {
			t.Fatalf("CreateOrder falló: %v", err)
		}
		if id == 0 {
			t.Errorf("Se esperaba ID > 0, obtenido: %d", id)
		}

		found, err := repo.GetOrderByID(ctx, id)
		if err != nil {
			t.Fatalf("GetOrderByID falló: %v", err)
		}
		if found.State != "pending" || found.UserID != 1 {
			t.Errorf("Datos no coinciden. Obtenido: %+v", found)
		}
	})

	t.Run("Update: Success y Not Found", func(t *testing.T) {
		order := &entities.Order{State: "pending", UserID: 1, AddressID: 10, CarrierID: 2, TransactionID: 5}
		repo.CreateOrder(ctx, order)

		order.State = "shipped"
		err := repo.UpdateOrder(ctx, order)
		if err != nil {
			t.Fatalf("UpdateOrder falló: %v", err)
		}

		updated, _ := repo.GetOrderByID(ctx, order.ID)
		if updated.State != "shipped" {
			t.Errorf("Update no persistió. Estado: %s", updated.State)
		}

		order.ID = 9999
		err = repo.UpdateOrder(ctx, order)
		if err == nil || !errors.Is(err, gorm.ErrRecordNotFound) { 
			t.Errorf("Se esperaba gorm.ErrRecordNotFound, se obtuvo: %v", err)
		}
	})

	t.Run("Delete: Success y Not Found", func(t *testing.T) {
		order := &entities.Order{State: "pending", UserID: 1, AddressID: 10, CarrierID: 2, TransactionID: 5}
		repo.CreateOrder(ctx, order)

		err := repo.DeleteOrder(ctx, order.ID)
		if err != nil {
			t.Fatalf("DeleteOrder falló: %v", err)
		}

		_, err = repo.GetOrderByID(ctx, order.ID)
		if err == nil || !strings.Contains(err.Error(), "not found") {
			t.Errorf("Se esperaba error 'not found' tras borrar, se obtuvo: %v", err)
		}
	})
}


func TestOrderRepository_GetFilteredOrders(t *testing.T) {
	db := setupOrderTestDB(t)
	repo := repositories.NewOrderRepository(db)
    ctx:=context.Background()

	repo.CreateOrder(ctx, &entities.Order{State: "pending", UserID: 1, CarrierID: 1})
	repo.CreateOrder(ctx, &entities.Order{State: "shipped", UserID: 2, CarrierID: 1})
	repo.CreateOrder(ctx, &entities.Order{State: "pending", UserID: 1, CarrierID: 2})
    
	tests := []struct {
		name           string
		filters        map[string]string
		expectedLength int
	}{
		{"Filtro por estado 'pending'", map[string]string{"state": "pending"}, 2},
		{"Filtro por user_id '1'", map[string]string{"user_id": "1"}, 2},
		{"Filtro por carrier_id '2'", map[string]string{"carrier_id": "2"}, 1},
		{"Sin filtros", map[string]string{}, 3},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			orders, err := repo.GetFilteredOrders(ctx, tt.filters)
			if err != nil {
				t.Fatalf("error inesperado: %v", err)
			}
			if len(*orders) != tt.expectedLength {
				t.Errorf("se esperaban %d órdenes, se obtuvieron %d", tt.expectedLength, len(*orders))
			}
		})
	}
}