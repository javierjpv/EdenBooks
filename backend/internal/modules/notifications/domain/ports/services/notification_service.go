package services

import (
	"context"

	"github.com/javierjpv/edenBooks/internal/modules/notifications/domain/entities"
)

type NotificationService interface {
	CreateNotification(ctx context.Context, n *entities.Notification) error

	UpdateNotification(ctx context.Context, n *entities.Notification) error

	DeleteNotification(ctx context.Context, id uint) error

	GetNotificationByID(ctx context.Context, id uint) (*entities.Notification, error)

	GetFilteredNotifications(ctx context.Context, filters map[string]string) ([]entities.Notification, error)

	ListenOrderCreated(ctx context.Context)
}
