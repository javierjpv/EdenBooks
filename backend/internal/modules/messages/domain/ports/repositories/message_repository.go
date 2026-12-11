package repositories

import (
	"context"

	"github.com/javierjpv/edenBooks/internal/modules/messages/domain/entities"
)

type MessageRepository interface{
	CreateMessage(ctx context.Context, message *entities.Message)(*entities.Message,error)

	UpdateMessage(ctx context.Context, message *entities.Message)error

	DeleteMessage(ctx context.Context, id uint)error

	GetMessageByID(ctx context.Context, id uint)(*entities.Message,error)
	
	GetFilteredMessages(ctx context.Context, filters map[string]string) ([]entities.Message, error) 
}