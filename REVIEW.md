# REVIEW.md

## Issue 1: Domain depends on infrastructure
- File: domain/order.go
- Line: 4-8, 19
- Severity: CRITICAL
- Problem: The domain method `Complete` accepts `context.Context` and `*sql.DB`, and executes SQL directly.
- Impact: This breaks layer separation. Domain becomes coupled to persistence and infrastructure details, making testing and maintenance harder.
- Fix: Make domain methods pure business logic only. Persistence should be handled by repository in application/infrastructure layers.

## Issue 2: Missing import for errors
- File: domain/order.go
- Line: 20
- Severity: WARNING
- Problem: `errors.New` is used but package `errors` is not imported.
- Impact: Code does not compile.
- Fix: Import `errors`.

## Issue 3: Money stored as float64
- File: domain/order.go
- Line: 15
- Severity: CRITICAL
- Problem: `Total float64` is unsafe for money.
- Impact: Floating-point rounding errors can corrupt financial calculations.
- Fix: Store money as integer minor units, for example `int64` cents.

## Issue 4: Domain writes logs directly
- File: domain/order.go
- Line: 24
- Severity: WARNING
- Problem: Domain method uses `log.Printf`.
- Impact: Domain layer becomes coupled to side effects and infrastructure concerns.
- Fix: Remove logging from domain. Logging belongs in outer layers.

## Issue 5: SQL placeholder may be driver-specific
- File: domain/order.go
- Line: 26
- Severity: WARNING
- Problem: Query uses `?` placeholders, which are not valid for all SQL drivers such as PostgreSQL.
- Impact: Runtime SQL errors depending on chosen driver.
- Fix: Keep SQL in repository and use correct placeholder format for the chosen driver.

## Issue 6: Usecase depends on concrete repository type
- File: usecases/complete_order/interactor.go
- Line: 6, 10
- Severity: CRITICAL
- Problem: Usecase imports and depends on concrete `repo.OrderRepo`.
- Impact: Violates dependency inversion and makes testing harder.
- Fix: Depend on repository interface defined in contracts.

## Issue 7: Usecase exposes repository DB to domain
- File: usecases/complete_order/interactor.go
- Line: 21
- Severity: CRITICAL
- Problem: Usecase passes `uc.repo.DB()` into domain method.
- Impact: Infrastructure leaks into domain and usecase layer.
- Fix: Domain mutates state only; repository persists changes afterward.

## Issue 8: Missing import for repo package
- File: usecases/bulk_complete/interactor.go
- Line: 9
- Severity: WARNING
- Problem: `repo.OrderRepo` is used but `repo` package is not imported.
- Impact: Code does not compile.
- Fix: Add import or better, replace with interface dependency.

## Issue 9: Data race on lastErr
- File: usecases/bulk_complete/interactor.go
- Line: 14, 23, 28, 34
- Severity: CRITICAL
- Problem: Multiple goroutines write to `lastErr` concurrently without synchronization.
- Impact: This is a race condition. Returned error becomes nondeterministic and program behavior is unsafe under concurrent execution.
- Fix: Protect shared error state with mutex or collect errors through channel.

## Issue 10: Nondeterministic error reporting
- File: usecases/bulk_complete/interactor.go
- Line: 14-34
- Severity: WARNING
- Problem: Only one final error is returned, whichever write happens last.
- Impact: Earlier failures are hidden and root-cause analysis becomes harder.
- Fix: Aggregate all errors using `errors.Join` or structured multi-error handling.

## Issue 11: Unbounded goroutine creation
- File: usecases/bulk_complete/interactor.go
- Line: 16-31
- Severity: WARNING
- Problem: One goroutine is started per order ID with no concurrency limit.
- Impact: Large batches can exhaust memory, connections, or database capacity.
- Fix: Use bounded worker pool or semaphore.

## Issue 12: Transfer flow is not atomic
- File: usecases/transfer_order/interactor.go
- Line: 12-25
- Severity: CRITICAL
- Problem: `Update` and `CreateAuditLog` are executed separately without transaction.
- Impact: Order may be transferred without audit log if second step fails.
- Fix: Execute both steps inside one transaction.

## Issue 13: Business mutation done directly in usecase
- File: usecases/transfer_order/interactor.go
- Line: 17
- Severity: WARNING
- Problem: Usecase directly mutates `order.CustomerID`.
- Impact: Business rules are bypassed and validation opportunities are lost.
- Fix: Add domain method such as `Transfer(newCustomerID string) error`.

## Issue 14: No validation for newCustomerID
- File: usecases/transfer_order/interactor.go
- Line: 10-25
- Severity: WARNING
- Problem: Empty or invalid customer ID can be assigned.
- Impact: Invalid business state may be persisted.
- Fix: Validate in domain method before mutation.