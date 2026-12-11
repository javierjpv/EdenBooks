package services

import (
	"context"

	"github.com/javierjpv/edenBooks/internal/modules/messages/domain/entities"
	"github.com/javierjpv/edenBooks/internal/modules/messages/domain/ports/repositories"
)

type MessageService struct {
	repo repositories.MessageRepository
}

func NewMessageService(repo repositories.MessageRepository) *MessageService {
	return &MessageService{repo: repo}
}

func (s *MessageService) CreateMessage(ctx context.Context, message *entities.Message) (*entities.Message, error) {
	return s.repo.CreateMessage(ctx, message)
}

func (s *MessageService) UpdateMessage(ctx context.Context, m *entities.Message) error {
	return s.repo.UpdateMessage(ctx, m)
}

func (s *MessageService) DeleteMessage(ctx context.Context, id uint) error {
	return s.repo.DeleteMessage(ctx, id)
}

func (s *MessageService) GetMessageByID(ctx context.Context, id uint) (*entities.Message, error) {
	return s.repo.GetMessageByID(ctx, id)
}

func (s *MessageService) GetFilteredMessages(ctx context.Context, filters map[string]string) ([]entities.Message, error) {
	return s.repo.GetFilteredMessages(ctx, filters)
}
