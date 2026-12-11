package repositories

import (
	"context"

	"github.com/javierjpv/edenBooks/internal/modules/notifications/domain/entities"
)

type NotificationRepository interface {
	CreateNotification(ctx context.Context, notification *entities.Notification) error

	UpdateNotification(ctx context.Context, notification *entities.Notification) error

	DeleteNotification(ctx context.Context, id uint) error

	GetNotificationByID(ctx context.Context, id uint) (*entities.Notification, error)

	GetFilteredNotifications(ctx context.Context, filters map[string]string) ([]entities.Notification, error)
}
