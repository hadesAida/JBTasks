package transfer_order

import (
	"context"
	"fmt"

	"JobInterviewTasks/contracts"
)

type Interactor struct {
	repo contracts.OrderRepository
	txm  contracts.TxManager
}

func NewInteractor(repo contracts.OrderRepository, txm contracts.TxManager) *Interactor {
	return &Interactor{
		repo: repo,
		txm:  txm,
	}
}

func (uc *Interactor) Execute(ctx context.Context, orderID, newCustomerID string) error {
	return uc.txm.WithinTransaction(ctx, func(ctx context.Context, tx contracts.Tx) error {
		order, err := uc.repo.RetrieveForUpdate(ctx, tx, orderID)
		if err != nil {
			return fmt.Errorf("retrieve order for update: %w", err)
		}

		if err := order.Transfer(newCustomerID); err != nil {
			return fmt.Errorf("transfer order: %w", err)
		}

		if err := uc.repo.UpdateTx(ctx, tx, order); err != nil {
			return fmt.Errorf("update transferred order: %w", err)
		}

		if err := uc.repo.CreateAuditLogTx(ctx, tx, orderID, "TRANSFERRED", newCustomerID); err != nil {
			return fmt.Errorf("create audit log: %w", err)
		}

		return nil
	})
}
