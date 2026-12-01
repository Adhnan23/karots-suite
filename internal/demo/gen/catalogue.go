package gen

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/shopspring/decimal"

	"karots-suite/internal/demo/shops"
	"karots-suite/internal/features/categories"
	"karots-suite/internal/features/families"
	"karots-suite/internal/features/customers"
	"karots-suite/internal/features/lockers"
	"karots-suite/internal/features/products"
	"karots-suite/internal/features/sales"
	"karots-suite/internal/features/settings"
	"karots-suite/internal/features/suppliers"
	unitsvc "karots-suite/internal/features/units"
)

type item struct {
	id          int64
	name        string
	cost, price decimal.Decimal
	perWeek     float64
	supplier    int // index into shop.suppliers
	unit        string
	cat         string // its category

	use      float64           // used up each week by services (paper, toner), beyond sales
	service  bool              // sold without stock (a cup of tea, a fitting)
	parts    []partUse         // the stock a service uses
	packs    []sales.PackPrice // also sold by the pack
	warranty int               // months; sold with a serial number when > 0
	imei     bool              // a phone's serial is its IMEI
	faults   []string          // what goes wrong, for warranty claims
}

type person struct {
	id    int64
	login shops.Login
}

// shop is what the generators know about the shop they're building.
type shop struct {
	p         shops.Profile
	items     []item
	suppliers []int64
	customers []int64
	safe      int64
	card      int64 // the card machine's account
	bank      int64 // the shop's current account
	owner     person
	cashiers  []person // the shown cashier first, then staff
	convs     []conv   // the bags it opens to sell loose
}

// pluginLines is stock a plugin's work uses, on the shelf only when it's on.
func pluginLines(p shops.Profile) string {
	if p.Has("documents") {
		return "\n" + docSupplyLines
	}
	return ""
}

// docSupplyLines: what Print & Copy uses (gen/plugin_documents.go docSupplies), on
// the shelf too — paper, pouches, binders, lanyards (category;name;local;unit;cost;price;sold a week).
const docSupplyLines = `Print & Copy;A4 Paper (sheet);;pcs;3.6;6;2
Print & Copy;Copier Toner Cartridge;;pcs;7800;9800;0.05
Print & Copy;A4 Photo Paper (sheet);;pcs;26;45;0.5
Print & Copy;Laminating Pouch A4 Gloss;;pcs;20;40;0.3
Print & Copy;Laminating Pouch A4 Matte;;pcs;28;55;0.1
Print & Copy;Laminating Pouch ID Gloss;;pcs;6;15;0.3
Print & Copy;Laminating Pouch ID Matte;;pcs;9;20;0.1
Print & Copy;Binding Comb 10mm;;pcs;15;30;0.2
Print & Copy;Binding Cover A4 Clear;;pcs;12;25;0.2
Print & Copy;Binding Cover A4 Card;;pcs;10;20;0.2
Print & Copy;ID Card Lanyard;;pcs;35;80;0.5
Print & Copy;Staple Pins (box of 1000);;pcs;95;150;0.1
`

var catalogueLines = map[string]string{"grocery": groceryLines, "pharmacy": pharmacyLines, "phone": phoneLines, "hardware": hardwareLines, "food": foodLines}

// catalogueKeys is the lists a catalogue is made of; mixed is the four shops (never the kottu shop).
func catalogueKeys(catalogue string) []string {
	if _, ok := catalogueLines[catalogue]; ok {
		return []string{catalogue}
	}
	return []string{"grocery", "pharmacy", "phone", "hardware"}
}

func linesFor(catalogue string) (lines string, sups []string) {
	for _, k := range catalogueKeys(catalogue) {
		lines += catalogueLines[k]
		sups = append(sups, strings.Split(supplierLines[k], "\n")...)
	}
	return lines, sups
}

// categorySuppliers gives each category a supplier (an index into linesFor's) from
// its own list, so a mixed shop's medicines don't come from its phone wholesaler. A
// category on no list (a plugin's supplies) isn't in it: see supplierOf.
func categorySuppliers(catalogue string) map[string]int {
	out, offset := map[string]int{}, 0
	for _, k := range catalogueKeys(catalogue) {
		count, n := len(strings.Split(supplierLines[k], "\n")), 0
		for _, l := range strings.Split(strings.TrimSpace(catalogueLines[k]), "\n") {
			cat, _, _ := strings.Cut(l, ";")
			if _, seen := out[cat]; !seen {
				out[cat] = offset + n%count
				n++
			}
		}
		offset += count
	}
	return out
}

// supplierOf is a category's supplier; nth is its place among the shop's categories.
func supplierOf(bySupplier map[string]int, cat string, nth, suppliers int) int {
	if i, ok := bySupplier[cat]; ok {
		return i
	}
	return nth % suppliers
}

// catalogue creates categories, products, suppliers, customers and the safe.
func catalogue(ctx context.Context, d Deps, p shops.Profile) (*shop, error) {
	s := &shop{p: p}
	lines, sups := linesFor(p.Catalogue)
	lines += pluginLines(p)
	bySup := categorySuppliers(p.Catalogue)
	for _, l := range sups {
		f := strings.Split(l, ";")
		days, _ := strconv.Atoi(f[3])
		sup, err := suppliers.NewService(d.DB).Create(ctx, suppliers.CreateInput{Name: f[0], ContactPerson: &f[1], Phone: &f[2], CreditDays: days})
		if err != nil {
			return nil, fmt.Errorf("supplier %s: %w", f[0], err)
		}
		s.suppliers = append(s.suppliers, sup.ID)
	}
	units := map[string]int64{}
	var ur []struct {
		ID   int64  `db:"id"`
		Abbr string `db:"abbreviation"`
	}
	if err := d.DB.SelectContext(ctx, &ur, `SELECT id, abbreviation FROM units`); err != nil {
		return nil, err
	}
	for _, u := range ur {
		units[u.Abbr] = u.ID
	}
	if _, ok := units["m"]; !ok && strings.Contains(lines, ";m;") { // wire is sold by the metre
		u, err := unitsvc.NewService(d.DB).Create(ctx, unitsvc.Input{Name: "Metre", Abbreviation: "m", AllowDecimal: true})
		if err != nil {
			return nil, fmt.Errorf("unit m: %w", err)
		}
		units["m"] = u.ID
	}
	cats := map[string]int64{}
	catSvc, prodSvc := categories.NewService(d.DB), products.NewService(d.DB)
	for _, l := range strings.Split(strings.TrimSpace(lines), "\n") {
		if strings.TrimSpace(l) == "" {
			continue // the mixed catalogue joins several lists
		}
		f := strings.Split(l, ";")
		if _, ok := cats[f[0]]; !ok {
			c, err := catSvc.Create(ctx, categories.CreateInput{Name: f[0]})
			if err != nil {
				return nil, fmt.Errorf("category %s: %w", f[0], err)
			}
			cats[f[0]] = c.ID
		}
		in := products.CreateInput{Name: f[1], CategoryID: cats[f[0]], UnitID: units[f[3]], CostPrice: f[4], SellingPrice: f[5]}
		for _, w := range floorFor(p.Catalogue).warranty {
			if w.product == f[1] {
				in.TrackSerial, in.WarrantyMonths = true, w.months
			}
		}
		if f[2] != "" {
			in.NameLocal = &f[2]
		}
		bc := ean13(fmt.Sprintf("479%09d", 100000+len(s.items)*7)) // 479 = Sri Lanka's GS1 prefix
		in.Barcode = &bc
		pr, err := prodSvc.Create(ctx, in)
		if err != nil {
			return nil, fmt.Errorf("product %s: %w", f[1], err)
		}
		pw, _ := strconv.ParseFloat(f[6], 64)
		s.items = append(s.items, item{id: pr.ID, name: f[1], cost: decimal.RequireFromString(f[4]),
			price: decimal.RequireFromString(f[5]), perWeek: pw, supplier: supplierOf(bySup, f[0], len(cats)-1, len(s.suppliers)), unit: f[3], cat: f[0]})
	}
	if err := s.makeFamilies(ctx, d); err != nil {
		return nil, err
	}
	for _, l := range strings.Split(customerLines, "\n") {
		f := strings.Split(l, ";")
		in := customers.CreateInput{Name: f[0], Phone: &f[1], CreditLimit: f[3]}
		if f[2] != "" {
			in.Address = &f[2]
		}
		c, _, err := customers.NewService(d.DB).Create(ctx, in)
		if err != nil {
			return nil, fmt.Errorf("customer %s: %w", f[0], err)
		}
		s.customers = append(s.customers, c.ID)
	}
	if err := s.loadPeople(ctx, d); err != nil {
		return nil, err
	}
	safe, err := lockers.NewService(d.DB).Create(ctx, lockers.CreateInput{Name: "Shop Safe", Kind: lockers.KindSafe}, s.owner.id)
	if err != nil {
		return nil, fmt.Errorf("safe: %w", err)
	}
	s.safe = safe.ID
	// the safe is where tills bank their cash (the setup checklist's last step)
	if err := settings.NewRepository(d.DB).SetTillCash(ctx, &safe.ID, false); err != nil {
		return nil, fmt.Errorf("default safe: %w", err)
	}
	card, err := lockers.NewService(d.DB).Create(ctx, lockers.CreateInput{Name: "Card machine (BOC)", Kind: lockers.KindCard}, s.owner.id)
	if err != nil {
		return nil, fmt.Errorf("card account: %w", err)
	}
	s.card = card.ID
	bank, err := lockers.NewService(d.DB).Create(ctx, lockers.CreateInput{Name: "Commercial Bank — current", Kind: lockers.KindBank, OpeningBalance: "3500000"}, s.owner.id)
	if err != nil {
		return nil, fmt.Errorf("bank account: %w", err)
	}
	s.bank = bank.ID
	return s, nil // the floor (services, bags, packs) is set up once the owner can sign in
}

func (s *shop) loadPeople(ctx context.Context, d Deps) error {
	id := func(l shops.Login) (person, error) {
		var p person
		p.login = l
		err := d.DB.GetContext(ctx, &p.id, `SELECT id FROM users WHERE phone = $1`, l.Phone)
		return p, err
	}
	var err error
	if s.owner, err = id(s.p.Logins[0]); err != nil {
		return err
	}
	for _, l := range append([]shops.Login{s.p.Logins[2]}, s.p.Staff...) {
		c, err := id(l)
		if err != nil {
			return err
		}
		s.cashiers = append(s.cashiers, c)
	}
	return nil
}

// ean13 adds the check digit to 12 digits.
func ean13(d12 string) string {
	sum := 0
	for i, ch := range d12 {
		n := int(ch - '0')
		if i%2 == 1 {
			n *= 3
		}
		sum += n
	}
	return d12 + strconv.Itoa((10-sum%10)%10)
}

// demoFamilies are the catalogue's items made into families (VAR-14) through Make a
// family, as a shop would: the last word is the last level, the rest the first.
var demoFamilies = []struct {
	name   string
	levels []string
}{{"Silicone Back Cover", []string{"Model", "Colour"}}}

func (s *shop) makeFamilies(ctx context.Context, d Deps) error {
	for _, f := range demoFamilies {
		var in families.GroupInput
		for _, it := range s.items {
			rest, ok := strings.CutPrefix(it.name, f.name+" ")
			if !ok {
				continue
			}
			words := strings.Fields(rest)
			vals := []string{strings.Join(words[:len(words)-1], " "), words[len(words)-1]}
			in.Members = append(in.Members, families.Member{ProductID: it.id, Values: vals})
			if in.Name == "" {
				p, err := products.NewService(d.DB).Get(ctx, it.id)
				if err != nil {
					return err
				}
				in.Input = families.Input{Name: f.name, CategoryID: p.CategoryID, UnitID: p.UnitID,
					Selling: p.SellingPrice.String(), Cost: p.CostPrice.String()}
			}
		}
		if len(in.Members) < 2 {
			continue // this shop doesn't sell it
		}
		in.LevelNames = f.levels
		if _, err := families.NewService(d.DB).Group(ctx, in); err != nil {
			return fmt.Errorf("family %s: %w", f.name, err)
		}
	}
	return nil
}
