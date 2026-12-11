package services

import (
	"context"
	"errors"

	"github.com/javierjpv/edenBooks/internal/modules/users/domain/entities"
	"github.com/javierjpv/edenBooks/internal/modules/users/domain/ports/repositories"
	"golang.org/x/crypto/bcrypt"
)

type UserService struct {
	userRepo repositories.UserRepository
}

func NewUserService(userRepo repositories.UserRepository) *UserService {
	return &UserService{userRepo: userRepo}
}
func (s *UserService) Register(ctx context.Context, u entities.User) error {
	user := entities.NewUser(u.Email, u.Password)
	err := s.userRepo.CreateUser(ctx, user)
	if err != nil {
		return errors.New("usuario no creado")
	}
	return nil
}
func (s *UserService) Login(ctx context.Context, email string, password string) (*entities.User, error) {
	user, err := s.userRepo.FindByEmail(ctx, email)
	if err != nil {
		return nil, errors.New("usuario no encontrado")
	}
	err = bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password))
	if err != nil {
		return nil, errors.New("contraseña incorrecta")
	}

	return user, nil

}
func (s *UserService) GetUserByID(ctx context.Context, id uint) (*entities.User, error) {
	return s.userRepo.GetUserByID(ctx, id)
}
func (s *UserService) UpdateUser(ctx context.Context, u *entities.User) error {
	return s.userRepo.UpdateUser(ctx, u)
}
