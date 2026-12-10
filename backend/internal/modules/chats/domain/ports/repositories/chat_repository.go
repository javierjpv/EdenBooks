package repositories

import (
	"context"

	"github.com/javierjpv/edenBooks/internal/modules/chats/domain/entities"
)

type ChatRepository interface {
	CreateChat(ctx context.Context, chat *entities.Chat) (*entities.Chat, error)

	CreateChatWithUsers(ctx context.Context, chat *entities.Chat, userIDs []uint) (*entities.Chat, error)

	UpdateChat(ctx context.Context, chat *entities.Chat) error

	DeleteChat(ctx context.Context, id uint) error

	GetChatByID(ctx context.Context, id uint) (*entities.Chat, error)

	GetFilteredChats(ctx context.Context, filters map[string]string) ([]entities.Chat, error)
}
