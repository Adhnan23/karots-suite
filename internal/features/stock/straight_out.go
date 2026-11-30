package stock

import (
	"context"

	"karots-suite/internal/apperr"

	"github.com/jmoiron/sqlx"
	"github.com/shopspring/decimal"
)

// RequireFrozen refuses a product that isn't frozen: only a frozen product's
// delivery may go straight out on arrival (STK-25). Read before the delivery's
// transaction, so a refusal books nothing.
func RequireFrozen(ctx context.Context, q sqlx.QueryerContext, productID int64) error {
	var p struct {
		Name   string `db:"name"`
		Frozen bool   `db:"stock_frozen"`
	}
	if err := sqlx.GetContext(ctx, q, &p, `SELECT name, stock_frozen FROM products WHERE id = $1`, productID); err != nil {
		return apperr.NotFound("product")
	}
	if !p.Frozen {
		return apperr.Validation(p.Name + " isn't frozen — it can't go straight out")
	}
	return nil
}

// PutOutDeliveryTx takes a delivery's own lots of a frozen product out of
// storage onto the uncounted side (STK-25), inside the delivery's transaction:
// storage ends where it started, and the to_shelf movement carries the lots'
// whole quantity at their cost.
func PutOutDeliveryTx(ctx context.Context, tx *sqlx.Tx, purchaseID, productID, userID int64) error {
	if err := lockFrozen(ctx, tx, productID); err != nil {
		return err
	}
	var lots []struct {
		ID   int64           `db:"id"`
		Qty  decimal.Decimal `db:"qty_remaining"`
		Cost decimal.Decimal `db:"cost_price"`
	}
	if err := tx.SelectContext(ctx, &lots, `SELECT b.id, b.qty_remaining, b.cost_price FROM stock_batches b
		JOIN purchase_items pi ON pi.id = b.purchase_item_id
		WHERE pi.purchase_id = $1 AND b.product_id = $2 ORDER BY b.id FOR UPDATE OF b`, purchaseID, productID); err != nil {
		return apperr.Internal("failed to read the delivery's lots", err)
	}
	qty, worth := decimal.Zero, decimal.Zero
	for _, l := range lots {
		if _, err := tx.ExecContext(ctx, `UPDATE stock_batches SET qty_remaining = 0 WHERE id = $1`, l.ID); err != nil {
			return apperr.Internal("failed to empty the lot", err)
		}
		qty, worth = qty.Add(l.Qty), worth.Add(l.Qty.Mul(l.Cost))
	}
	if !qty.IsPositive() {
		return nil
	}
	repo := NewRepository(tx)
	if ok, err := repo.DecrementGuarded(ctx, productID, qty); err != nil {
		return apperr.Internal("failed to update stock", err)
	} else if !ok {
		return apperr.Conflict("that's more than the counted stock")
	}
	ref := "purchase"
	return repo.InsertMovement(ctx, MovementInput{ProductID: productID, Type: MoveToShelf, Quantity: qty.Neg(), ReferenceID: &purchaseID,
		ReferenceType: &ref, UserID: userID, Note: nilIfEmpty("straight out on arrival"), Cost: worth.Round(2)})
}
