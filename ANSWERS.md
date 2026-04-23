## Q1: In `bulk_complete`, multiple goroutines write to `lastErr`. What SPECIFIC bug can occur?

The specific bug is a **data race on the `lastErr` variable**.

This is not only about “losing some errors.” The real problem is that several goroutines write to the same memory location at the same time without synchronization. Because of that:

- the final value of `lastErr` is **nondeterministic**
- one goroutine can overwrite another goroutine’s error
- the returned error may have nothing to do with the first failure or the most important failure
- behavior can change from run to run depending on scheduling

It can lead to:
- random error being returned to the caller
- critical errors being hidden by later less important ones
- flaky behavior under load


concurrency bug is: **unsynchronized concurrent writes to shared state cause a race condition and nondeterministic memory visibility of the returned error**.

---

## Q2: In `transfer_order`, if `Update` succeeds but `CreateAuditLog` fails:

If `Update` succeeds but `CreateAuditLog` fails, the database is left in a **partially updated, inconsistent state**.

### Database state
- the order’s `CustomerID` has already been changed
- but the audit log entry does not exist

This breaks transaction integrity.

### Fix (Plan pattern)
- execute both operations in a single transaction
- rollback if any step fails
- commit only if all succeed

---

## Q3: Why is `context.Context` and `*sql.DB` in domain a violation?

Because domain must be **pure business logic**.

Problems:
- `*sql.DB` = infrastructure dependency
- `context.Context` = execution concern
- domain should not perform SQL

Correct signature:

```go
func (o *Order) Complete() error
```

---

## Q4: Ignoring Retrieve error — what else goes wrong?

Ignoring error hides:
- DB failures (connection, timeout)
- context cancellation
- not found vs system error distinction
- transaction failures
- data corruption issues
- permission issues

Result:
- wrong logic decisions
- misleading errors
- hard debugging
