package contracts

import (
	"context"

	"JobInterviewTasks/domain"
)

type Tx interface{}

type TxManager interface {
	WithinTransaction(ctx context.Context, fn func(ctx context.Context, tx Tx) error) error
}

type OrderRepository interface {
	Retrieve(ctx context.Context, orderID string) (*domain.Order, error)
	Update(ctx context.Context, order *domain.Order) error

	RetrieveForUpdate(ctx context.Context, tx Tx, orderID string) (*domain.Order, error)
	UpdateTx(ctx context.Context, tx Tx, order *domain.Order) error
	CreateAuditLogTx(ctx context.Context, tx Tx, orderID, action, value string) error
}
