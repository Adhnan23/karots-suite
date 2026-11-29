package recharge

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"slices"
	"strconv"
	"strings"

	"karots-suite/internal/apperr"
	"karots-suite/internal/features/cashflow"
	"karots-suite/internal/features/sales"
	"karots-suite/internal/money"
	"karots-suite/internal/plugin"

	"github.com/jmoiron/sqlx"
	"github.com/shopspring/decimal"
)

// lineData is what the till puts on a recharge cart line (CartLine.plugin.recharge).
// Kind: reload | package | billpay | deposit | cashout | charge. A bill or cash out
// names a device (its float) or a bank locker (core money).
type lineData struct {
	Kind     string `json:"kind"`
	Device   int64  `json:"device,omitempty"`
	Bank     int64  `json:"bank,omitempty"`
	Package  int64  `json:"package,omitempty"`
	Number   string `json:"number,omitempty"`
	BillType string `json:"billType,omitempty"`
	Ref      string `json:"ref,omitempty"`
}

// recordSale books each recharge line of a sale inside its tx: the device's float
// (and the carrier's commission), or the bank locker's money through core
// cashflow. It never refuses on a low balance — the money already moved on the
// phone or in the bank's app; a float below zero shows red and asks for a count.
func (p *Plugin) recordSale(ctx context.Context, tx *sqlx.Tx, ev plugin.SaleLines) error {
	lds := make([]lineData, len(ev.Lines))
	var devices []int64
	for i, l := range ev.Lines {
		if err := json.Unmarshal(l.Data, &lds[i]); err != nil {
			return apperr.Validation("a reload line lost its details — add it again")
		}
		if lds[i].Device > 0 {
			devices = append(devices, lds[i].Device)
		}
	}
	// The sale's devices locked up front, in one order: a count can't slip between
	// its read and its booking (RCH-8), and two sales never wait on each other in a ring.
	if err := lockDevices(ctx, tx, devices...); err != nil {
		return err
	}
	var drawn []*Device // devices the sale took float from (RCH-12)
	for i, l := range ev.Lines {
		ld := lds[i]
		if ld.Kind == "charge" {
			continue // the service charge is ordinary revenue
		}
		saleID, itemID := ev.SaleID, l.ItemID
		// Face value: what the phone (or the bank) sent, before any discount —
		// a discount is the shop's money, never the float's (RCH-3, user 2026-11-21).
		amt := l.Gross.Abs()
		if ld.Bank > 0 && (ld.Kind == KindBillpay || ld.Kind == KindCashout) {
			if err := p.bankLeg(ctx, tx, ev.ActorID, saleID, itemID, ld, amt); err != nil {
				return err
			}
			continue
		}
		dv, err := p.store.Device(ctx, tx, ld.Device)
		if err != nil {
			return err
		}
		rs, err := p.store.Rates(ctx, tx, dv.CarrierID)
		if err != nil {
			return err
		}
		in := TxInput{CarrierID: dv.CarrierID, DeviceID: dv.ID, Type: ld.Kind, Amount: amt, FloatDelta: amt.Neg(),
			SaleID: &saleID, SaleItemID: &itemID, CustomerNumber: strings.TrimSpace(ld.Number), BillType: strings.TrimSpace(ld.BillType),
			Reference: strings.TrimSpace(ld.Ref), CreatedBy: ev.ActorID}
		var comm decimal.Decimal
		switch ld.Kind {
		case KindReload, KindBillpay, KindDeposit:
			comm = rateOf(rs, ld.Kind).Commission(amt)
		case KindCashout:
			in.FloatDelta = amt // the customer's e-money arrives on the device
			comm = rateOf(rs, KindCashout).Commission(amt)
		case "package":
			pk, err := p.store.pkg(ctx, tx, ld.Package)
			if err != nil {
				return err
			}
			used := pk.FloatCost.Mul(l.Quantity)
			in.Type, in.PackageID, in.FloatDelta = KindReload, &pk.ID, used.Neg()
			comm = packageCommission(amt, used)
		default:
			return apperr.Validation("unknown reload line: " + ld.Kind)
		}
		if _, err := recordWithCommission(ctx, tx, in, comm); err != nil {
			return err
		}
		if in.FloatDelta.IsNegative() && !slices.ContainsFunc(drawn, func(x *Device) bool { return x.ID == dv.ID }) {
			drawn = append(drawn, dv)
		}
	}
	if ev.Review {
		return flagShort(ctx, tx, ev.SaleID, drawn)
	}
	return nil
}

// flagShort marks a review sale whose lines took a device's float below zero
// (RCH-12): booked as found, one flag per device naming its balance after.
func flagShort(ctx context.Context, tx *sqlx.Tx, saleID int64, devices []*Device) error {
	for _, dv := range devices {
		b, err := balance(ctx, tx, dv.ID)
		if err != nil {
			return err
		}
		if !b.IsNegative() {
			continue
		}
		if err := sales.AddFlag(ctx, tx, saleID, FlagFloatShort, "the float on "+dv.Carrier+" · "+dv.Label+" went to "+b.StringFixed(2)+" — count it"); err != nil {
			return err
		}
	}
	return nil
}

// FlagFloatShort: a review sale's reload the device's float didn't cover (RCH-12).
const FlagFloatShort = "float_short"

// bankLeg moves a bill paid from (or a cash out into) a bank locker through core
// cashflow, as already done in the bank's app (Recorded: no overdraw refusal),
// and keeps the bill detail.
func (p *Plugin) bankLeg(ctx context.Context, tx *sqlx.Tx, actor, saleID, itemID int64, ld lineData, amt decimal.Decimal) error {
	var bank struct {
		Name   string `db:"name"`
		Usable bool   `db:"usable"`
	}
	// A bank turned off (or closed to cashiers) since the line was rung still books:
	// the money already moved in the bank's app (RCH-5, user 2026-11-21).
	err := tx.GetContext(ctx, &bank, `SELECT name, kind = 'bank' AS usable FROM lockers WHERE id = $1`, ld.Bank)
	if errors.Is(err, sql.ErrNoRows) || (err == nil && !bank.Usable) {
		return apperr.Validation("that bank account isn't set up")
	}
	if err != nil {
		return err
	}
	typ, party := "billpay", "Bill payment"
	if r := strings.TrimSpace(ld.Ref); r != "" {
		party = "Bill " + r
	}
	mv := cashflow.MoveInput{From: cashflow.Locker(ld.Bank), To: cashflow.External(), Amount: amt, Reason: bank.Name + " bill payment",
		ReceiptKind: "payment", Party: party, ActorID: actor, Recorded: true, Ref: &cashflow.Ref{Kind: "sale", ID: saleID}}
	if ld.Kind == KindCashout {
		typ = "getmoney"
		mv.From, mv.To, mv.Reason, mv.ReceiptKind, mv.Party = cashflow.External(), cashflow.Locker(ld.Bank), bank.Name+" cash out", "intake", "Customer"
	}
	if _, err := p.core.Cashflow.MoveTx(ctx, tx, mv); err != nil {
		return err
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO recharge_bill_tx (bank_locker_id, bank_name, type, amount, reference, bill_type, created_by, sale_id, sale_item_id)
		VALUES ($1, $2, $3, $4, NULLIF($5, ''), NULLIF($6, ''), $7, $8, $9)`,
		ld.Bank, bank.Name, typ, amt, strings.TrimSpace(ld.Ref), strings.TrimSpace(ld.BillType), actor, saleID, itemID)
	return err
}

// returnData is what the Returns field sent for a recharge line: how much float
// (or bank money) came back — "all" (default), "none" (wrong number) or an amount.
type returnData struct {
	Back string `json:"back"`
}

// backOf reads the field against what left (for the units returned), clamped to it.
func backOf(raw json.RawMessage, left decimal.Decimal) decimal.Decimal {
	var rd returnData
	_ = json.Unmarshal(raw, &rd)
	switch b := strings.TrimSpace(rd.Back); b {
	case "", "all":
		return left
	case "none":
		return decimal.Zero
	default:
		v, err := money.Parse(b)
		if err != nil || v.IsNegative() {
			return left
		}
		return decimal.Min(v, left)
	}
}

// recordReturn puts back what the carrier (or the bank) returned for recharge
// lines coming back through core Returns: a 'reversal' float row (+ the share of
// its commission taken back), or the bank money in. The refund itself is core's.
func (p *Plugin) recordReturn(ctx context.Context, tx *sqlx.Tx, ev plugin.ReturnLines) error {
	for _, l := range ev.Lines {
		var orig struct {
			ID        int64           `db:"id"`
			CarrierID int64           `db:"carrier_id"`
			DeviceID  int64           `db:"device_id"`
			Float     decimal.Decimal `db:"float_delta"`
			Qty       decimal.Decimal `db:"qty"`
			Returned  decimal.Decimal `db:"returned"` // with this return's units (core counts them first)
		}
		err := tx.GetContext(ctx, &orig, `SELECT t.id, t.carrier_id, t.device_id, t.float_delta, si.quantity AS qty, si.returned_qty AS returned
			FROM recharge_transactions t JOIN sale_items si ON si.id = t.sale_item_id
			WHERE t.sale_item_id = $1 AND t.parent_id IS NULL AND t.type IN ('reload','billpay','deposit') LIMIT 1`, l.SaleItemID)
		if errors.Is(err, sql.ErrNoRows) {
			if err := p.bankReturn(ctx, tx, ev, l); err != nil {
				return err
			}
			continue
		}
		if err != nil {
			return err
		}
		if err := lockDevices(ctx, tx, orig.DeviceID); err != nil {
			return err
		}
		// Parts add up: what left for the units returned so far, less what left for
		// those before this return — the last part takes what remains (RCH-6).
		out := orig.Float.Neg()
		upTo := func(q decimal.Decimal) decimal.Decimal { return out.Mul(q).Div(orig.Qty).Round(2) }
		left := upTo(orig.Returned).Sub(upTo(orig.Returned.Sub(l.Quantity)))
		back := backOf(l.Data, left)
		saleID, itemID := ev.SaleID, l.SaleItemID
		typ := "reversal"
		if back.IsZero() {
			typ = "reversal_lost" // wrong number: the float is gone, the commission was earned
		}
		if _, err := recordTx(ctx, tx, TxInput{CarrierID: orig.CarrierID, DeviceID: orig.DeviceID, Type: typ, Amount: left, FloatDelta: back,
			SaleID: &saleID, SaleItemID: &itemID, ParentID: &orig.ID, Note: "returned · return #" + strconv.FormatInt(ev.ReturnID, 10), CreatedBy: ev.ActorID}); err != nil {
			return err
		}
		// The commission taken back so far is always its share of all the float back
		// so far: all of it once everything came back.
		var sums struct {
			Comm  decimal.Decimal `db:"comm"`
			Taken decimal.Decimal `db:"taken"`
			Back  decimal.Decimal `db:"back"`
		}
		if err := tx.GetContext(ctx, &sums, `SELECT
				COALESCE(SUM(float_delta) FILTER (WHERE type = 'commission' AND float_delta > 0), 0) AS comm,
				-COALESCE(SUM(float_delta) FILTER (WHERE type = 'commission' AND float_delta < 0), 0) AS taken,
				COALESCE(SUM(float_delta) FILTER (WHERE type IN ('reversal','reversal_lost')), 0) AS back
			FROM recharge_transactions WHERE parent_id = $1`, orig.ID); err != nil {
			return err
		}
		// sums.Back already holds this return's own reversal row.
		if take := sums.Comm.Mul(sums.Back).Div(out).Round(2).Sub(sums.Taken); !take.IsZero() && out.IsPositive() {
			if _, err := recordTx(ctx, tx, TxInput{CarrierID: orig.CarrierID, DeviceID: orig.DeviceID, Type: "commission", Amount: take.Abs(),
				FloatDelta: take.Neg(), SaleID: &saleID, SaleItemID: &itemID, ParentID: &orig.ID, Note: "commission back on a return", CreatedBy: ev.ActorID}); err != nil {
				return err
			}
		}
	}
	return nil
}

// bankReturn: a bill paid from a bank coming back puts what the bank returned
// into it again (Recorded); lines that aren't recharge's are left alone.
func (p *Plugin) bankReturn(ctx context.Context, tx *sqlx.Tx, ev plugin.ReturnLines, l plugin.ReturnLine) error {
	var b struct {
		ID     int64           `db:"id"`
		Bank   int64           `db:"bank_locker_id"`
		Amount decimal.Decimal `db:"amount"`
		Qty    decimal.Decimal `db:"qty"`
	}
	err := tx.GetContext(ctx, &b, `SELECT b.id, b.bank_locker_id, b.amount, si.quantity AS qty FROM recharge_bill_tx b JOIN sale_items si ON si.id = b.sale_item_id
		WHERE b.sale_item_id = $1 AND b.type = 'billpay' AND b.bank_locker_id IS NOT NULL`, l.SaleItemID)
	if errors.Is(err, sql.ErrNoRows) {
		return nil
	}
	if err != nil {
		return err
	}
	back := backOf(l.Data, b.Amount.Mul(l.Quantity).Div(b.Qty).Round(2))
	if !back.IsPositive() {
		return nil
	}
	if _, err := p.core.Cashflow.MoveTx(ctx, tx, cashflow.MoveInput{From: cashflow.External(), To: cashflow.Locker(b.Bank), Amount: back,
		Reason: "bill payment returned", ReceiptKind: "intake", Party: "Bill refund", ActorID: ev.ActorID, Recorded: true,
		Ref: &cashflow.Ref{Kind: "sale", ID: ev.SaleID}}); err != nil {
		return err
	}
	_, err = tx.ExecContext(ctx, `UPDATE recharge_bill_tx SET returned = returned + $2 WHERE id = $1`, b.ID, back)
	return err
}

// settleWallet credits the device a customer paid by eZ Cash / mCash: a sale
// tender or a credit repayment, with the carrier's wallet-payment commission.
func (p *Plugin) settleWallet(ctx context.Context, tx *sqlx.Tx, ev plugin.TenderSettle) error {
	id, _ := strconv.ParseInt(ev.Meta["device"], 10, 64)
	if id <= 0 {
		return apperr.Validation("pick the device the wallet money came to")
	}
	dv, err := p.store.Device(ctx, tx, id)
	if err != nil {
		return err
	}
	rs, err := p.store.Rates(ctx, tx, dv.CarrierID)
	if err != nil {
		return err
	}
	if err := lockDevices(ctx, tx, dv.ID); err != nil {
		return err
	}
	in := TxInput{CarrierID: dv.CarrierID, DeviceID: dv.ID, Type: KindWalletIn, Amount: ev.Amount, FloatDelta: ev.Amount, CreatedBy: ev.ActorID,
		Reference: strings.TrimSpace(ev.Meta["ref"])}
	if ev.SaleID > 0 {
		in.SaleID = &ev.SaleID
	} else {
		in.Note = "credit payment #" + strconv.FormatInt(ev.CustomerPaymentID, 10)
	}
	_, err = recordWithCommission(ctx, tx, in, rateOf(rs, KindWalletIn).Commission(ev.Amount))
	return err
}
