package handlers

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"github.com/javierjpv/edenBooks/internal/modules/products/application/dto"
	usecases "github.com/javierjpv/edenBooks/internal/modules/products/domain/ports/usecases"
	"github.com/javierjpv/edenBooks/internal/shared/auth"
	"github.com/labstack/echo/v4"
)

type ProductHandler struct {
	useCase usecases.ProductUseCase
}

func NewProductHandler(useCase usecases.ProductUseCase) *ProductHandler {
	return &ProductHandler{useCase: useCase}
}

func (h *ProductHandler) CreateProduct(c echo.Context) error {
	ctx:=c.Request().Context()
	var product dto.ProductRequest

	if err := c.Bind(&product); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "error al recoger los datos"})
	}

	if err := h.useCase.CreateProduct(ctx, product); err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "Error al crear el producto"})
	}
	return c.JSON(http.StatusCreated, map[string]string{"message": "producto creado correctamente"})
}

func (h *ProductHandler) UpdateProduct(c echo.Context) error {
	ctx:=c.Request().Context()
	var product dto.ProductRequest
	productID := c.Param("id")
	id, err := strconv.Atoi(productID)
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "ID inválido"})
	}
	if err := c.Bind(&product); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "error al recoger los datos"})
	}

	if err := h.useCase.UpdateProduct(ctx, uint(id), product); err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "Error al actualizar el producto"})
	}
	return c.JSON(http.StatusOK, map[string]string{"message": "producto actualizado correctamente"})
	// return c.NoContent(http.StatusNoContent) convencion rest, aunque si quieres enviar un mensaje esta bien

}

func (h *ProductHandler) DeleteProduct(c echo.Context) error {
	ctx:=c.Request().Context()
	productID := c.Param("id")
	id, err := strconv.Atoi(productID)
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "ID inválido"})
	}

	if err := h.useCase.DeleteProduct(ctx, uint(id)); err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "Error al borrar el producto"})
	}
	return c.JSON(http.StatusOK, map[string]string{"message": "producto borrado correctamente"})
	// return c.NoContent(http.StatusNoContent) convencion rest, aunque si quieres enviar un mensaje esta bien
}

func (h *ProductHandler) GetProductByID(c echo.Context) error {
	ctx:=c.Request().Context()
	authHeader := c.Request().Header.Get("Authorization")
	if authHeader == "" {
		return c.JSON(http.StatusUnauthorized, map[string]string{"error": "Token no proporcionado"})
	}
	tokenString := strings.TrimPrefix(authHeader, "Bearer ")
	userID, err := auth.ExtractUserIDFromToken(tokenString)
	if err != nil {
		return c.JSON(http.StatusUnauthorized, map[string]string{"error": "Token inválido: " + err.Error()})
	}

	fmt.Println("user_id", userID)

	productID := c.Param("id")
	id, err := strconv.Atoi(productID)
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "ID inválido"})
	}
	product, err := h.useCase.GetProductByID(ctx, uint(id), userID)
	if err != nil {
		return c.JSON(http.StatusNotFound, map[string]string{"error": "Error al obtener el producto"})
	}
	return c.JSON(http.StatusOK, product)
}
func (h *ProductHandler) AddToFavorites(c echo.Context) error {
	ctx:=c.Request().Context()
	authHeader := c.Request().Header.Get("Authorization")
	if authHeader == "" {
		return c.JSON(http.StatusUnauthorized, map[string]string{"error": "Token no proporcionado"})
	}
	tokenString := strings.TrimPrefix(authHeader, "Bearer ")
	userID, err := auth.ExtractUserIDFromToken(tokenString)
	if err != nil {
		return c.JSON(http.StatusUnauthorized, map[string]string{"error": "Token inválido: " + err.Error()})
	}

	fmt.Println("user_id", userID)
	productID := c.Param("id")
	proID, err := strconv.Atoi(productID)
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "ID inválido"})
	}
	err = h.useCase.AddToFavorites(ctx, userID, uint(proID))
	if err != nil {
		return c.JSON(http.StatusNotFound, map[string]string{"error": "Error al añadir a favoritos el producto"})
	}
	return c.JSON(http.StatusOK, map[string]string{"message": "Añadido a favoritos"})
}
func (h *ProductHandler) RemoveFromFavorites(c echo.Context) error {
	ctx:=c.Request().Context()
	authHeader := c.Request().Header.Get("Authorization")
	if authHeader == "" {
		return c.JSON(http.StatusUnauthorized, map[string]string{"error": "Token no proporcionado"})
	}
	tokenString := strings.TrimPrefix(authHeader, "Bearer ")
	userID, err := auth.ExtractUserIDFromToken(tokenString)
	if err != nil {
		return c.JSON(http.StatusUnauthorized, map[string]string{"error": "Token inválido: " + err.Error()})
	}

	fmt.Println("user_id", userID)
	productID := c.Param("id")
	proID, err := strconv.Atoi(productID)
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "ID inválido"})
	}
	err = h.useCase.RemoveFromFavorites(ctx, userID, uint(proID))
	if err != nil {
		return c.JSON(http.StatusNotFound, map[string]string{"error": "Error al eliminar de favoritos"})
	}
	return c.JSON(http.StatusOK, map[string]string{"message": "eliminado a favoritos"})
}

func (h *ProductHandler) GetFavorites(c echo.Context) error {
	ctx:=c.Request().Context()
	authHeader := c.Request().Header.Get("Authorization")
	if authHeader == "" {
		return c.JSON(http.StatusUnauthorized, map[string]string{"error": "Token no proporcionado"})
	}
	tokenString := strings.TrimPrefix(authHeader, "Bearer ")
	userID, err := auth.ExtractUserIDFromToken(tokenString)
	if err != nil {
		return c.JSON(http.StatusUnauthorized, map[string]string{"error": "Token inválido: " + err.Error()})
	}

	fmt.Println("user_id", userID)

	products, err := h.useCase.GetFavorites(ctx, userID)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	return c.JSON(http.StatusOK, products)

}

// func (h *ProductHandler) GetFilteredProducts(c echo.Context) error {
// 	// Extraer todos los filtros dinámicos de la URL
// 	filters := make(map[string]string)
// 	for key, values := range c.QueryParams() {
// 		if len(values) > 0 {
// 			filters[key] = values[0]
// 		}
// 	}

//		products, err := h.useCase.GetFilteredProducts(filters)
//		if err != nil {
//			return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
//		}
//		fmt.Println("products get filtered");
//		return c.JSON(http.StatusOK, products)
//	}
func (h *ProductHandler) GetProductsWithFavorites(c echo.Context) error {
	ctx:=c.Request().Context()
	authHeader := c.Request().Header.Get("Authorization")
	if authHeader == "" {
		return c.JSON(http.StatusUnauthorized, map[string]string{"error": "Token no proporcionado"})
	}
	tokenString := strings.TrimPrefix(authHeader, "Bearer ")
	userID, err := auth.ExtractUserIDFromToken(tokenString)
	if err != nil {
		return c.JSON(http.StatusUnauthorized, map[string]string{"error": "Token inválido: " + err.Error()})
	}

	fmt.Println("user_id", userID)
	// Extraer todos los filtros dinámicos de la URL
	filters := make(map[string]string)
	for key, values := range c.QueryParams() {
		if len(values) > 0 {
			filters[key] = values[0]
		}
	}

	products, err := h.useCase.GetProductsWithFavorites(ctx, userID, filters)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}
	fmt.Println("products GetProductsWithFavorites")
	return c.JSON(http.StatusOK, products)
}
