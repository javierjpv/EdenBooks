package services

import (
	"context"

	"github.com/javierjpv/edenBooks/internal/modules/chats/domain/entities"
	"github.com/javierjpv/edenBooks/internal/modules/chats/domain/ports/repositories"
)

type ChatService struct {
	repo repositories.ChatRepository
}

func NewChatService(repo repositories.ChatRepository) *ChatService {
	return &ChatService{repo: repo}
}

func (s *ChatService) CreateChat(ctx context.Context, chat *entities.Chat) (*entities.Chat, error) {
	return s.repo.CreateChat(ctx, chat)
}

func (s *ChatService) CreateChatWithUsers(ctx context.Context, userIDs []uint) (*entities.Chat, error) {
	chat := entities.NewChat()
	return s.repo.CreateChatWithUsers(ctx,chat, userIDs)
}

func (s *ChatService) UpdateChat(ctx context.Context, chat *entities.Chat) error {
	return s.repo.UpdateChat(ctx, chat)
}

func (s *ChatService) DeleteChat(ctx context.Context, id uint) error {
	return s.repo.DeleteChat(ctx, id)
}

func (s *ChatService) GetChatByID(ctx context.Context, id uint) (*entities.Chat, error) {
	return s.repo.GetChatByID(ctx, id)
}

func (s *ChatService) GetFilteredChats(ctx context.Context, filters map[string]string) ([]entities.Chat, error) {
	return s.repo.GetFilteredChats(ctx, filters)
}
