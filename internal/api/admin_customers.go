package api

import (
	"net/http"
	"strconv"
	"strings"
	"time"

	"karots-suite/internal/apperr"
	appdb "karots-suite/internal/db"
	"karots-suite/internal/features/audit"
	"karots-suite/internal/features/cashflow"
	"karots-suite/internal/features/customers"
	"karots-suite/internal/middleware"
	"karots-suite/internal/plugin"

	"github.com/jmoiron/sqlx"
	"github.com/labstack/echo/v4"
	"github.com/shopspring/decimal"
)

const customerPageSize = 30

func (h *handlers) registerAdminCustomers(g *echo.Group) {
	g.GET("/customers", h.AdminCustomers)
	g.POST("/customers", h.AdminCustomerCreate)
	g.GET("/customers/:id", h.AdminCustomer)
	g.PUT("/customers/:id", h.AdminCustomerUpdate)
	g.DELETE("/customers/:id", h.AdminCustomerDisable)
	g.POST("/customers/:id/activate", h.AdminCustomerReactivate)
	g.POST("/customers/:id/opening", h.AdminCustomerOpening)
	g.POST("/customers/:id/payment", h.AdminCustomerPay)
	g.POST("/customers/:id/refund", h.AdminCustomerRefund)
	g.GET("/customers/:id/statement", h.AdminCustomerStatement)
}

func adminCustomerRow(c customers.Customer) AdminCustomerRow {
	return AdminCustomerRow{ID: c.ID, Name: c.Name, Phone: strOr(c.Phone), Address: strOr(c.Address), CreditLimit: dec2(c.CreditLimit),
		Owed: dec2(c.OutstandingBalance), OldDebt: dec2(c.OpeningUnlinked),
		OverLimit: c.CreditLimit.IsPositive() && c.OutstandingBalance.GreaterThan(c.CreditLimit), OverdueDays: c.OverdueDays, Active: c.IsActive}
}

// AdminCustomers lists customers: search on name
// or phone; show=owing | advance | over (over their limit); disabled=1 adds the
// disabled ones. Totals cover every match.
func (h *handlers) AdminCustomers(c echo.Context) error {
	ctx := c.Request().Context()
	q := strings.TrimSpace(c.QueryParam("q"))
	var rows []customers.Customer
	var err error
	if c.QueryParam("disabled") == "1" {
		rows, err = h.t.customers.ListAll(ctx, q)
	} else {
		rows, err = h.t.customers.List(ctx, q)
	}
	if err != nil {
		return err
	}
	show := c.QueryParam("show")
	owed, adv := decimal.Zero, decimal.Zero
	kept := make([]AdminCustomerRow, 0, len(rows))
	for _, cu := range rows {
		r, b := adminCustomerRow(cu), cu.OutstandingBalance
		if (show == "owing" && !b.IsPositive()) || (show == "advance" && !b.IsNegative()) || (show == "over" && !r.OverLimit) {
			continue
		}
		if b.IsPositive() {
			owed = owed.Add(b)
		} else {
			adv = adv.Sub(b)
		}
		kept = append(kept, r)
	}
	page := max(1, atoiOr(c.QueryParam("page"), 1))
	out := AdminCustomerList{Items: kept[min((page-1)*customerPageSize, len(kept)):min(page*customerPageSize, len(kept))],
		Total: len(kept), Page: page, PageSize: customerPageSize, Owed: dec2(owed), Advance: dec2(adv)}
	return c.JSON(http.StatusOK, out)
}

func customerStatement(st *customers.Statement) Statement {
	cu := st.Customer
	out := Statement{Name: cu.Name, Phone: strOr(cu.Phone), Address: strOr(cu.Address), Since: cu.CreatedAt.Format("2006-01-02"),
		Lines: make([]StatementLine, 0, len(st.Entries)), TotalDebit: dec2(st.TotalDebit), TotalCredit: dec2(st.TotalCredit), Balance: dec2(cu.OutstandingBalance)}
	for _, e := range st.Entries {
		out.Lines = append(out.Lines, StatementLine{Date: e.Date.Format(time.RFC3339), Kind: e.Kind, Ref: e.Ref, Debit: dec2(e.Debit), Credit: dec2(e.Credit), Balance: dec2(e.Balance)})
	}
	return out
}

// AdminCustomer is one customer with their last 30 ledger lines, newest first.
func (h *handlers) AdminCustomer(c echo.Context) error {
	id, err := pathID(c)
	if err != nil {
		return err
	}
	st, err := h.t.customers.Statement(c.Request().Context(), id)
	if err != nil {
		return err
	}
	shop, err := h.t.customers.ShopOverdueDays(c.Request().Context())
	if err != nil {
		return err
	}
	due := customers.DueOf(st, shop, time.Now())
	oldest, age := ageOf(due.Oldest)
	lines := customerStatement(st).Lines
	recent := make([]StatementLine, 0, min(len(lines), 30))
	for i := len(lines) - 1; i >= 0 && len(recent) < 30; i-- {
		recent = append(recent, lines[i])
	}
	return c.JSON(http.StatusOK, AdminCustomerDetail{AdminCustomerRow: adminCustomerRow(st.Customer), Since: st.Customer.CreatedAt.Format("2006-01-02"),
		Oldest: oldest, AgeDays: age, OverdueAfter: due.After, Overdue: due.Overdue(), Recent: recent})
}

func (h *handlers) AdminCustomerStatement(c echo.Context) error {
	id, err := pathID(c)
	if err != nil {
		return err
	}
	st, err := h.t.customers.Statement(c.Request().Context(), id)
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, customerStatement(st))
}

func bindCustomer(c echo.Context) (customers.CreateInput, error) {
	var req CustomerRequest
	if err := c.Bind(&req); err != nil {
		return customers.CreateInput{}, apperr.BadRequest("invalid request body")
	}
	phone := strings.TrimSpace(req.Phone)
	in := customers.CreateInput{Name: strings.TrimSpace(req.Name), Phone: &phone, Address: optStr(req.Address),
		CreditLimit: strings.TrimSpace(req.CreditLimit), OpeningBalance: strings.TrimSpace(req.OpeningBalance), OverdueDays: req.OverdueDays}
	return in, c.Validate(&in)
}

// AdminCustomerCreate adds a customer. customers.Create reuses a phone match
// (the till wants that); here a repeat is a mistake, so it's a 409.
func (h *handlers) AdminCustomerCreate(c echo.Context) error {
	in, err := bindCustomer(c)
	if err != nil {
		return err
	}
	cu, reused, err := h.t.customers.Create(c.Request().Context(), in)
	if err != nil {
		return err
	}
	if reused {
		return apperr.Conflict("a customer with this phone number already exists")
	}
	h.audit(c, audit.ActionCreate, "customer", strconv.FormatInt(cu.ID, 10), "created customer "+cu.Name)
	return c.JSON(http.StatusCreated, adminCustomerRow(*cu))
}

func (h *handlers) AdminCustomerUpdate(c echo.Context) error {
	id, err := pathID(c)
	if err != nil {
		return err
	}
	in, err := bindCustomer(c)
	if err != nil {
		return err
	}
	if err := h.t.customers.Update(c.Request().Context(), id, in); err != nil {
		return err
	}
	h.audit(c, audit.ActionUpdate, "customer", strconv.FormatInt(id, 10), "updated customer "+in.Name)
	return c.NoContent(http.StatusNoContent)
}

func (h *handlers) AdminCustomerDisable(c echo.Context) error {
	id, err := pathID(c)
	if err != nil {
		return err
	}
	if err := h.t.customers.Delete(c.Request().Context(), id); err != nil {
		return err
	}
	h.audit(c, audit.ActionDelete, "customer", strconv.FormatInt(id, 10), "")
	return c.NoContent(http.StatusNoContent)
}

func (h *handlers) AdminCustomerReactivate(c echo.Context) error {
	id, err := pathID(c)
	if err != nil {
		return err
	}
	if err := h.t.customers.Reactivate(c.Request().Context(), id); err != nil {
		return err
	}
	h.audit(c, audit.ActionUpdate, "customer", strconv.FormatInt(id, 10), "reactivated")
	return c.NoContent(http.StatusNoContent)
}

func (h *handlers) AdminCustomerOpening(c echo.Context) error {
	id, err := pathID(c)
	if err != nil {
		return err
	}
	var req OpeningRequest
	if err := c.Bind(&req); err != nil {
		return apperr.BadRequest("invalid request body")
	}
	before, after, err := h.t.customers.AdjustOpening(c.Request().Context(), id, strings.TrimSpace(req.Opening))
	if err != nil {
		return err
	}
	h.audit(c, audit.ActionUpdate, "customer", strconv.FormatInt(id, 10), openingAuditDetail(before.OpeningUnlinked, after.OpeningUnlinked, req.Note))
	return c.NoContent(http.StatusNoContent)
}

// AdminCustomerPay collects a credit repayment: cash
// into a locker or open till; card / online into the named card / bank account.
// The payment and the money move commit together.
func (h *handlers) AdminCustomerPay(c echo.Context) error {
	id, err := pathID(c)
	if err != nil {
		return err
	}
	var req CustomerPayRequest
	if err := c.Bind(&req); err != nil {
		return apperr.BadRequest("invalid request body")
	}
	ctx := c.Request().Context()
	if tender, ok := paymentTender(req.Method); ok {
		return h.adminPluginPay(c, id, req, tender)
	}
	if req.Method == "cheque" {
		cu, err := h.t.customers.Get(ctx, id)
		if err != nil {
			return err
		}
		in := customers.PaymentInput{Reference: optStr(req.Reference), Note: optStr(req.Note), ApplyToOpening: req.OldDebtFirst, ClientRef: strings.TrimSpace(req.ClientRef)}
		res, err := h.customerChequePay(ctx, id, cu.Name, req.Cheques, in, middleware.CurrentUserID(c))
		if err != nil {
			return err
		}
		if !res.Again { // a repeated send logs nothing new (CUST-16)
			h.audit(c, audit.ActionPayment, "customer", strconv.FormatInt(id, 10), "credit payment "+dec2(res.Amount)+" by "+chequeCount(len(req.Cheques)))
		}
		return c.JSON(http.StatusCreated, CreditPaymentResult{PaymentID: res.PaymentID, ReceiptNo: res.ReceiptNo, BalanceAfter: dec2(res.BalanceAfter)})
	}
	method, ok := normSupplierMethod(req.Method)
	if !ok {
		return apperr.Validation("invalid payment method")
	}
	var dest cashflow.Location
	if method == "cash" {
		dest, err = h.cashPlace(ctx, req.Source, "goes into")
	} else {
		dest, err = parseLocation(req.Source)
	}
	if err != nil {
		return err
	}
	if method != "cash" && dest.Kind == cashflow.KindTill {
		return apperr.Validation("a " + method + " payment lands in a card or bank account, not a till")
	}
	in := customers.PaymentInput{Amount: strings.TrimSpace(req.Amount), Method: method, Reference: optStr(req.Reference), Note: optStr(req.Note),
		ApplyToOpening: req.OldDebtFirst, ClientRef: strings.TrimSpace(req.ClientRef)}
	if method != "cash" && dest.Kind == cashflow.KindLocker {
		in.AccountID = dest.ID // RecordPaymentTx refuses card/online with none
	}
	if err := c.Validate(&in); err != nil {
		return err
	}
	cu, err := h.t.customers.Get(ctx, id)
	if err != nil {
		return err
	}
	userID := middleware.CurrentUserID(c)
	var res *customers.PaymentResult
	err = appdb.WithTx(ctx, h.d.DB, func(tx *sqlx.Tx) error {
		if err := tillFirst(ctx, tx, dest); err != nil {
			return err
		}
		var err error
		if res, err = h.t.customers.RecordPaymentTx(ctx, tx, id, in, userID); err != nil || res.Again {
			return err
		}
		mv := cashflow.MoveInput{From: cashflow.External(), To: dest, Amount: res.Amount, Reason: "credit collected: " + cu.Name,
			ReceiptKind: "customer_payment", Party: cu.Name, Ref: &cashflow.Ref{Kind: "customer_payment", ID: res.PaymentID}, ActorID: userID}
		if method != "cash" { // AccountLocationTx is the trust boundary for a non-cash account
			if mv.To, err = cashflow.AccountLocationTx(ctx, tx, in.AccountID, method); err != nil {
				return err
			}
			mv.LockerKind = "payment"
		}
		_, err = h.d.Cashflow.MoveTx(ctx, tx, mv)
		return err
	})
	if err != nil {
		return err
	}
	if !res.Again { // a repeated send logs nothing new and leaves the drawer shut (CUST-16)
		h.audit(c, audit.ActionPayment, "customer", strconv.FormatInt(id, 10), "credit payment "+in.Amount)
		if dest.Kind == cashflow.KindTill {
			h.d.KickDrawer(ctx)
		}
	}
	return c.JSON(http.StatusCreated, CreditPaymentResult{PaymentID: res.PaymentID, ReceiptNo: res.ReceiptNo, BalanceAfter: dec2(res.BalanceAfter)})
}

// adminPluginPay takes a repayment by a plugin tender (e.g. into a device's
// float): the payment row and the plugin's booking commit together.
func (h *handlers) adminPluginPay(c echo.Context, id int64, req CustomerPayRequest, tender plugin.TenderMethod) error {
	ctx := c.Request().Context()
	in := customers.PaymentInput{Amount: strings.TrimSpace(req.Amount), Method: tender.Value, Reference: optStr(req.Reference),
		Note: optStr(req.Note), ApplyToOpening: req.OldDebtFirst, Plugin: true, ClientRef: strings.TrimSpace(req.ClientRef)}
	if err := c.Validate(&in); err != nil {
		return err
	}
	userID := middleware.CurrentUserID(c)
	var res *customers.PaymentResult
	err := appdb.WithTx(ctx, h.d.DB, func(tx *sqlx.Tx) error {
		var err error
		if res, err = h.t.customers.RecordPaymentTx(ctx, tx, id, in, userID); err != nil || res.Again {
			return err
		}
		return tender.SettleTx(ctx, tx, plugin.TenderSettle{Amount: res.Amount, Meta: req.Meta, ActorID: userID, CustomerPaymentID: res.PaymentID, CustomerID: id})
	})
	if err != nil {
		return err
	}
	if !res.Again {
		h.audit(c, audit.ActionPayment, "customer", strconv.FormatInt(id, 10), "credit payment "+in.Amount+" by "+tender.Label)
	}
	return c.JSON(http.StatusCreated, CreditPaymentResult{PaymentID: res.PaymentID, ReceiptNo: res.ReceiptNo, BalanceAfter: dec2(res.BalanceAfter)})
}

// AdminCustomerRefund hands a customer's advance back in cash from a picked
// cash locker or open till, with a CR- refund receipt — the admin twin of the
// counter's advance refund.
func (h *handlers) AdminCustomerRefund(c echo.Context) error {
	id, err := pathID(c)
	if err != nil {
		return err
	}
	var req CustomerRefundRequest
	if err := c.Bind(&req); err != nil {
		return apperr.BadRequest("invalid request body")
	}
	ctx := c.Request().Context()
	src, err := h.cashPlace(ctx, req.Source, "comes from")
	if err != nil {
		return err
	}
	cu, err := h.t.customers.Get(ctx, id)
	if err != nil {
		return err
	}
	userID := middleware.CurrentUserID(c)
	var rec *cashflow.Receipt
	err = appdb.WithTx(ctx, h.d.DB, func(tx *sqlx.Tx) error {
		if err := tillFirst(ctx, tx, src); err != nil {
			return err
		}
		res, err := h.t.customers.RefundAdvanceTx(ctx, tx, id, strings.TrimSpace(req.Amount), userID)
		if err != nil {
			return err
		}
		rec, err = h.d.Cashflow.MoveTx(ctx, tx, cashflow.MoveInput{From: src, To: cashflow.External(), Amount: res.Amount,
			Reason: "advance refunded: " + cu.Name, ReceiptKind: "refund", Party: cu.Name,
			Ref: &cashflow.Ref{Kind: "customer_payment", ID: res.PaymentID}, ActorID: userID})
		return err
	})
	if err != nil {
		return err
	}
	h.audit(c, audit.ActionPayment, "customer", strconv.FormatInt(id, 10), "advance refunded "+dec2(rec.Amount)+" to "+cu.Name)
	if src.Kind == cashflow.KindTill {
		h.d.KickDrawer(ctx)
	}
	return c.JSON(http.StatusCreated, ReceiptRef{ReceiptID: &rec.ID})
}
