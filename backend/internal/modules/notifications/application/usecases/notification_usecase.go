package usecases

import (
	"context"
	"fmt"

	"github.com/javierjpv/edenBooks/internal/modules/notifications/application/dto"
	"github.com/javierjpv/edenBooks/internal/modules/notifications/domain/entities"
	"github.com/javierjpv/edenBooks/internal/modules/notifications/domain/ports/services"
)

var (
	ErrMissingFields = fmt.Errorf("all fields are required")
	ErrInvalid       = fmt.Errorf("invalid ID")
)

type NotificationUseCase struct {
	service services.NotificationService
}

func NewNotificationUseCase(service services.NotificationService) *NotificationUseCase {
	return &NotificationUseCase{service: service}
}

func (u *NotificationUseCase) CreateNotification(ctx context.Context, n dto.NotificationRequest) error {
	if n.Content == "" {
		return ErrMissingFields
	}
	if n.UserID == 0 {
		return ErrInvalid
	}
	notificationEntity:=entities.NewNotification(n.Content,n.Seen,n.UserID)
	return u.service.CreateNotification(ctx, notificationEntity)
}

func (u *NotificationUseCase) UpdateNotification(ctx context.Context, id uint, n dto.NotificationRequest) error {
	if n.Content == "" {
		return ErrMissingFields
	}
	if n.UserID == 0 || id == 0 {
		return ErrInvalid
	}
	notificationEntity:=entities.NewNotification(n.Content,n.Seen,n.UserID)
	notificationEntity.ID=id
	return u.service.UpdateNotification(ctx, notificationEntity)
}

func (u *NotificationUseCase) DeleteNotification(ctx context.Context, id uint) error {
	if id == 0 {
		return ErrInvalid
	}
	return u.service.DeleteNotification(ctx, id)
}

func (u *NotificationUseCase) GetNotificationByID(ctx context.Context, id uint) (*dto.NotificationResponse, error) {
	if id == 0 {
		return nil, ErrInvalid
	}
	notification, err := u.service.GetNotificationByID(ctx, id)
	if err != nil {
		return nil, err
	}
	notificationResponse := dto.NewNotificationResponse(notification.ID,notification.CreatedAt,notification.UpdatedAt,notification.Content,notification.Seen,notification.UserID)
	return notificationResponse, nil
}
func (u *NotificationUseCase) GetFilteredNotifications(ctx context.Context, filters map[string]string) ([]dto.NotificationResponse, error) {
	// Validar el orden si está presente
	if order, exists := filters["order"]; exists {
		if order != "asc" && order != "desc" {
			filters["order"] = "asc" // Valor por defecto
		}
	}

	// Validar columna de orden si está presente
	if sortBy, exists := filters["sort_by"]; exists {
		validSortColumns := map[string]bool{"created_at": true, "updated_at": true, "content": true, "seen": true,"user_id": true}
		if !validSortColumns[sortBy] {
			delete(filters, "sort_by") // Eliminar si no es válido
		}
	}

	// return u.service.GetFilteredNotificationes(filters)
	notificationes, err := u.service.GetFilteredNotifications(ctx, filters)
	if err != nil {
		return nil, err
	}

	// Convertir cada Notification a NotificationResponse
	var notificationResponses []dto.NotificationResponse
	for _, notification := range notificationes {
		notificationResponses = append(notificationResponses, *dto.NewNotificationResponse(
			notification.ID,notification.CreatedAt,notification.UpdatedAt,notification.Content,notification.Seen,notification.UserID))
	}

	return notificationResponses, nil
}
