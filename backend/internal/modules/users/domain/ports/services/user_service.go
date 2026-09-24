package services

import (
	"github.com/javierjpv/edenBooks/internal/modules/users/domain/entities"
)

//go:generate mockgen -source=user_service.go -destination=mocks/user_service_mock.go -package=mocks

type UserService interface {
	Register(user entities.User) error
	Login(email string, password string) (*entities.User, error)
	GetUserByID(id uint) (*entities.User, error)
	UpdateUser(u *entities.User) error
}
