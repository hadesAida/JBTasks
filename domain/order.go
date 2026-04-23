package domain

import (
	"errors"
)

var (
	ErrInvalidOrderStatus  = errors.New("invalid order status")
	ErrOrderCannotComplete = errors.New("order cannot be completed from current status")
	ErrInvalidCustomerID   = errors.New("invalid customer id")
)

const (
	OrderStatusConfirmed = "CONFIRMED"
	OrderStatusCompleted = "COMPLETED"
)

type Order struct {
	ID         string
	CustomerID string
	Status     string
	TotalCents int64
}

func (o *Order) Complete() error {
	if o.Status != OrderStatusConfirmed {
		return ErrOrderCannotComplete
	}

	o.Status = OrderStatusCompleted
	return nil
}

func (o *Order) Transfer(newCustomerID string) error {
	if newCustomerID == "" {
		return ErrInvalidCustomerID
	}

	o.CustomerID = newCustomerID
	return nil
}
