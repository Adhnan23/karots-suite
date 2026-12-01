package api

import "encoding/json"

// ---- Till counter operations (M1b): shared ----

// CounterMoneyRequest is the cash side of a counter action (expense, supplier
// payment…): where the cash comes from. LockerID 0 = the cashier's own drawer.
type CounterMoneyRequest struct {
	LockerID        int64 `json:"lockerId"`
	DeferDrawerKick bool  `json:"deferDrawerKick"` // auto-print folds the pulse into the slip job
}

// ---- Expenses ----

type ServiceOption struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

type CounterExpense struct {
	ID          int64  `json:"id"`
	Category    string `json:"category"`
	Amount      string `json:"amount"`
	Description string `json:"description"`
	ServiceName string `json:"serviceName"`
	PaidByName  string `json:"paidByName"`
	CreatedAt   string `json:"createdAt"`
}

// ExpensesPage is the Expenses tab: category suggestions, services a cost can be
// tagged to, and today's expenses.
type ExpensesPage struct {
	Categories []string         `json:"categories"`
	Services   []ServiceOption  `json:"services"`
	Today      []CounterExpense `json:"today"`
}

type ExpenseRequest struct {
	CounterMoneyRequest `tstype:",extends"`
	Category            string       `json:"category"`
	Amount              string       `json:"amount"`
	Description         string       `json:"description"`
	ServiceProductID    int64        `json:"serviceProductId"`
	Method              string       `json:"method,omitempty"`  // "" = cash from the drawer / LockerID; cheque = Cheques
	Cheques             []ChequeLine `json:"cheques,omitempty"` // Method cheque: adding up to Amount
}

// ---- Convert ----

// ConversionRow is one "break a pack" recipe: 1 From = Ratio × To.
type ConversionRow struct {
	ID        int64  `json:"id"`
	FromID    int64  `json:"fromId"`
	ToID      int64  `json:"toId"`
	FromName  string `json:"fromName"`
	ToName    string `json:"toName"`
	FromUnit  string `json:"fromUnit"`
	ToUnit    string `json:"toUnit"`
	Ratio     string `json:"ratio"`
	FromStock string `json:"fromStock"`
	ToStock   string `json:"toStock"`
	AskWhere  bool   `json:"askWhere,omitempty"` // only the loose side is frozen: ask out for sale or into storage
	Note      string `json:"note"`
}

type RunConversionRequest struct {
	Quantity string `json:"quantity"` // source units to convert
	// IntoStock: the destination is frozen and the pieces went into storage
	// (counted); false = put out for sale (not counted while frozen).
	IntoStock bool `json:"intoStock,omitempty"`
	// ToQty is what was really weighed out; blank = quantity × ratio. The
	// bags' cost spreads over it.
	ToQty string `json:"toQty,omitempty"`
}

// ---- Labels ----

// LabelRequest prints Count copies of one sticker. ProductID fills a blank Code
// from the product (its barcode, else SKU<id>); Size "" = the shop default.
type LabelRequest struct {
	ProductID int64  `json:"productId"`
	Code      string `json:"code"`
	Format    string `json:"format"` // CODE128 (default) | EAN13 | EAN8 | UPC | CODE39
	Top       string `json:"top"`
	Bottom    string `json:"bottom"`
	Count     int    `json:"count"`
	Size      string `json:"size"` // "WxH" mm
	// Which field the first / second text is ("name" | "price" | "f:<label>" | "free" | "none"):
	// only Image-mode styles read it (a price is drawn as a price wherever it lands).
	TopKey    string `json:"topKey,omitempty" tstype:",optional"`
	BottomKey string `json:"bottomKey,omitempty" tstype:",optional"`
	// Look overrides the saved lines / sizes — Settings previews its unsaved choices.
	Look *LabelLook `json:"look,omitempty" tstype:",optional"`
}

// LabelLook is a label's first / second text lines (1–4) and size ("1"–"4" = XS–L).
type LabelLook struct {
	FirstLines  int    `json:"firstLines"`
	SecondLines int    `json:"secondLines"`
	FirstSize   string `json:"firstSize"`
	SecondSize  string `json:"secondSize"`
}

// TextLabelRequest prints a text-only label (no barcode) on the label printer —
// e.g. a plugin's dose sticker. Lines print top-down, left-aligned, wrapped.
type TextLabelRequest struct {
	Lines []string `json:"lines"`
	Count int      `json:"count"`
	Size  string   `json:"size"` // "WxH" mm; blank = the shop's label size
}

// LabelLayout is where the printer puts everything on one label (dots, 8/mm,
// top-left origin) — the preview draws exactly this.
type LabelLayout struct {
	WidthMM    int          `json:"widthMm"`
	HeightMM   int          `json:"heightMm"`
	WidthDots  int          `json:"widthDots"`
	HeightDots int          `json:"heightDots"`
	Texts      []LabelText  `json:"texts"`
	Barcode    LabelBarcode `json:"barcode"`
	Cut        bool         `json:"cut"` // a text label's lines didn't all fit
}

type LabelText struct {
	X      int    `json:"x"`
	Y      int    `json:"y"`
	CharW  int    `json:"charW"`
	GlyphH int    `json:"glyphH"`
	Value  string `json:"value"`
}

type LabelBarcode struct {
	X         int    `json:"x"`
	Y         int    `json:"y"`
	Height    int    `json:"height"`
	Narrow    int    `json:"narrow"`
	Format    string `json:"format"` // as requested ("" = CODE128)
	Code      string `json:"code"`
	ReadableH int    `json:"readableH"`
}

type AssignBarcodeRequest struct {
	Barcode string `json:"barcode"`
}

// ---- Sales lookup (Returns, Receipts) ----

type SaleSummary struct {
	ID           int64  `json:"id"`
	ReceiptNo    string `json:"receiptNo"`
	CreatedAt    string `json:"createdAt"`
	CustomerName string `json:"customerName"`
	CashierName  string `json:"cashierName"`
	Total        string `json:"total"`
	Status       string `json:"status"` // completed | partially_returned | returned | …
}

type SaleLine struct {
	ID          int64  `json:"id"` // sale_item id
	Name        string `json:"name"`
	UnitAbbr    string `json:"unitAbbr"`
	Quantity    string `json:"quantity"`
	ReturnedQty string `json:"returnedQty"`
	UnitPrice   string `json:"unitPrice"`
	Subtotal    string `json:"subtotal"`   // line net (after line discount)
	RefundUnit  string `json:"refundUnit"` // what one unit was paid (paid / qty, 2dp), for display
	Paid        string `json:"paid"`       // what the whole line was paid: net shared down by the bill discount
	RefundLeft  string `json:"refundLeft"` // paid minus earlier refunds: what returning the rest refunds
	IsService   bool   `json:"isService"`  // never returnable
	Group       int    `json:"group"`      // line group number in the sale, 0 = a plain line
	GroupLabel  string `json:"groupLabel"`
	GroupSets   string `json:"groupSets"`
	PackLabel   string `json:"packLabel"` // the split sold ("1 Card + 2"), "" = none
}

type SalePayment struct {
	Method string `json:"method"`
	Amount string `json:"amount"`
	// A cheque line's cheque ("" for other methods).
	ChequeBank   string `json:"chequeBank,omitempty"`
	ChequeNumber string `json:"chequeNumber,omitempty"`
	ChequeDate   string `json:"chequeDate,omitempty"`
	ChequeStatus string `json:"chequeStatus,omitempty"` // pending | cleared | bounced | cancelled
}

type SaleView struct {
	SaleSummary `tstype:",extends"`
	CustomerID  int64         `json:"customerId"` // 0 = walk-in
	Subtotal    string        `json:"subtotal"`
	Discount    string        `json:"discount"`
	Tax         string        `json:"tax"`
	PaidAmount  string        `json:"paidAmount"`
	ChangeGiven string        `json:"changeGiven"`
	OwedOnSale  string        `json:"owedOnSale"` // total − paid − earlier returns' credit when a customer is on it; a return clears this first
	Lines       []SaleLine    `json:"lines"`
	Payments    []SalePayment `json:"payments"`
	// Flags are what an admin should look at (a sale taken, not refused).
	Flags  []SaleFlag `json:"flags"`
	RungAt string     `json:"rungAt,omitempty"` // when it was rung, if not when it counts
	// TillSource is the money source of the open till that took it ("" once
	// that till is closed): where a refund comes from by default.
	TillSource string `json:"tillSource"`
	// Warranty is only on a till's own copy of a sale (RecentSales): it lets a swap be
	// looked up with the PC off.
	Warranty *SaleWarranty `json:"warranty,omitempty"`
}

// SaleWarranty is what a sale's warranty looks like, as the Warranty tab shows it.
type SaleWarranty struct {
	Units   []WarrantyUnitRow    `json:"units"`
	Receipt *WarrantyReceiptView `json:"receipt,omitempty"`
}

type SaleFlag struct {
	Kind      string `json:"kind"` // price | oversold | over_limit | lookalike | late | clock | inactive_user | customer_disabled | …
	Note      string `json:"note"`
	CreatedAt string `json:"createdAt"`
}

// ---- Returns ----

type ReturnLine struct {
	SaleItemID  int64  `json:"saleItemId"`
	Quantity    string `json:"quantity"`
	Disposition string `json:"disposition"` // restock (default) | damage
	// Plugin is what plugin Returns fields set for this line, by plugin key
	// (slots.returnLineFields); each plugin's return hook reads its own key.
	Plugin map[string]any `json:"plugin,omitempty"`
}

type ReturnRequest struct {
	Reason          string       `json:"reason"`
	Lines           []ReturnLine `json:"lines"`
	DeferDrawerKick bool         `json:"deferDrawerKick"`
	// ChequeBack: the sale's cheque hasn't cleared and goes back to the customer
	// (cancelled) instead of cash out of the drawer (RET-17).
	ChequeBack bool `json:"chequeBack"`
}

type ReturnResult struct {
	CashRefund string `json:"cashRefund"`
}

// ---- Credit ----

type CreditPaymentRequest struct {
	Note            string            `json:"note"`
	Amount          string            `json:"amount"`
	Method          string            `json:"method"`    // cash | card | online | a plugin tender
	AccountID       int64             `json:"accountId"` // card/bank locker the money lands in
	Reference       string            `json:"reference"`
	DeferDrawerKick bool              `json:"deferDrawerKick"`
	Meta            map[string]string `json:"meta,omitempty"`    // a plugin tender's detail (slots.tillTenders)
	Cheques         []ChequeLine      `json:"cheques,omitempty"` // Method cheque: the amount is their total
	// ClientRef is this Pay's one-time reference: sent again, the first payment
	// comes back and nothing is booked twice (CUST-16).
	ClientRef string `json:"clientRef,omitempty"`
}

type CreditPaymentResult struct {
	PaymentID    int64  `json:"paymentId"` // for the debt slip
	ReceiptNo    string `json:"receiptNo"`
	BalanceAfter string `json:"balanceAfter"`
}

type AdvanceRefundRequest struct {
	Amount          string `json:"amount"`
	DeferDrawerKick bool   `json:"deferDrawerKick"`
}

// ---- Receipts hub ----

type MoneyReceiptRow struct {
	ID        int64  `json:"id"`
	ReceiptNo string `json:"receiptNo"`
	Kind      string `json:"kind"`
	KindLabel string `json:"kindLabel"`
	FromLabel string `json:"fromLabel"`
	ToLabel   string `json:"toLabel"`
	Party     string `json:"party"`
	Amount    string `json:"amount"`
	Note      string `json:"note"`
	CreatedAt string `json:"createdAt"`
	CreatedBy string `json:"createdBy"`
	RefKind   string `json:"refKind"` // the record it was for: expense | sale | supplier_payment | … ("" = none)
	RefID     int64  `json:"refId"`
}

type DebtReceiptRow struct {
	ID            int64  `json:"id"`
	ReceiptNo     string `json:"receiptNo"`
	CreatedAt     string `json:"createdAt"`
	CustomerName  string `json:"customerName"`
	CustomerPhone string `json:"customerPhone"`
	Amount        string `json:"amount"`
	Method        string `json:"method"`
	BalanceBefore string `json:"balanceBefore"` // "" = not recorded
	BalanceAfter  string `json:"balanceAfter"`
	CashierName   string `json:"cashierName"`
}

// ---- Z report (day-end for one drawer session) ----

type ZMethod struct {
	Method string `json:"method"`
	Amount string `json:"amount"`
}

type ZMove struct {
	At     string `json:"at"`
	Type   string `json:"type"` // opening | sale | credit_payment | withdrawal | expense | pay_in | …
	Reason string `json:"reason"`
	Amount string `json:"amount"`
}

type ZFloatItem struct {
	Name    string `json:"name"`
	Balance string `json:"balance"`
}

type ZFloatGroup struct {
	Group string       `json:"group"`
	Items []ZFloatItem `json:"items"`
	Total string       `json:"total"`
}

type ZReport struct {
	SessionID    int64         `json:"sessionId"`
	CashierName  string        `json:"cashierName"`
	OpenedAt     string        `json:"openedAt"`
	ClosedAt     string        `json:"closedAt"` // "" = still open (an X read)
	OpeningCash  string        `json:"openingCash"`
	ExpectedCash string        `json:"expectedCash"` // "" until closed
	ClosingCash  string        `json:"closingCash"`
	Difference   string        `json:"difference"`
	SalesCount   int           `json:"salesCount"`
	Gross        string        `json:"gross"`
	Discount     string        `json:"discount"`
	Returns      string        `json:"returns"`
	Net          string        `json:"net"`
	ByMethod     []ZMethod     `json:"byMethod"`
	Moves        []ZMove       `json:"moves"`
	Floats       []ZFloatGroup `json:"floats"` // plugin money locations (M7)
}

// ---- Suppliers at the counter ----

type SupplierRow struct {
	ID         int64  `json:"id"`
	Name       string `json:"name"`
	Phone      string `json:"phone"`
	Contact    string `json:"contact"`
	Owed       string `json:"owed"`    // what the shop owes them (negative = they hold our advance)
	OldDebt    string `json:"oldDebt"` // opening balance not tied to an invoice
	CreditDays int    `json:"creditDays"`
}

type SupplierInvoice struct {
	ID        int64  `json:"id"`
	InvoiceNo string `json:"invoiceNo"`
	Date      string `json:"date"`
	DueDate   string `json:"dueDate"` // "" = none
	Total     string `json:"total"`
	Balance   string `json:"balance"`
}

type SupplierOrder struct {
	ID    int64  `json:"id"`
	Date  string `json:"date"`
	Total string `json:"total"`
	Notes string `json:"notes"`
}

type SupplierView struct {
	SupplierRow `tstype:",extends"`
	Invoices    []SupplierInvoice `json:"invoices"` // open, oldest first
	Orders      []SupplierOrder   `json:"orders"`   // drafts waiting to be received
}

// SupplierPayRequest pays one amount, spread by the forked waterfall:
// Mode "pay" = open invoices oldest-first, "old" = old debt first; the rest is an advance.
type SupplierPayRequest struct {
	CounterMoneyRequest `tstype:",extends"`
	Amount              string       `json:"amount"`
	Mode                string       `json:"mode"`
	Method              string       `json:"method"` // cash | card | online | cheque
	Reference           string       `json:"reference"`
	Note                string       `json:"note"`
	Cheques             []ChequeLine `json:"cheques,omitempty"` // Method cheque: drawn on bank places, adding up to Amount
}

// SupplierRefundRequest takes money back from a supplier (into the drawer or a locker).
type SupplierRefundRequest struct {
	CounterMoneyRequest `tstype:",extends"`
	Amount              string `json:"amount"`
	Method              string `json:"method"`
	Reference           string `json:"reference"`
	Note                string `json:"note"`
}

// ---- Receiving stock and orders at the counter ----

type StockLine struct {
	ProductID    int64  `json:"productId"`
	Name         string `json:"name"`
	Ordered      string `json:"ordered"` // on an order; "" for walk-in deliveries
	Quantity     string `json:"quantity"`
	FreeQty      string `json:"freeQty"`
	CostPrice    string `json:"costPrice"`
	SellingPrice string `json:"sellingPrice"`
	ExpiryDate   string `json:"expiryDate"`                                // YYYY-MM-DD or ""
	Discount     string `json:"discount"`                                  // what the supplier took off this line
	DiscountType string `json:"discountType"`                              // fixed = Rs per unit · percent = off qty × cost
	PackSize     string `json:"packSize"`                                  // > 1: qty, free, cost and a fixed discount are per pack ("" = units)
	OutOnArrival bool   `json:"outOnArrival,omitempty" tstype:",optional"` // a frozen product's line goes straight out of storage (walk-in only, STK-25)
	PriceFor     string `json:"priceFor,omitempty" tstype:",optional"`     // "family": a variant's new selling price is its whole family's (VAR-17)
}

type OrderView struct {
	ID           int64       `json:"id"`
	SupplierID   int64       `json:"supplierId"`
	SupplierName string      `json:"supplierName"`
	Date         string      `json:"date"`
	Status       string      `json:"status"` // draft until received
	Notes        string      `json:"notes"`
	Lines        []StockLine `json:"lines"`
}

// PayNow settles part of a delivery on the spot (clamped to what's owed on it).
type PayNow struct {
	Amount   string       `json:"amount"` // "" / 0 = all on credit
	Method   string       `json:"method"`
	LockerID int64        `json:"lockerId"`
	Cheques  []ChequeLine `json:"cheques,omitempty"` // Method cheque
}

type ReceiveRequest struct {
	InvoiceNo       string      `json:"invoiceNo"`
	Discount        string      `json:"discount"`     // whole-bill discount
	DiscountType    string      `json:"discountType"` // fixed = Rs off · percent = off the net after line discounts
	Notes           string      `json:"notes"`
	Lines           []StockLine `json:"lines"`
	KeepRemainder   bool        `json:"keepRemainder"` // against an order: the unreceived rest stays on order
	Pay             PayNow      `json:"pay"`
	DeferDrawerKick bool        `json:"deferDrawerKick"`
}

type ReceiveResult struct {
	PurchaseID int64  `json:"purchaseId"`
	Total      string `json:"total"`
	Paid       string `json:"paid"`
	ReceiptID  *int64 `json:"receiptId,omitempty"` // CR- slip when cash left the counter
}

type OrderRequest struct {
	WantedBy string      `json:"wantedBy"` // YYYY-MM-DD or "" (the order's expected date)
	Notes    string      `json:"notes"`
	Lines    []StockLine `json:"lines"`
}

type NewSupplierRequest struct {
	Name  string `json:"name"`
	Phone string `json:"phone"`
}

// IntakeProductRequest creates a product first met on a delivery (Wanted = while
// taking an order: prices are never taken from a quote).
type IntakeProductRequest struct {
	Name         string                     `json:"name"`
	Barcode      string                     `json:"barcode"`
	CostPrice    string                     `json:"costPrice"`
	SellingPrice string                     `json:"sellingPrice"`
	UnitID       int64                      `json:"unitId"`
	Wanted       bool                       `json:"wanted"`
	Extra        map[string]json.RawMessage `json:"extra,omitempty" tstype:"{ [key: string]: unknown }"` // plugins' data, as on the product form
}
