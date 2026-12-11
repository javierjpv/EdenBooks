package services

import (
	"context"
	"fmt"

	"github.com/javierjpv/edenBooks/internal/modules/notifications/domain/entities"
	"github.com/javierjpv/edenBooks/internal/modules/notifications/domain/ports/repositories"
	eventBusService "github.com/javierjpv/edenBooks/internal/shared/domain/services"
)

type NotificationService struct {
	repo            repositories.NotificationRepository
	eventBusService eventBusService.EventBus
}

func NewNotificationService(repo repositories.NotificationRepository, eventBusService eventBusService.EventBus) *NotificationService {
	return &NotificationService{repo: repo, eventBusService: eventBusService}
}

func (s *NotificationService) CreateNotification(ctx context.Context, n *entities.Notification) error {
	return s.repo.CreateNotification(ctx, n)
}

func (s *NotificationService) UpdateNotification(ctx context.Context, n *entities.Notification) error {
	return s.repo.UpdateNotification(ctx, n)
}
func (s *NotificationService) DeleteNotification(ctx context.Context, id uint) error {
	return s.repo.DeleteNotification(ctx, id)
}
func (s *NotificationService) GetNotificationByID(ctx context.Context, id uint) (*entities.Notification, error) {
	return s.repo.GetNotificationByID(ctx, id)
}
func (s *NotificationService) GetFilteredNotifications(ctx context.Context, filters map[string]string) ([]entities.Notification, error) {
	return s.repo.GetFilteredNotifications(ctx, filters)
}

// Suscribir al evento
func (s *NotificationService) ListenOrderCreated(ctx context.Context, ) {
	err := s.eventBusService.Subscribe("order.created", func(data interface{}) {
		fmt.Println("Evento recibido en NotificationService")
		eventData, ok := data.(map[string]interface{})
		if !ok {
			fmt.Println("Error al procesar el evento")
			return
		}
		// Convertir los valores a los tipos correctos
		content, ok := eventData["content"].(string)
		if !ok {
			fmt.Println("Error al convertir 'content' a string")
			return
		}

		seen, ok := eventData["seen"].(bool)
		if !ok {
			fmt.Println("Error al convertir 'seen' a bool")
			return
		}

		userID, ok := eventData["userID"].(uint) // Ahora verificamos directamente si es uint
		if !ok {
			fmt.Println("Error al convertir 'userID' a uint")
			return
		}

		notification := entities.NewNotification(content, seen, userID)
		if err := s.repo.CreateNotification(ctx, notification); err != nil {
			fmt.Println("Error al crear la notificacion") // habra un mecanismo de reintento
			return
		}
		fmt.Printf("Notificación: Pedido %v\n", content)
		fmt.Printf("Estado: Visto: %v, UsuarioID: %v\n", seen, userID)

	})

	if err != nil {
		fmt.Println("Error al suscribirse al evento:", err)
	}
}
