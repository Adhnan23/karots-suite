package api

import "encoding/json"

// ---- Till: config ----

type TenderMethod struct {
	Value  string `json:"value"`
	Label  string `json:"label"`
	Hidden bool   `json:"hidden"` // not offered in the Pay picker; a plugin pre-fills it (TillApi.addTender)
	// OnPayments: also takes a customer's credit repayment (till CreditForm, admin Pay).
	OnPayments bool `json:"onPayments"`
}

// TillConfig is everything the till needs from settings + the user's flags,
// loaded once when the till opens.
type TillConfig struct {
	Symbol             string            `json:"symbol"`
	DefaultSaleType    string            `json:"defaultSaleType"` // "retail" | "wholesale"
	AskToPrint         bool              `json:"askToPrint"`
	HasFrozen          bool              `json:"hasFrozen,omitempty"` // some product's stock is frozen: the till shows the Frozen tab
	OpenCashDrawer     bool              `json:"openCashDrawer"`
	AllowUntrackedCash bool              `json:"allowUntrackedCash"`
	DefaultLockerID    int64             `json:"defaultLockerId"` // 0 = none
	AllowContinueLast  bool              `json:"allowContinueLast"`
	CanManageCredit    bool              `json:"canManageCredit"`
	CanHandleSuppliers bool              `json:"canHandleSuppliers"` // Suppliers + Expenses tabs
	CanSeeCost         bool              `json:"canSeeCost"`
	CanSeeLowStock     bool              `json:"canSeeLowStock"` // Low stock tab
	CanChangePin       bool              `json:"canChangePin"`
	SendsToCashier     bool              `json:"sendsToCashier"` // a sales person: Send to cashier instead of Pay
	IsManager          bool              `json:"isManager"`      // admin/manager: shows the Admin link
	TenderMethods      []TenderMethod    `json:"tenderMethods"`  // plugin tenders; core ones are fixed in the SPA
	LabelSize          string            `json:"labelSize"`      // the shop's default sticker, "WxH" mm
	Shop               ShopHeader        `json:"shop"`
	ReceiptWidth       string            `json:"receiptWidth"`    // "80" | "58" mm, the shop default
	ReceiptStyle       string            `json:"receiptStyle"`    // the saved Image-mode style (see Appearance)
	ReceiptTextSize    int               `json:"receiptTextSize"` // the slips' text size in percent (see Appearance)
	LabelPrintAs       string            `json:"labelPrintAs"`    // "classic" | "image"
	LabelStyles        map[string]string `json:"labelStyles"`     // Image-mode style per label kind; missing = classic
	// SellLayouts: the Sell page's layout per screen size "<w>x<h>" (Appearance); none = today's.
	SellLayouts map[string]SellLayout `json:"sellLayouts"`
	// The label text settings (Settings → Printers & labels): lines 1–4 and size "1"–"4" (XS–L)
	// for the first and second text.
	LabelFirstLines  int    `json:"labelFirstLines"`
	LabelSecondLines int    `json:"labelSecondLines"`
	LabelFirstSize   string `json:"labelFirstSize"`
	LabelSecondSize  string `json:"labelSecondSize"`
}

type ShopHeader struct {
	Name    string `json:"name"`
	Address string `json:"address"`
	Phone   string `json:"phone"`
	Footer  string `json:"footer"`
}

// ---- Till: catalog ----

type SaleSuggestion struct {
	DiscountType  string `json:"discountType"` // "fixed" | "percent"
	DiscountValue string `json:"discountValue"`
	Label         string `json:"label"`
	Prompt        string `json:"prompt"`
}

// TillProduct is one sellable card. Money and quantities are decimal strings.
type TillProduct struct {
	ID               int64  `json:"id"`
	Name             string `json:"name"`
	NameLocal        string `json:"nameLocal"` // Sinhala / Tamil name, "" = none
	Barcode          string `json:"barcode"`
	SellingPrice     string `json:"sellingPrice"`
	WholesalePrice   string `json:"wholesalePrice"`
	TaxRate          string `json:"taxRate"`
	StockQty         string `json:"stockQty"`
	UnitAbbr         string `json:"unitAbbr"`
	UnitAllowDecimal bool   `json:"unitAllowDecimal"`
	IsService        bool   `json:"isService"`
	StockFrozen      bool   `json:"stockFrozen,omitempty"` // sells without touching stock: never ask about it
	NotForSale       bool   `json:"notForSale,omitempty"`  // used in the shop: Sell never offers it (SALE-57)
	Inactive         bool   `json:"inactive,omitempty"`    // turned off: a weight sticker for it adds nothing (SALE-55)
	HasExpiry        bool   `json:"hasExpiry,omitempty"`   // tracks expiry: labels may print it (LBL-3)
	TrackSerial      bool   `json:"trackSerial"`
	WarrantyMonths   int    `json:"warrantyMonths"`
	// LowStock: on hand is at or below the product's reorder level (none set = never).
	LowStock bool   `json:"lowStock"`
	Emoji    string `json:"emoji"`
	Picture  string `json:"picture,omitempty"` // the product's picture address ("" = none, PIC-3)
	// A variant's family (VAR-18); IsFamily: this row IS the family (search, a menu card,
	// its barcode) — never a cart line: tapping it opens the variant picker. Its ID is -familyId.
	FamilyID   int64           `json:"familyId,omitempty"`
	IsFamily   bool            `json:"isFamily,omitempty"`
	OwnPrice   bool            `json:"ownPrice,omitempty"` // a variant keeping its own price (VAR-5)
	Badges     []string        `json:"badges"`
	Line       string          `json:"line,omitempty"` // a plugin's short line under the name, "" = none
	Suggestion *SaleSuggestion `json:"suggestion,omitempty"`
	// Packs: other ways to sell it (Card ×12), smallest first. ScannedPackID is
	// set on a barcode lookup when the code was a pack's (add that pack).
	Packs         []TillPack `json:"packs"`
	ScannedPackID int64      `json:"scannedPackId,omitempty"`
}

// TillPack prices "0.00": selling follows size × unit; wholesale follows selling.
type TillPack struct {
	ID             int64  `json:"id"`
	Name           string `json:"name"`
	Size           string `json:"size"`
	SellingPrice   string `json:"sellingPrice"`
	WholesalePrice string `json:"wholesalePrice"`
}

type ProductPage struct {
	Items []TillProduct `json:"items"`
	Total int           `json:"total"`
}

type TillGroup struct {
	ID          int64  `json:"id"`
	Name        string `json:"name"`
	Emoji       string `json:"emoji"`
	HasChildren bool   `json:"hasChildren"`
	ItemCount   int    `json:"itemCount"`
}

type GroupView struct {
	Group      TillGroup     `json:"group"`
	Breadcrumb []TillGroup   `json:"breadcrumb"`
	Children   []TillGroup   `json:"children"`
	Products   []TillProduct `json:"products"`
}

// Lot is one live stock batch. ExpiryDate/ReceivedAt are YYYY-MM-DD ("" = none).
type Lot struct {
	BatchID      int64  `json:"batchId"`
	BatchNo      string `json:"batchNo"`
	ExpiryDate   string `json:"expiryDate"`
	QtyRemaining string `json:"qtyRemaining"`
	Price        string `json:"price"`
	ReceivedAt   string `json:"receivedAt"`
	Recalled     bool   `json:"recalled"` // the supplier recalled it and the shop stopped selling it
}

type DetailRow struct {
	Label string `json:"label"`
	Value string `json:"value"`
}

// ProductDetail feeds the ⓘ popup. Cost fields are empty unless ShowCost.
type ProductDetail struct {
	ID           int64       `json:"id"`
	Name         string      `json:"name"`
	Category     string      `json:"category"`
	Barcode      string      `json:"barcode"`
	Unit         string      `json:"unit"`
	SellingPrice string      `json:"sellingPrice"`
	StockQty     string      `json:"stockQty"`
	Warranty     string      `json:"warranty"`
	ShowCost     bool        `json:"showCost"`
	CostPrice    string      `json:"costPrice"`
	MarginPct    string      `json:"marginPct"`
	Rows         []DetailRow `json:"rows"`
}

type Unit struct {
	ID           int64  `json:"id"`
	Name         string `json:"name"`
	Abbreviation string `json:"abbreviation"`
	AllowDecimal bool   `json:"allowDecimal"`
	IsDefault    bool   `json:"isDefault"` // the unit new products start with
}

// ---- Till: customers ----

// TillCustomer: Outstanding > 0 means they owe the shop; < 0 is an advance the
// shop holds for them.
type TillCustomer struct {
	ID          int64  `json:"id"`
	Name        string `json:"name"`
	Phone       string `json:"phone"`
	CreditLimit string `json:"creditLimit"`
	Outstanding string `json:"outstanding"`
}

type CustomerCreateRequest struct {
	Name        string `json:"name"`
	Phone       string `json:"phone"`
	CreditLimit string `json:"creditLimit"`
}

type CustomerCreated struct {
	Customer TillCustomer `json:"customer"`
	Existed  bool         `json:"existed"` // phone matched an existing customer; that one is returned
}

type CreditLimitRequest struct {
	CreditLimit string `json:"creditLimit"`
}

// ---- Till: quick item / write-off ----

type QuickItemRequest struct {
	Name    string                     `json:"name"`
	Price   string                     `json:"price"`
	Qty     string                     `json:"qty"`
	Barcode string                     `json:"barcode"`
	UnitID  int64                      `json:"unitId"`
	Extra   map[string]json.RawMessage `json:"extra,omitempty" tstype:"{ [key: string]: unknown }"` // plugins' data, as on the product form
}

// TillBarcodeRequest gives an existing product the code just scanned at the
// till (one item, several barcodes).
type TillBarcodeRequest struct {
	Barcode string `json:"barcode"`
	Source  string `json:"source,omitempty"` // "receive" from a delivery, else the till
}

type GeneratedBarcode struct {
	Barcode string `json:"barcode"`
}

// WriteOffRequest removes a lot from stock as damage at the till (the expired-lot
// prompt's "Write off" button).
type WriteOffRequest struct {
	ProductID int64  `json:"productId"`
	BatchID   int64  `json:"batchId"`
	Quantity  string `json:"quantity"`
	Note      string `json:"note"`
	Reason    string `json:"reason"`              // damage (default) | own_use | staff — decides the P&L line
	FromShelf bool   `json:"fromShelf,omitempty"` // frozen product: it came off the uncounted shelf (stock unchanged)
}

// SlipPreview is a slip as the paper shows it: any slip print endpoint answers
// ?preview=1 with this instead of printing. Decoded from the exact ESC/POS bytes
// the printer would get (escpos.Preview), so the screen can't drift from paper.
type SlipPreview struct {
	Width   string     `json:"width"`   // "58" | "80"
	Columns int        `json:"columns"` // Font A characters per line
	Dots    int        `json:"dots"`    // print head width; a raster's share of the line
	Lines   []SlipLine `json:"lines"`
}

type SlipLine struct {
	Text      string `json:"text"`
	Align     string `json:"align"` // left | center | right
	Bold      bool   `json:"bold"`
	Wide      bool   `json:"wide"`  // double width
	Tall      bool   `json:"tall"`  // double height
	Small     bool   `json:"small"` // Font B
	Image     string `json:"image,omitempty"`
	ImageDots int    `json:"imageDots,omitempty"`
}

// TillFamily is the variant picker's data (VAR-18): the levels to pick one at a
// time and every live variant as a till product, with its value at each level.
type TillFamily struct {
	ID       int64         `json:"id"`
	Name     string        `json:"name"`
	Levels   []FamilyLevel `json:"levels"`
	Variants []TillVariant `json:"variants"`
}

type TillVariant struct {
	ValueIDs []int64     `json:"valueIds"`
	Product  TillProduct `json:"product"`
}
