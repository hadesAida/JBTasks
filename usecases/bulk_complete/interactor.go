package bulk_complete

import (
	"context"
	"errors"
	"fmt"
	"sync"

	"JobInterviewTasks/contracts"
)

type Interactor struct {
	repo          contracts.OrderRepository
	maxConcurrent int
}

func NewInteractor(repo contracts.OrderRepository, maxConcurrent int) *Interactor {
	if maxConcurrent <= 0 {
		maxConcurrent = 10
	}

	return &Interactor{
		repo:          repo,
		maxConcurrent: maxConcurrent,
	}
}

func (uc *Interactor) Execute(ctx context.Context, orderIDs []string) error {
	var wg sync.WaitGroup
	var mu sync.Mutex
	var errs []error

	sem := make(chan struct{}, uc.maxConcurrent)

	for _, id := range orderIDs {
		orderID := id

		select {
		case <-ctx.Done():
			mu.Lock()
			errs = append(errs, ctx.Err())
			mu.Unlock()
			break
		default:
		}

		wg.Add(1)
		go func() {
			defer wg.Done()

			select {
			case sem <- struct{}{}:
			case <-ctx.Done():
				mu.Lock()
				errs = append(errs, ctx.Err())
				mu.Unlock()
				return
			}
			defer func() { <-sem }()

			order, err := uc.repo.Retrieve(ctx, orderID)
			if err != nil {
				mu.Lock()
				errs = append(errs, fmt.Errorf("retrieve %s: %w'", orderID, err))
				mu.Unlock()
				return
			}

			if err := order.Complete(); err != nil {
				mu.Lock()
				errs = append(errs, fmt.Errorf("complete %s: %w", orderID, err))
				mu.Unlock()
				return
			}

			if err := uc.repo.Update(ctx, order); err != nil {
				mu.Lock()
				errs = append(errs, fmt.Errorf("update %s: %w", orderID, err))
				mu.Unlock()
			}
		}()
	}

	wg.Wait()

	if len(errs) > 0 {
		return errors.Join(errs...)
	}

	return nil
}
