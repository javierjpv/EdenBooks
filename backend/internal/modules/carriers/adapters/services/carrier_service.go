package services

import (
	"context"
	"github.com/javierjpv/edenBooks/internal/modules/carriers/domain/entities"
	"github.com/javierjpv/edenBooks/internal/modules/carriers/domain/ports/repositories"
)

type CarrierService struct {
	repo repositories.CarrierRepository //Como se epuede observar se importa la interfaz   //Mas adelante al constructor le pasaras un objeto de tipo CarrierRepository
	//Las ventajas de usar una interfaz son desacoplamiento, mejor mocking,testing, inversion de dependencias,flexibilidad
}

func NewCarrierService(repo repositories.CarrierRepository) *CarrierService { //Al declarar el argumento como interfaz el metodo sera capaz de aceptar cualquier struct que contenga los metodos con sus correspondiente comportamiento
	return &CarrierService{repo: repo}
}

func (s *CarrierService) CreateCarrier(ctx context.Context, c *entities.Carrier) error {
	return s.repo.CreateCarrier(ctx,c) //no hace falta & ya que el metodo NewAdrees ya devuelve un puntero

}

func (s *CarrierService) UpdateCarrier(ctx context.Context, c *entities.Carrier) error {
	return s.repo.UpdateCarrier(ctx,c)

}

func (s *CarrierService) DeleteCarrier(ctx context.Context, id uint) error {
	return s.repo.DeleteCarrier(ctx,id)
}

func (s *CarrierService) GetCarrierByID(ctx context.Context, id uint) (*entities.Carrier, error) {
	return s.repo.GetCarrierByID(ctx,id)

}

func (s *CarrierService) GetFilteredCarrieres(ctx context.Context, filters map[string]string) ([]entities.Carrier, error) {
	return s.repo.GetFilteredCarrieres(ctx,filters)
}

// type Repository[T any] interface {
//     Create(entity *T) error
//     Update(entity *T) error
//     Delete(id uint) error
//     GetByID(id uint) (*T, error)
// }
