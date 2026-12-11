package usecases

import (
	"context"
	"fmt"

	"github.com/javierjpv/edenBooks/internal/modules/users/application/dto"
	"github.com/javierjpv/edenBooks/internal/modules/users/domain/entities"
	"github.com/javierjpv/edenBooks/internal/modules/users/domain/ports/services"
)

var (
	ErrMissingFields = fmt.Errorf("all fields are required")
	ErrInvalid       = fmt.Errorf("invalid")
)

type UserUseCase struct {
	service services.UserService
}

func NewUserUseCase(service services.UserService) *UserUseCase {
	return &UserUseCase{service: service}
}

func (u *UserUseCase) Register(ctx context.Context, user dto.UserRequest) error {

	if user.Email == "" || user.Password == "" {
		return ErrMissingFields
	}
	userEntity := entities.NewUser(user.Email, user.Password)
	return u.service.Register(ctx, *userEntity)
}

func (u *UserUseCase) Login(ctx context.Context, email string, password string) (*dto.UserResponse, error) {

	if email == "" || password == "" {
		return nil, ErrInvalid
	}

	user, err := u.service.Login(ctx, email, password)
	if err != nil {
		return nil, err
	}
	userResponse := dto.UserResponse{ID: user.ID, Email: user.Email, Name: user.Name, Tel: user.Tel, ImageURL: user.ImageURL}
	return &userResponse, nil

}
func (u *UserUseCase) GetUserByID(ctx context.Context, id uint) (*dto.UserResponse, error) {
	if id == 0 {
		return nil, ErrInvalid
	}

	user, err := u.service.GetUserByID(ctx, id)
	if err != nil {
		return nil, err
	}
	userResponse := dto.UserResponse{ID: user.ID, Email: user.Email, Name: user.Name, Tel: user.Tel, ImageURL: user.ImageURL}
	return &userResponse, nil
}

func (u *UserUseCase) UpdateUser(ctx context.Context, id uint, user dto.UserRequest) error {
	userEntity := entities.NewUser(user.Email, user.Password)
	userEntity.ID=id
	return u.service.UpdateUser(ctx, userEntity)
}
