package services

import (
	"context"

	"github.com/javierjpv/edenBooks/internal/modules/users/domain/entities"
)

//go:generate mockgen -source=user_service.go -destination=mocks/user_service_mock.go -package=mocks

type UserService interface {
	Register(ctx context.Context, user entities.User) error
	Login(ctx context.Context, email string, password string) (*entities.User, error)
	GetUserByID(ctx context.Context, id uint) (*entities.User, error)
	UpdateUser(ctx context.Context, u *entities.User) error
}
