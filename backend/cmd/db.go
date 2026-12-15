package main

import (
	addressEntities "github.com/javierjpv/edenBooks/internal/modules/addresses/domain/entities"
	carrierEntities "github.com/javierjpv/edenBooks/internal/modules/carriers/domain/entities"
	categoryEntities "github.com/javierjpv/edenBooks/internal/modules/categories/domain/entities"
	chatEntities "github.com/javierjpv/edenBooks/internal/modules/chats/domain/entities"
	messageEntities "github.com/javierjpv/edenBooks/internal/modules/messages/domain/entities"
	notificationEntities "github.com/javierjpv/edenBooks/internal/modules/notifications/domain/entities"
	orderEntities "github.com/javierjpv/edenBooks/internal/modules/orders/domain/entities"
	productEntities "github.com/javierjpv/edenBooks/internal/modules/products/domain/entities"
	reviewEntities "github.com/javierjpv/edenBooks/internal/modules/reviews/domain/entities"
	transactionEntities "github.com/javierjpv/edenBooks/internal/modules/transactions/domain/entities"
	userEntities "github.com/javierjpv/edenBooks/internal/modules/users/domain/entities"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"log"
	"os"
)

func startDb() (*gorm.DB) {
	// Conectar a PostgreSQL
	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		// fallback para desarrollo local
		dbURL = "host=localhost user=admin password=admin123 dbname=edenbooks port=5432 sslmode=disable"
	}

	db, err := gorm.Open(postgres.Open(dbURL), &gorm.Config{})
	if err != nil {
		log.Fatal("Error al conectar a la base de datos:", err)
	}

	// Migrar las estructuras de la base de datos
	err = db.AutoMigrate(
		&userEntities.User{},
		&carrierEntities.Carrier{},
		&chatEntities.Chat{},
		&messageEntities.Message{},
		&addressEntities.Address{},
		&notificationEntities.Notification{},
		&orderEntities.Order{},
		&categoryEntities.Category{},
		&productEntities.Product{},
		&reviewEntities.Review{},
		&transactionEntities.Transaction{},
	)
	if err != nil {
			log.Fatal("Error al migrar las tablas:", err)
	}
	return db
}
