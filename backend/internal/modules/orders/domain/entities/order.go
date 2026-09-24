package entities

import "time"

type Order struct {
	ID            uint `gorm:"primaryKey"`
	State         string
	UserID        uint
	AddressID     uint
	CarrierID     uint
	TransactionID uint
	CreatedAt     time.Time
	UpdatedAt     time.Time
}

func NewOrder(state string, userID, addressID, carrierID, transactionID uint) *Order {
	return &Order{
		State:         state,
		UserID:        userID,
		AddressID:     addressID,
		CarrierID:     carrierID,
		TransactionID: transactionID,
	}
}