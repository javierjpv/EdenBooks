package repositories_test

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/javierjpv/edenBooks/internal/modules/products/adapters/repositories"
	productEntities "github.com/javierjpv/edenBooks/internal/modules/products/domain/entities"
	userEntities "github.com/javierjpv/edenBooks/internal/modules/users/domain/entities"

	"github.com/testcontainers/testcontainers-go"
	tcpostgres "github.com/testcontainers/testcontainers-go/modules/postgres"
	"github.com/testcontainers/testcontainers-go/wait"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)


func setupTestDB(t *testing.T) *gorm.DB {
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

	err = db.AutoMigrate(&productEntities.Product{}, &userEntities.User{})
	if err != nil {
		t.Fatalf("No se pudo migrar la BD de test: %v", err)
	}

	return db
}


func TestProductRepository_CRUD(t *testing.T) {
	db := setupTestDB(t)
	repo := repositories.NewProductRepository(db)
    ctx := context.Background()
	t.Run("Create y GetByID: Success", func(t *testing.T) {
		product := &productEntities.Product{Name: "Clean Code", Price: 40.0}

		err := repo.CreateProduct(ctx, product)
		if err != nil {
			t.Fatalf("CreateProduct falló: %v", err)
		}
		if product.ID == 0 {
			t.Errorf("Se esperaba ID > 0, obtenido: %d", product.ID)
		}

		found, err := repo.GetProductByID(ctx, product.ID)
		if err != nil {
			t.Fatalf("GetProductByID falló: %v", err)
		}
		if found.Name != "Clean Code" || found.Price != 40.0 {
			t.Errorf("Datos no coinciden. Esperado: Clean Code/40, Obtenido: %s/%.2f", found.Name, found.Price)
		}
	})

	t.Run("Update: Success y Not Found", func(t *testing.T) {
		product := &productEntities.Product{Name: "Libro Viejo", Price: 10.0}
		repo.CreateProduct(ctx, product)

		product.Name = "Libro Nuevo"
		product.Price = 25.0
		err := repo.UpdateProduct(ctx, product)
		if err != nil {
			t.Fatalf("UpdateProduct falló: %v", err)
		}

		updated, _ := repo.GetProductByID(ctx, product.ID)
		if updated.Name != "Libro Nuevo" {
			t.Errorf("Update no persistió. Nombre: %s", updated.Name)
		}

		fakeProduct := &productEntities.Product{ID: 9999, Name: "Fake"}
		err = repo.UpdateProduct(ctx, fakeProduct)
		if err == nil || !errors.Is(err, gorm.ErrRecordNotFound) {
			t.Errorf("Se esperaba gorm.ErrRecordNotFound, se obtuvo: %v", err)
		}
	})

	t.Run("Delete: Success y Not Found", func(t *testing.T) {
		product := &productEntities.Product{Name: "Para Borrar", Price: 5.0}
		repo.CreateProduct(ctx, product)

		err := repo.DeleteProduct(ctx, product.ID)
		if err != nil {
			t.Fatalf("DeleteProduct falló: %v", err)
		}

		_, err = repo.GetProductByID(ctx, product.ID)
		if err == nil || !strings.Contains(err.Error(), "not found") {
			t.Errorf("Se esperaba error 'not found' tras borrar, se obtuvo: %v", err)
		}

		err = repo.DeleteProduct(ctx, 9999)
		if err == nil || !errors.Is(err, gorm.ErrRecordNotFound) {
			t.Errorf("Se esperaba gorm.ErrRecordNotFound, se obtuvo: %v", err)
		}
	})
}


func TestProductRepository_Favorites(t *testing.T) {
	db := setupTestDB(t)
	repo := repositories.NewProductRepository(db)
	userID := uint(1)
	ctx:=context.Background()

	t.Run("Add, Check y Remove Favorites: Flujo completo", func(t *testing.T) {
		product := &productEntities.Product{Name: "Libro Favorito", Price: 30.0}
		repo.CreateProduct(ctx, product)

		_, isFav, err := repo.GetProductByIDWithFavorite(ctx, product.ID, userID)
		if err != nil {
			t.Fatalf("GetProductByIDWithFavorite falló: %v", err)
		}
		if isFav {
			t.Errorf("Se esperaba isFav=false al inicio, se obtuvo true")
		}

		err = repo.AddToFavorites(ctx, userID, product.ID)
		if err != nil {
			t.Fatalf("AddToFavorites falló: %v", err)
		}

		_, isFav, err = repo.GetProductByIDWithFavorite(ctx, product.ID, userID)
		if err != nil {
			t.Fatalf("GetProductByIDWithFavorite falló: %v", err)
		}
		if !isFav {
			t.Errorf("Se esperaba isFav=true tras añadir, se obtuvo false")
		}

		favs, err := repo.GetFavorites(ctx, userID)
		if err != nil {
			t.Fatalf("GetFavorites falló: %v", err)
		}
		if len(favs) != 1 || favs[0].ID != product.ID {
			t.Errorf("Se esperaba 1 favorito con ID %d, se obtuvo: %v", product.ID, favs)
		}

		err = repo.RemoveFromFavorites(ctx, userID, product.ID)
		if err != nil {
			t.Fatalf("RemoveFromFavorites falló: %v", err)
		}

		favs, err = repo.GetFavorites(ctx, userID)
		if err != nil {
			t.Fatalf("GetFavorites falló: %v", err)
		}
		if len(favs) != 0 {
			t.Errorf("Se esperaba 0 favoritos tras eliminar, se obtuvo: %d", len(favs))
		}
	})

	t.Run("Error: Añadir a favoritos un producto que no existe", func(t *testing.T) {
		err := repo.AddToFavorites(ctx, userID, 9999)
		if err == nil || !strings.Contains(err.Error(), "not found") {
			t.Errorf("Se esperaba error 'not found', se obtuvo: %v", err)
		}
	})
}


func TestProductRepository_GetFilteredProducts(t *testing.T) {
	db := setupTestDB(t)
	repo := repositories.NewProductRepository(db)
    ctx:=context.Background()
	repo.CreateProduct(ctx, &productEntities.Product{Name: "Go Básico", Price: 10.0, CategoryID: 1})
	repo.CreateProduct(ctx, &productEntities.Product{Name: "Go Avanzado", Price: 50.0, CategoryID: 1})
	repo.CreateProduct(ctx, &productEntities.Product{Name: "Java Básico", Price: 15.0, CategoryID: 2})


	tests := []struct {
		name           string
		filters        map[string]string
		expectedLength int
	}{
		{"Filtro por nombre 'Go' (ILIKE)", map[string]string{"name": "Go"}, 2},
		{"Filtro por precio mínimo 20", map[string]string{"min_price": "20"}, 1},
		{"Filtro por precio máximo 15", map[string]string{"max_price": "15"}, 2},
		{"Filtro por categoría 2", map[string]string{"category_id": "2"}, 1},
		{"Sin filtros (trae todos)", map[string]string{}, 3},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			products, err := repo.GetFilteredProducts(ctx, tt.filters)

			if err != nil {
				t.Fatalf("error inesperado: %v", err)
			}
			if len(products) != tt.expectedLength {
				t.Errorf("se esperaban %d productos, se obtuvieron %d. Productos: %v", tt.expectedLength, len(products), products)
			}
		})
	}
}

func TestProductRepository_GetProductsWithFavorites(t *testing.T) {
	db := setupTestDB(t)
	repo := repositories.NewProductRepository(db)
	userID := uint(1)
    ctx:=context.Background()
	p1 := &productEntities.Product{Name: "Libro A", Price: 10.0}
	p2 := &productEntities.Product{Name: "Libro B", Price: 20.0}
	repo.CreateProduct(ctx, p1)
	repo.CreateProduct(ctx, p2)

	repo.AddToFavorites(ctx, userID, p1.ID)

	t.Run("Success: Devuelve productos y slice de booleanos alineado", func(t *testing.T) {
		products, favFlags, err := repo.GetProductsWithFavorites(ctx, userID, map[string]string{})

		if err != nil {
			t.Fatalf("error inesperado: %v", err)
		}
		if len(products) != 2 {
			t.Fatalf("se esperaban 2 productos, se obtuvieron %d", len(products))
		}
		if len(favFlags) != 2 {
			t.Fatalf("se esperaban 2 flags, se obtuvieron %d", len(favFlags))
		}

		for i, p := range products {
			if p.ID == p1.ID && !favFlags[i] {
				t.Errorf("El producto %d debería ser favorito (true), pero el flag es false", p.ID)
			}
			if p.ID == p2.ID && favFlags[i] {
				t.Errorf("El producto %d NO debería ser favorito (false), pero el flag es true", p.ID)
			}
		}
	})
}
