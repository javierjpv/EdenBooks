package repositories

import (
	"github.com/javierjpv/edenBooks/internal/modules/users/domain/entities"
)

//go:generate mockgen -source=user_repository.go -destination=mocks/user_repository_mock.go -package=mocks

type UserRepository interface{

	CreateUser(user *entities.User)error
	FindByEmail(email string)(*entities.User,error)
	GetUserByID(id uint)(*entities.User,error)
	UpdateUser(user *entities.User)error

}