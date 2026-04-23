package repo

import (
	"context"
	"errors"
	"sync"

	"JobInterviewTasks/contracts"
	"JobInterviewTasks/domain"
)

var ErrOrderNotFound = errors.New("order not found")

type OrderRepo struct {
	mu       sync.RWMutex
	orders   map[string]*domain.Order
	auditLog []AuditRecord
}

type AuditRecord struct {
	OrderID string
	Action  string
	Value   string
}

func NewOrderRepo() *OrderRepo {
	return &OrderRepo{
		orders: make(map[string]*domain.Order),
	}
}

func (r *OrderRepo) Seed(order *domain.Order) {
	r.mu.Lock()
	defer r.mu.Unlock()

	cp := *order
	r.orders[order.ID] = &cp
}

func (r *OrderRepo) Retrieve(ctx context.Context, orderID string) (*domain.Order, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	order, ok := r.orders[orderID]
	if !ok {
		return nil, ErrOrderNotFound
	}

	cp := *order
	return &cp, nil
}

func (r *OrderRepo) Update(ctx context.Context, order *domain.Order) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, ok := r.orders[order.ID]; !ok {
		return ErrOrderNotFound
	}

	cp := *order
	r.orders[order.ID] = &cp
	return nil
}

func (r *OrderRepo) RetrieveForUpdate(ctx context.Context, tx contracts.Tx, orderID string) (*domain.Order, error) {
	return r.Retrieve(ctx, orderID)
}

func (r *OrderRepo) UpdateTx(ctx context.Context, tx contracts.Tx, order *domain.Order) error {
	return r.Update(ctx, order)
}

func (r *OrderRepo) CreateAuditLogTx(ctx context.Context, tx contracts.Tx, orderID, action, value string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.auditLog = append(r.auditLog, AuditRecord{
		OrderID: orderID,
		Action:  action,
		Value:   value,
	})

	return nil
}

type TxManager struct{}

func NewTxManager() *TxManager {
	return &TxManager{}
}

func (tm *TxManager) WithinTransaction(ctx context.Context, fn func(ctx context.Context, tx contracts.Tx) error) error {
	var tx struct{}
	return fn(ctx, tx)
}
