package repositories

import (
	"context"
	"errors"
	"fmt"
	"strconv"

	"github.com/javierjpv/edenBooks/internal/modules/products/domain/entities"
	userEntities "github.com/javierjpv/edenBooks/internal/modules/users/domain/entities"
	"gorm.io/gorm"
)

type ProductRepository struct {
	db *gorm.DB
}

func NewProductRepository(db *gorm.DB) *ProductRepository {
	return &ProductRepository{db: db}
}

func (r *ProductRepository) CreateProduct(ctx context.Context, product *entities.Product) error {
	if err := r.db.WithContext(ctx).Create(product).Error; err != nil {
		return err
	}
	return nil

}
func (r *ProductRepository) UpdateProduct(ctx context.Context, p *entities.Product) error {
	result := r.db.WithContext(ctx).Model(&entities.Product{}).Where("id = ?", p.ID).Updates(p)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}

func (r *ProductRepository) DeleteProduct(ctx context.Context, id uint) error {
	result := r.db.WithContext(ctx).Delete(&entities.Product{}, id)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}
func (r *ProductRepository) GetProductByID(ctx context.Context, id uint) (*entities.Product, error) {
	var product entities.Product
	err := r.db.WithContext(ctx).First(&product, id).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("product with ID %d not found", id)
		}
		return nil, fmt.Errorf("error fetching product: %w", err)
	}
	return &product, nil
}
func (r *ProductRepository) GetProductByIDWithFavorite(ctx context.Context, id uint, userID uint) (*entities.Product, bool, error) {
	var product entities.Product
	err := r.db.WithContext(ctx).First(&product, id).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, false, fmt.Errorf("product with ID %d not found", id)
		}
		return nil, false, fmt.Errorf("error fetching product: %w", err)
	}

	// Verificar si el producto está en la lista de favoritos del usuario
	var count int64
	err = r.db.WithContext(ctx).Table("user_favourites").
		Where("user_id = ? AND product_id = ?", userID, id).
		Count(&count).Error
	if err != nil {
		return nil, false, fmt.Errorf("error checking favorite status: %w", err)
	}

	// Retornar el producto con el estado de favorito
	return &product, count > 0, nil
	// IsFavorite: count > 0, // Si count > 0, es favorito

}
func (r *ProductRepository) AddToFavorites(ctx context.Context, userID uint, productID uint) error {
	product := &entities.Product{}

	if err := r.db.WithContext(ctx).First(product, productID).Error; err != nil {
		fmt.Println("Error: Producto con ID", productID, "no encontrado en la BD")
		return fmt.Errorf("product with ID %d not found", productID)
	}
	// Agregar a favoritos
	if err := r.db.WithContext(ctx).Model(product).Association("FavoritedBy").Append(&userEntities.User{ID: userID}); err != nil {
		fmt.Println("Error al agregar a favoritos:", err)
		return err
	}

	return nil
}
func (r *ProductRepository) GetFavorites(ctx context.Context, userID uint) ([]entities.Product, error) {
	var products []entities.Product

	// Realizamos el JOIN
	err := r.db.WithContext(ctx).
		Joins("JOIN user_favourites uf ON uf.product_id = products.id").
		Where("uf.user_id = ?", userID).
		Find(&products).Error

	if err != nil {
		fmt.Println("Error al obtener los productos favoritos:", err)
		return nil, err
	}

	return products, nil
}

func (r *ProductRepository) RemoveFromFavorites(ctx context.Context, userID uint, productID uint) error {
	product := &entities.Product{}

	if err := r.db.WithContext(ctx).First(product, productID).Error; err != nil {
		fmt.Println("product not found")
		return fmt.Errorf("product with ID %d not found", productID)
	}
	// Verificar si el usuario tiene este producto en favoritos
	var count int64
	if err := r.db.WithContext(ctx).Table("user_favourites").Where("user_id = ? AND product_id = ?", userID, productID).Count(&count).Error; err != nil {
		fmt.Println("error buscando si esta en favoritos")
		return err
	}

	// Si no existe la relación, no intentamos borrar
	if count == 0 {
		fmt.Println("user does not have product in favorites")
		return fmt.Errorf("user with ID %d does not have product with ID %d in favorites", userID, productID)
	}

	if err := r.db.WithContext(ctx).Model(product).Association("FavoritedBy").Delete(&userEntities.User{ID: userID}); err != nil {
		return err
	}

	return nil
}
func (r *ProductRepository) GetFilteredProducts(ctx context.Context, filters map[string]string) ([]entities.Product, error) {
	var products []entities.Product
	query := r.db.WithContext(ctx)

	for key, value := range filters {
		switch key {
		case "name":
			query = query.Where("name ILIKE ?", "%"+value+"%")
		case "description":
			query = query.Where("description ILIKE ?", "%"+value+"%")
		case "min_price":
			query = query.Where("price >= ?", value)
		case "max_price":
			query = query.Where("price <= ?", value)
		case "category_id":
			query = query.Where("category_id = ?", value)
		case "user_id":
			query = query.Where("user_id = ?", value)
		case "order_id":
			query = query.Where("order_id = ?", value)
		}
	}

	// Aplicar ordenamiento si está presente
	if sortBy, exists := filters["sort_by"]; exists {
		order := filters["order"]
		query = query.Order(sortBy + " " + order)
	}

	// Aplicar paginación si está presente
	limitInt := 50 // Límite por defecto
	if limit, exists := filters["limit"]; exists {
		parsedLimit, err := strconv.Atoi(limit)
		if err == nil {
			limitInt = parsedLimit
		}
	}
	query = query.Limit(limitInt)

	if page, exists := filters["page"]; exists {
		pageInt, err := strconv.Atoi(page)
		if err == nil {
			query = query.Offset((pageInt - 1) * limitInt)
		}
	}

	// Ejecutar la consulta
	if err := query.Find(&products).Error; err != nil {
		return nil, err
	}

	return products, nil
}

// Función para obtener los productos y marcar si están en favoritosGetProductsWithFavorites
func (r *ProductRepository) GetProductsWithFavorites(ctx context.Context, userID uint, filters map[string]string) ([]entities.Product, []bool, error) {
	var products []entities.Product
	var favoriteProductIDs []uint

	query := r.db.WithContext(ctx).Model(&entities.Product{})

	// Aplicar filtros
	for key, value := range filters {
		switch key {
		case "name":
			query = query.Where("name ILIKE ?", "%"+value+"%")
		case "description":
			query = query.Where("description ILIKE ?", "%"+value+"%")
		case "min_price":
			query = query.Where("price >= ?", value)
		case "max_price":
			query = query.Where("price <= ?", value)
		case "category_id":
			query = query.Where("category_id = ?", value)
		case "exclude_user":
			query = query.Where("user_id != ?", value)
		case "user_id":
			query = query.Where("user_id = ?", value)
		case "order_id":
			query = query.Where("order_id = ?", value)
		}
	}

	// Ordenamiento
	if sortBy, exists := filters["sort_by"]; exists {
		order := "asc"
		if val, ok := filters["order"]; ok && (val == "asc" || val == "desc") {
			order = val
		}
		query = query.Order(sortBy + " " + order)
	}

	// Paginación
	limitInt := 20
	if page, exists := filters["page"]; exists {
		if pageInt, err := strconv.Atoi(page); err == nil && pageInt > 0 {
			query = query.Offset((pageInt - 1) * limitInt).Limit(limitInt)
		} else {
			query = query.Limit(limitInt)
		}
	} else {
		query = query.Limit(limitInt)
	}

	if err := query.Find(&products).Error; err != nil {
		return nil, nil, err
	}

	if len(products) == 0 {
		return []entities.Product{}, []bool{}, nil
	}

	// Obtener los IDs de los favoritos del usuario
	if err := r.db.WithContext(ctx).Table("user_favourites").
		Where("user_id = ?", userID).
		Pluck("product_id", &favoriteProductIDs).Error; err != nil {
		return nil, nil, err
	}

	// Crear slice de booleanos alineado con la lista de productos
	favFlags := make([]bool, len(products))
	for i, product := range products {
		favFlags[i] = contains(favoriteProductIDs, product.ID)
	}

	return products, favFlags, nil
}

// Helper para verificar si un ID está en la lista de favoritos
func contains(slice []uint, item uint) bool {
	for _, v := range slice {
		if v == item {
			return true
		}
	}
	return false
}
