// Package settings manages the single-row shop configuration (id is always 1).
package settings

import (
	"context"
	"regexp"
	"slices"
	"strings"
	"time"

	"karots-suite/internal/apperr"
	"karots-suite/internal/db"
)

type Settings struct {
	ID             int     `db:"id"                json:"id"`
	ShopName       string  `db:"shop_name"         json:"shop_name"`
	ShopNameSi     *string `db:"shop_name_si"      json:"shop_name_si,omitempty"`
	Address        *string `db:"address"           json:"address,omitempty"`
	Phone          *string `db:"phone"             json:"phone,omitempty"`
	CurrencyCode   string  `db:"currency_code"     json:"currency_code"`
	CurrencySymbol string  `db:"currency_symbol"   json:"currency_symbol"`
	ReceiptFooter  *string `db:"receipt_footer"    json:"receipt_footer,omitempty"`
	// ReceiptThanks is the thank-you line under the footer; "" = each style's own wording.
	ReceiptThanks string `db:"receipt_thanks" json:"receipt_thanks"`
	// FreezeNewProducts: the shop is frozen, so new products start frozen (stock freeze).
	FreezeNewProducts bool    `db:"freeze_new_products" json:"freeze_new_products"`
	ReceiptWidth      string  `db:"receipt_width"     json:"receipt_width"`
	LogoURL           *string `db:"logo_url"          json:"logo_url,omitempty"`
	LogoData          string  `db:"logo_data"         json:"logo_data,omitempty"`
	TaxRegistered     bool    `db:"tax_registered"    json:"tax_registered"`
	TaxRegNo          *string `db:"tax_reg_no"        json:"tax_reg_no,omitempty"`
	LowStockAlerts    bool    `db:"low_stock_alerts"  json:"low_stock_alerts"`
	AskToPrint        bool    `db:"ask_to_print"      json:"ask_to_print"`
	// LabelPrintAs is the same switch for the label printer; LabelStyles the
	// Image-mode style per label kind (system user, Appearance).
	LabelPrintAs string      `db:"label_print_as" json:"label_print_as"`
	LabelStyles  LabelStyles `db:"label_styles"   json:"label_styles"`
	// SellLayouts is the Sell page's layout per screen size (system user, Appearance).
	SellLayouts SellLayouts `db:"sell_layouts" json:"sell_layouts"`
	// ProductForm: the product form's hidden fields and new-product defaults (FORM-1).
	ProductForm           ProductForm `db:"product_form" json:"product_form"`
	ForcePinChange        bool        `db:"force_pin_change"          json:"force_pin_change"`
	AllowCashierPinChange bool        `db:"allow_cashier_pin_change"  json:"allow_cashier_pin_change"`
	DefaultSaleType       string      `db:"default_sale_type" json:"default_sale_type"`
	ReceiptPrinter        string      `db:"receipt_printer"   json:"receipt_printer"`
	LabelPrinter          string      `db:"label_printer"     json:"label_printer"`
	LabelWidthMM          int         `db:"label_width_mm"    json:"label_width_mm"`
	LabelHeightMM         int         `db:"label_height_mm"   json:"label_height_mm"`
	LabelGapMM            int         `db:"label_gap_mm"      json:"label_gap_mm"`
	LabelNameLines        int         `db:"label_name_lines"   json:"label_name_lines"`
	LabelBottomLines      int         `db:"label_bottom_lines" json:"label_bottom_lines"`
	LabelNameFont         string      `db:"label_name_font"    json:"label_name_font"`
	LabelBottomFont       string      `db:"label_bottom_font"  json:"label_bottom_font"`
	LockTimeoutMinutes    int         `db:"lock_timeout_minutes" json:"lock_timeout_minutes"`
	StockTakeEnabled      bool        `db:"stock_take_enabled"   json:"stock_take_enabled"`
	OpenCashDrawer        bool        `db:"open_cash_drawer"  json:"open_cash_drawer"`
	DrawerKickPin         int         `db:"drawer_kick_pin"   json:"drawer_kick_pin"`
	// AllowUntrackedCash lets a till move cash without naming a locker (the money
	// leg then goes to External — untracked). When false, cash-OUT (withdraw /
	// close) must pick a locker; cash-IN (open / deposit) is never blocked.
	AllowUntrackedCash bool `db:"allow_untracked_cash" json:"allow_untracked_cash"`
	// DefaultLockerID pre-selects a locker in every till money-move. NULL = none.
	DefaultLockerID *int64 `db:"default_locker_id" json:"default_locker_id,omitempty"`
	// AllowContinueLastCount lets the Open Register dialog offer "Continue last"
	// (pre-fill from this cashier's last close). Turn off for a shared single
	// drawer so a stale carried-forward count can't be reused. Default true.
	AllowContinueLastCount bool `db:"allow_continue_last_count" json:"allow_continue_last_count"`
	// InstallID identifies this shop's install. The owner reads it to the
	// developer, who derives the support PIN from it — it is an identifier, not a
	// secret, so showing it is safe and is the whole point.
	InstallID string `db:"install_id" json:"install_id"`
	// Skin/ReceiptStyle are the system-user-locked appearance (see migration
	// 0068). Skin = the palette (light+dark); distinct from the per-device
	// light/dark mode. ReceiptStyle names the Image-mode receipt style (Classic
	// printing ignores it). Only the system-user panel writes these; the admin
	// Settings UPDATE never touches them.
	Skin         string `db:"skin"          json:"skin"`
	ReceiptStyle string `db:"receipt_style" json:"receipt_style"`
	// ReceiptTextSize is the slips' text size in percent (ReceiptTextSizes).
	ReceiptTextSize int    `db:"receipt_text_size" json:"receipt_text_size"`
	Density         string `db:"density"       json:"-"` // unused since receipt styles; kept for SELECT *
	// SkinCustom is a brand hex (e.g. "#7c3aed") used when Skin == "custom"; the
	// full colour ramp is derived from it at render time. Blank otherwise.
	SkinCustom string `db:"skin_custom" json:"skin_custom"`
	// SkinRadius is the custom skin's card shape (sharp|rounded|round).
	SkinRadius string    `db:"skin_radius" json:"skin_radius"`
	UpdatedAt  time.Time `db:"updated_at" json:"updated_at"`
	// Auto reorder levels: the supplier rhythm when nothing is known, the safety
	// margin, and when the nightly run last finished (nil = never).
	ReorderDefaultDays int        `db:"reorder_default_days" json:"reorder_default_days"`
	ReorderSafetyDays  int        `db:"reorder_safety_days"  json:"reorder_safety_days"`
	ReorderRanAt       *time.Time `db:"reorder_ran_at"       json:"-"`
	// ExpiryWarnDays: lots warn this many days before expiry, unless their supplier has its own.
	ExpiryWarnDays int `db:"expiry_warn_days" json:"expiry_warn_days"`
	// CustomerOverdueDays: a customer's debt is overdue past this many days, unless they have their own; 0 = never (CUST-19).
	CustomerOverdueDays int `db:"customer_overdue_days" json:"customer_overdue_days"`
	// BlindShowDifference: a blind cashier sees over / short once their count is saved (DRAW-22).
	BlindShowDifference bool `db:"blind_show_difference" json:"blind_show_difference"`
}

// Known appearance values. Anything else falls back to the first (default) so a
// bad or blank value never renders blank.
var (
	Skins         = []string{"studio", "night", "bazaar", "lagoon", "catppuccin", "gruvbox", "nord", "dracula", "tokyonight", "rosepine", "solarized", "everforest", "kanagawa", "synthwave", "monokai", "shadesofpurple", "cobalt2", "ayu", "mango", "pop", "aurora", "neumorph"}
	ReceiptStyles = []string{"classic", "bold", "minimal", "ticket", "poster", "grid", "stamp", "elegant", "cards", "sections", "compact"}
	Radii         = []string{"sharp", "rounded", "round"}
)

func ValidRadius(v string) string { return oneOf(v, Radii, "rounded") }

// hexColor matches #RGB or #RRGGBB (the two forms an <input type=color> and
// hand-typed values produce).
var hexColor = regexp.MustCompile(`^#(?:[0-9a-fA-F]{3}|[0-9a-fA-F]{6})$`)

// ValidHexColor returns the trimmed hex if it is a valid #RGB/#RRGGBB colour,
// else "". A blank custom colour is allowed (the skin falls back to default
// tokens), so callers treat "" as "no custom colour".
func ValidHexColor(v string) string {
	v = strings.TrimSpace(v)
	if v == "" || !hexColor.MatchString(v) {
		return ""
	}
	return v
}

func oneOf(v string, allowed []string, def string) string {
	for _, a := range allowed {
		if v == a {
			return v
		}
	}
	return def
}

// customSkin is a custom palette (palettes table): "custom-<id>".
var customSkin = regexp.MustCompile(`^custom-[1-9][0-9]{0,17}$`)

// ValidSkin/ValidReceiptStyle echo a known value or the default (an old
// modern / boxed receipt style reads as classic; an old "compact" was reset by migration 00034). A custom palette's
// skin passes as-is; whether the row exists is the caller's check.
func ValidSkin(v string) string {
	if customSkin.MatchString(v) {
		return v
	}
	return oneOf(v, Skins, "studio")
}
func ValidReceiptStyle(v string) string { return oneOf(v, ReceiptStyles, "classic") }

// ReceiptTextSizes are the slip text sizes a shop can pick, in percent.
var ReceiptTextSizes = []int{100, 115, 130}

// ValidReceiptTextSize echoes a known size or Normal (100).
func ValidReceiptTextSize(n int) int {
	if slices.Contains(ReceiptTextSizes, n) {
		return n
	}
	return 100
}

type UpdateInput struct {
	ShopName              string  `json:"shop_name"         form:"shop_name"         validate:"required,min=1,max=150"`
	ShopNameSi            *string `json:"shop_name_si"      form:"shop_name_si"`
	Address               *string `json:"address"           form:"address"`
	Phone                 *string `json:"phone"             form:"phone"             validate:"omitempty,max=15"`
	CurrencyCode          string  `json:"currency_code"     form:"currency_code"     validate:"required,max=10"`
	CurrencySymbol        string  `json:"currency_symbol"   form:"currency_symbol"   validate:"required,max=5"`
	LogoURL               *string `json:"logo_url"          form:"logo_url"`
	ReceiptFooter         *string `json:"receipt_footer"    form:"receipt_footer"`
	ReceiptThanks         string  `json:"receipt_thanks"    form:"receipt_thanks"    validate:"max=120"`
	ReceiptWidth          string  `json:"receipt_width"     form:"receipt_width"     validate:"required,oneof=80 58"`
	TaxRegistered         bool    `json:"tax_registered"    form:"tax_registered"`
	TaxRegNo              *string `json:"tax_reg_no"        form:"tax_reg_no"`
	LowStockAlerts        bool    `json:"low_stock_alerts"  form:"low_stock_alerts"`
	AskToPrint            bool    `json:"ask_to_print"      form:"ask_to_print"`
	LabelPrintAs          string  `json:"label_print_as"    form:"label_print_as"    validate:"omitempty,oneof=classic image"` // blank = classic
	ForcePinChange        bool    `json:"force_pin_change"         form:"force_pin_change"`
	AllowCashierPinChange bool    `json:"allow_cashier_pin_change" form:"allow_cashier_pin_change"`
	DefaultSaleType       string  `json:"default_sale_type" form:"default_sale_type" validate:"required,oneof=retail wholesale"`
	ReceiptPrinter        string  `json:"receipt_printer"   form:"receipt_printer"   validate:"omitempty,max=100"`
	LabelPrinter          string  `json:"label_printer"     form:"label_printer"     validate:"omitempty,max=100"`
	// *PrinterNet are the optional "network printer" text inputs (tcp://host:9100).
	// When non-empty they override the matching dropdown; merged in SettingsUpdate.
	// Not stored as separate columns.
	ReceiptPrinterNet  string `json:"-" form:"receipt_printer_net" validate:"omitempty,max=100"`
	LabelPrinterNet    string `json:"-" form:"label_printer_net"   validate:"omitempty,max=100"`
	LabelWidthMM       int    `json:"label_width_mm"    form:"label_width_mm"     validate:"omitempty,min=10,max=200"`
	LabelHeightMM      int    `json:"label_height_mm"   form:"label_height_mm"    validate:"omitempty,min=10,max=200"`
	LabelGapMM         int    `json:"label_gap_mm"      form:"label_gap_mm"       validate:"omitempty,min=0,max=20"`
	LabelNameLines     int    `json:"label_name_lines"   form:"label_name_lines"   validate:"omitempty,min=1,max=4"`
	LabelBottomLines   int    `json:"label_bottom_lines" form:"label_bottom_lines" validate:"omitempty,min=1,max=4"`
	LabelNameFont      string `json:"label_name_font"    form:"label_name_font"    validate:"omitempty,oneof=1 2 3 4"`
	LabelBottomFont    string `json:"label_bottom_font"  form:"label_bottom_font"  validate:"omitempty,oneof=1 2 3 4"`
	LockTimeoutMinutes int    `json:"lock_timeout_minutes" form:"lock_timeout_minutes" validate:"omitempty,min=0,max=1440"`
	StockTakeEnabled   bool   `json:"stock_take_enabled"   form:"stock_take_enabled"`
	OpenCashDrawer     bool   `json:"open_cash_drawer"     form:"open_cash_drawer"`
	DrawerKickPin      int    `json:"drawer_kick_pin"      form:"drawer_kick_pin" validate:"omitempty,oneof=0 1"`
	AllowUntrackedCash bool   `json:"allow_untracked_cash" form:"allow_untracked_cash"`
	// DefaultLockerID: 0 (blank select) means "no default" and is stored as NULL.
	DefaultLockerID        int64 `json:"default_locker_id"    form:"default_locker_id"`
	AllowContinueLastCount bool  `json:"allow_continue_last_count" form:"allow_continue_last_count"`
	ReorderDefaultDays     int   `json:"reorder_default_days" form:"reorder_default_days" validate:"min=1,max=90"`
	ReorderSafetyDays      int   `json:"reorder_safety_days"  form:"reorder_safety_days"  validate:"min=0,max=60"`
	ExpiryWarnDays         int   `json:"expiry_warn_days" form:"expiry_warn_days" validate:"min=0,max=730"`
	CustomerOverdueDays    int   `json:"customer_overdue_days" form:"customer_overdue_days" validate:"min=0,max=730"`
	BlindShowDifference    bool  `json:"blind_show_difference" form:"blind_show_difference"`
}

// LogoSrc returns the logo to use: the uploaded, self-contained image (works
// offline) when present, otherwise the URL. Empty means no logo.
func (s Settings) LogoSrc() string {
	if s.LogoData != "" {
		return s.LogoData
	}
	if s.LogoURL != nil {
		return *s.LogoURL
	}
	return ""
}

// nilIfEmptyStr normalizes a blank optional text input to NULL.
func nilIfEmptyStr(s *string) *string {
	if s == nil || *s == "" {
		return nil
	}
	return s
}

// nilIfZero maps a 0 id (the blank "— none —" select option) to a NULL FK.
func nilIfZero(id int64) *int64 {
	if id == 0 {
		return nil
	}
	return &id
}

type Repository struct{ db db.Queryer }

func NewRepository(q db.Queryer) *Repository { return &Repository{db: q} }

func (r *Repository) Get(ctx context.Context) (*Settings, error) {
	var s Settings
	err := r.db.GetContext(ctx, &s, `SELECT * FROM settings WHERE id = 1`)
	if err != nil {
		return nil, err
	}
	return &s, nil
}

func (r *Repository) Update(ctx context.Context, in UpdateInput) error {
	// Coalesce unset label dimensions to the standard 50x25mm sticker so a blank
	// form never stores a zero size.
	w, h, gap := in.LabelWidthMM, in.LabelHeightMM, in.LabelGapMM
	if w <= 0 {
		w = 50
	}
	if h <= 0 {
		h = 25
	}
	if gap < 0 {
		gap = 0
	}
	// Label text lines: 1–4, blank/0 → 1 (single line).
	nameLines, bottomLines := clampLabelLines(in.LabelNameLines), clampLabelLines(in.LabelBottomLines)
	// Label fonts: TSPL token 1–4, blank → today's default (top 2, bottom 3).
	nameFont, bottomFont := labelFont(in.LabelNameFont, "2"), labelFont(in.LabelBottomFont, "3")
	_, err := r.db.ExecContext(ctx, `
		UPDATE settings SET
			shop_name=$1, shop_name_si=$2, address=$3, phone=$4,
			currency_code=$5, currency_symbol=$6, receipt_footer=$7,
			tax_registered=$8, tax_reg_no=$9, low_stock_alerts=$10, default_sale_type=$11,
			logo_url=$12, receipt_width=$13,
			receipt_printer=$14, label_printer=$15,
			label_width_mm=$16, label_height_mm=$17, label_gap_mm=$18,
			ask_to_print=$19,
			force_pin_change=$20, allow_cashier_pin_change=$21,
			lock_timeout_minutes=$22, stock_take_enabled=$23,
			open_cash_drawer=$24, drawer_kick_pin=$25,
			allow_untracked_cash=$26, default_locker_id=$27,
			allow_continue_last_count=$28,
			label_name_lines=$29, label_bottom_lines=$30,
			label_name_font=$31, label_bottom_font=$32,
			reorder_default_days=$33, reorder_safety_days=$34,
			label_print_as=$35, expiry_warn_days=$36, receipt_thanks=$37,
			customer_overdue_days=$38, blind_show_difference=$39
		WHERE id = 1`,
		in.ShopName, in.ShopNameSi, in.Address, in.Phone,
		in.CurrencyCode, in.CurrencySymbol, in.ReceiptFooter,
		in.TaxRegistered, in.TaxRegNo, in.LowStockAlerts, in.DefaultSaleType,
		nilIfEmptyStr(in.LogoURL), in.ReceiptWidth,
		in.ReceiptPrinter, in.LabelPrinter, w, h, gap,
		in.AskToPrint,
		in.ForcePinChange, in.AllowCashierPinChange,
		in.LockTimeoutMinutes, in.StockTakeEnabled,
		in.OpenCashDrawer, in.DrawerKickPin,
		in.AllowUntrackedCash, nilIfZero(in.DefaultLockerID),
		in.AllowContinueLastCount,
		nameLines, bottomLines,
		nameFont, bottomFont,
		in.ReorderDefaultDays, in.ReorderSafetyDays,
		in.LabelPrintAs, in.ExpiryWarnDays, strings.TrimSpace(in.ReceiptThanks),
		in.CustomerOverdueDays, in.BlindShowDifference)
	return err
}

// clampLabelLines bounds a label text-slot line count to 1–4, defaulting
// blank/0 to a single line.
func clampLabelLines(n int) int {
	if n < 1 {
		return 1
	}
	if n > 4 {
		return 4
	}
	return n
}

// labelFont validates a label font token (TSPL built-in 1–4), defaulting
// blank/unknown to def.
func labelFont(v, def string) string {
	switch v {
	case "1", "2", "3", "4":
		return v
	default:
		return def
	}
}

// SetLogoData stores (or clears) the uploaded logo data URI without touching the
// other settings. Used by the logo upload endpoint.
func (r *Repository) SetLogoData(ctx context.Context, dataURI string) error {
	_, err := r.db.ExecContext(ctx, `UPDATE settings SET logo_data=$1 WHERE id = 1`, dataURI)
	return err
}

// SetAppearance writes the appearance columns. Callers pass already-
// validated values (see ValidSkin/ValidReceiptStyle).
func (r *Repository) SetAppearance(ctx context.Context, skin, receiptStyle, skinCustom, skinRadius string, labelStyles LabelStyles) error {
	_, err := r.db.ExecContext(ctx,
		`UPDATE settings SET skin=$1, receipt_style=$2, skin_custom=$3, skin_radius=$4, label_styles=$5 WHERE id = 1`,
		skin, receiptStyle, skinCustom, skinRadius, labelStyles)
	return err
}

// SetReceiptTextSize writes the slips' text size (already validated).
// SetSellLayouts replaces every screen size's Sell page layout.
func (r *Repository) SetSellLayouts(ctx context.Context, l SellLayouts) error {
	_, err := r.db.ExecContext(ctx, `UPDATE settings SET sell_layouts=$1 WHERE id = 1`, l)
	return err
}

func (r *Repository) SetReceiptTextSize(ctx context.Context, n int) error {
	_, err := r.db.ExecContext(ctx, `UPDATE settings SET receipt_text_size=$1 WHERE id = 1`, n)
	return err
}

// SetTillCash writes only the till's cash-move settings: the locker its
// dialogs pre-select (nil = none) and whether cash may leave untracked.
func (r *Repository) SetTillCash(ctx context.Context, defaultLockerID *int64, allowUntracked bool) error {
	_, err := r.db.ExecContext(ctx,
		`UPDATE settings SET default_locker_id=$1, allow_untracked_cash=$2 WHERE id = 1`, defaultLockerID, allowUntracked)
	return err
}

type Service struct{ repo *Repository }

func NewService(q db.Queryer) *Service { return &Service{repo: NewRepository(q)} }

// SetLogo saves an uploaded logo (data URI), or clears it when empty.
func (s *Service) SetLogo(ctx context.Context, dataURI string) error {
	if err := s.repo.SetLogoData(ctx, dataURI); err != nil {
		return apperr.Internal("failed to save logo", err)
	}
	return nil
}

func (s *Service) Get(ctx context.Context) (*Settings, error) {
	cfg, err := s.repo.Get(ctx)
	if err != nil {
		return nil, apperr.Internal("failed to load settings", err)
	}
	if p, ok := ctx.Value(machinePrintersKey{}).(machinePrinters); ok {
		if p.receipt != "" {
			cfg.ReceiptPrinter = p.receipt
		}
		if p.label != "" {
			cfg.LabelPrinter = p.label
		}
	}
	return cfg, nil
}

type machinePrintersKey struct{}
type machinePrinters struct{ receipt, label string }

// WithMachinePrinters makes Get answer with this machine's printers for the rest
// of the request, so every slip, label and drawer kick from it follows them.
func WithMachinePrinters(ctx context.Context, receipt, label string) context.Context {
	return context.WithValue(ctx, machinePrintersKey{}, machinePrinters{receipt, label})
}

// HasMachineReceiptPrinter reports whether the machine's receipt printer applies;
// it comes before a person's own.
func HasMachineReceiptPrinter(ctx context.Context) bool {
	p, ok := ctx.Value(machinePrintersKey{}).(machinePrinters)
	return ok && p.receipt != ""
}

// SetAppearance validates and stores the system-user-locked appearance. Unknown
// values fall back to the safe defaults rather than erroring, so a stale form
// can't brick the look.
// labelStyles is merged into the saved ones (MergeLabelStyles; nil = unchanged).
func (s *Service) SetAppearance(ctx context.Context, skin, receiptStyle, skinCustom, skinRadius string, labelStyles map[string]string) (*Settings, error) {
	cur, err := s.repo.Get(ctx)
	if err != nil {
		return nil, apperr.Internal("failed to load settings", err)
	}
	if err := s.repo.SetAppearance(ctx, ValidSkin(skin), ValidReceiptStyle(receiptStyle), ValidHexColor(skinCustom), ValidRadius(skinRadius),
		MergeLabelStyles(cur.LabelStyles, labelStyles)); err != nil {
		return nil, apperr.Internal("failed to update appearance", err)
	}
	return s.Get(ctx)
}

// SetSellLayouts checks and stores the Sell page layouts (the whole map: a size
// left out goes back to today's layout).
func (s *Service) SetSellLayouts(ctx context.Context, in map[string]SellLayout) (SellLayouts, error) {
	l, err := ValidSellLayouts(in)
	if err != nil {
		return nil, err
	}
	if err := s.repo.SetSellLayouts(ctx, l); err != nil {
		return nil, apperr.Internal("failed to update the Sell page layouts", err)
	}
	return l, nil
}

// SetReceiptTextSize stores the slips' text size; an unknown size is Normal.
func (s *Service) SetReceiptTextSize(ctx context.Context, n int) error {
	if err := s.repo.SetReceiptTextSize(ctx, ValidReceiptTextSize(n)); err != nil {
		return apperr.Internal("failed to update receipt text size", err)
	}
	return nil
}

// SetTillCash stores the till's default locker and untracked-cash toggle,
// leaving every other setting as it is.
func (s *Service) SetTillCash(ctx context.Context, defaultLockerID *int64, allowUntracked bool) error {
	if err := s.repo.SetTillCash(ctx, defaultLockerID, allowUntracked); err != nil {
		return apperr.Internal("failed to update till cash settings", err)
	}
	return nil
}

func (s *Service) Update(ctx context.Context, in UpdateInput) (*Settings, error) {
	if in.LabelPrintAs == "" { // callers older than the label switch (an old tab, -seed / -demo)
		in.LabelPrintAs = "classic"
	}
	if err := s.repo.Update(ctx, in); err != nil {
		return nil, apperr.Internal("failed to update settings", err)
	}
	return s.Get(ctx)
}
