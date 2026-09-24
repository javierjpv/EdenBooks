package services

//go:generate mockgen -source=event_bus_service.go -destination=mocks/event_bus_mock.go -package=mocks

type EventBus interface {
	Publish(topic string, data interface{}) error
	Subscribe(topic string, handler func(data interface{})) error
}
