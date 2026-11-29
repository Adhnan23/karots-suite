package gen

import (
	"fmt"
	"maps"
	"math/rand/v2"
	"slices"
	"strconv"
	"time"

	"karots-suite/internal/features/purchases"
)

// Customer requests the way a shop lives them: a few people ask for the same
// thing, then within days the owner decides — stocks it (makes the product,
// gets a small delivery, rings each one back) or says no with a reason. The
// latest asks are still open or waiting on the day the demo opens.

var requestNotes = map[string][]string{
	"pharmacy": {"Sugar-free cough syrup", "Vitamin D3 1000IU", "Baby nasal drops", "Zinc tablets", "Insulin pen needles", "Omega-3 capsules",
		"Diabetic socks", "Glucose test strips", "Kids multivitamin syrup", "Hot water bottle", "Pulse oximeter", "Sunscreen SPF 50"},
	"hardware": {"Wall paint, light green 4L", "Copper pipe 15mm", "Door hinge 4in brass", "Solar garden lights", "PVC pipe 2in", "Tile cutter",
		"Mosquito mesh roll", "Water tank float valve", "LED floodlight 50W", "Cordless drill bits set", "Roof sealant", "Garden hose 30m"},
	"phone": {"iPhone 14 back cover", "Samsung original charger", "OTG adapter", "Ring light", "Type-C to HDMI", "Car phone holder",
		"Smartwatch strap 22mm", "Power bank 20000mAh", "Bluetooth earbuds", "Tempered glass A54", "Selfie stick", "Memory card 128GB"},
	"grocery": {"Oats 500g", "Brown bread", "Soy milk", "Keells sausages", "Kithul treacle", "Basmati rice 5kg", "Peanut butter",
		"Gluten-free biscuits", "Coconut flour", "Green tea bags", "Corn flakes", "Cheese slices"},
}

var requestNames = []string{"Nimal", "Shirani", "Faiz", "Kamal", "Dilrukshi", "Ravi", "Anoma", "Tharindu", "Mrs. Fernando", "Uncle Siva",
	"Fathima", "Chaminda", "Nadeesha", "Ruwan", "Mrs. Perera", "Suresh"}

var declineReasons = []string{"Supplier doesn't carry it", "Too slow to keep in stock", "Too dear for our customers", "Only sold in cartons — too many"}

// openReq is an open request as the owner remembers it (the database's dates
// are only moved into the past at the end of each week's batch).
type openReq struct {
	note  string
	first time.Time
	asks  int
	who   map[int]bool // the regulars already on it
	due   bool         // the owner has a decision on it coming
}

// reqRand is customer requests' own random stream, so a change here never
// reshuffles the rest of a shop's story.
func (g *gen) reqRand(day time.Time, salt int64) *rand.Rand {
	return rand.New(rand.NewPCG(seedOf(g.s.p.Key)^0x7e9, uint64(day.Unix())^uint64(salt)))
}

// reqLater does what's promised for a day in a few days' time (min..max).
func (g *gen) reqLater(r *rand.Rand, day time.Time, minDays, maxDays int, do func(time.Time) error) {
	g.later = append(g.later, later{day.AddDate(0, 0, minDays+r.IntN(maxDays-minDays+1)), do})
}

func requestsDaily(g *gen, day time.Time, until float64) error {
	r := g.reqRand(day, 0)
	if g.stocked == nil { // a past restored from a backup: the owner's memory is in the database
		if err := g.loadRequests(); err != nil {
			return err
		}
	}
	if day.Weekday() == time.Saturday && until > 19 { // the weekly look down the list
		for _, id := range slices.Sorted(maps.Keys(g.reqs)) {
			if q := g.reqs[id]; !q.due && q.asks >= 2 && day.Sub(q.first) > 14*24*time.Hour {
				g.decide(day, id, q.note)
			}
		}
	}
	if r.IntN(3) != 0 {
		return nil
	}
	notes := requestNotes[g.s.p.Catalogue]
	if notes == nil {
		notes = append(append([]string{}, requestNotes["grocery"][:6]...), requestNotes["pharmacy"][:6]...)
	}
	h := 10 + r.Float64()*8
	if h >= until {
		return nil
	}
	g.tm.at(at(day, h))
	n := len(notes) // a few things are asked for again and again: the first in the list most
	note := notes[min(r.IntN(n), r.IntN(n), r.IntN(n))]
	if g.stocked[note] {
		return nil // on the shelf now: they buy it instead of asking
	}
	person := r.IntN(len(requestNames)) // the shop's regulars, each with their own phone
	who := map[string]string{"name": requestNames[person], "phone": regularPhone(person)}
	var open int64 // someone already asked: one more name on the same request
	if err := g.d.DB.GetContext(g.ctx, &open, `SELECT id FROM requests WHERE note = $1 AND status = 'open' ORDER BY id LIMIT 1`, note); err != nil {
		who["note"] = note
		var made struct{ ID int64 }
		if err := g.admin.Do("POST", "/api/v1/x/requests", who, &made); err != nil {
			return err
		}
		if g.reqs == nil {
			g.reqs = map[int64]*openReq{}
		}
		g.reqs[made.ID] = &openReq{note: note, first: day, asks: 1, who: map[int]bool{person: true}}
		return nil
	}
	if q := g.reqs[open]; q != nil && q.who[person] {
		return nil // already on it
	}
	if err := g.admin.Do("POST", fmt.Sprintf("/api/v1/x/requests/%d/asks", open), who, nil); err != nil {
		return err
	}
	if q := g.reqs[open]; q != nil {
		q.who[person] = true
		if q.asks++; !q.due && q.asks >= 2+int(open%3) { // enough people asked: the owner decides in a few days
			g.decide(day, open, note)
		}
	}
	return nil
}

// regularPhone is a regular's own phone number.
func regularPhone(person int) string {
	return fmt.Sprintf("07%d%07d", 1+person%8, 1234567+person*104729)
}

// loadRequests reads what the shop stocks and the open requests (who is on
// each, since when) back from the database.
func (g *gen) loadRequests() error {
	g.stocked, g.reqs = map[string]bool{}, map[int64]*openReq{}
	var notes []string
	if err := g.d.DB.SelectContext(g.ctx, &notes, `SELECT note FROM requests WHERE status = 'converted'`); err != nil {
		return err
	}
	for _, n := range notes {
		g.stocked[n] = true
	}
	var open []struct {
		ID    int64     `db:"id"`
		Note  string    `db:"note"`
		First time.Time `db:"created_at"`
		Phone string    `db:"phone"`
	}
	if err := g.d.DB.SelectContext(g.ctx, &open, `SELECT r.id, r.note, r.created_at, COALESCE(r.customer_phone, '') AS phone FROM requests r WHERE r.status = 'open'
		UNION ALL SELECT r.id, r.note, r.created_at, a.customer_phone FROM requests r JOIN request_asks a ON a.request_id = r.id WHERE r.status = 'open'`); err != nil {
		return err
	}
	person := map[string]int{}
	for i := range requestNames {
		person[regularPhone(i)] = i
	}
	for _, o := range open {
		q := g.reqs[o.ID]
		if q == nil {
			q = &openReq{note: o.Note, first: localDay(o.First), who: map[int]bool{}}
			g.reqs[o.ID] = q
		}
		q.asks++
		if p, ok := person[o.Phone]; ok {
			q.who[p] = true
		}
	}
	return nil
}

// decide puts the owner's decision on a request a few days out, once.
func (g *gen) decide(day time.Time, id int64, note string) {
	g.reqs[id].due = true
	g.reqLater(g.reqRand(day, id), day, 1, 4, func(d time.Time) error {
		delete(g.reqs, id)
		return g.decideRequest(d, id, note)
	})
}

// decideRequest: one in three gets stocked (the first one too), the rest are
// declined with a reason.
func (g *gen) decideRequest(day time.Time, id int64, note string) error {
	r := g.reqRand(day, id)
	g.tm.at(at(day, 19+r.Float64()))
	g.decided++
	if g.decided%3 != 1 {
		return g.admin.Do("POST", fmt.Sprintf("/api/v1/x/requests/%d/decline", id),
			map[string]string{"reason": declineReasons[r.IntN(len(declineReasons))]}, nil)
	}
	var cat, unit int64
	if err := g.d.DB.GetContext(g.ctx, &cat, `SELECT id FROM categories ORDER BY id LIMIT 1`); err != nil {
		return err
	}
	if err := g.d.DB.GetContext(g.ctx, &unit, `SELECT id FROM units ORDER BY is_default DESC, id LIMIT 1`); err != nil {
		return err
	}
	g.stocked[note] = true
	cost := 150 + 50*r.IntN(12)
	sup := g.s.suppliers[r.IntN(len(g.s.suppliers))]
	var made struct{ ProductID int64 }
	if err := g.admin.Do("POST", fmt.Sprintf("/api/v1/x/requests/%d/product", id), map[string]any{"name": note, "categoryId": cat, "unitId": unit,
		"costPrice": strconv.Itoa(cost), "sellingPrice": strconv.Itoa(cost * 6 / 5), "supplierId": sup}, &made); err != nil {
		return err
	}
	pid := made.ProductID
	if pid == 0 {
		if err := g.d.DB.GetContext(g.ctx, &pid, `SELECT product_id FROM requests WHERE id = $1`, id); err != nil {
			return err
		}
	}
	// It comes with the rep a few days later; the owner rings everyone the next morning.
	g.reqLater(r, day, 2, 6, func(d time.Time) error {
		g.tm.at(at(d, 8))
		inv := fmt.Sprintf("REQ-%d", id)
		if _, err := purchases.NewService(g.d.DB).Create(g.ctx, purchases.CreateInput{SupplierID: sup, InvoiceNo: &inv,
			Items: []purchases.ItemInput{{ProductID: pid, Quantity: "6", CostPrice: strconv.Itoa(cost), SellingPrice: strconv.Itoa(cost * 6 / 5)}}}, g.s.owner.id); err != nil {
			return fmt.Errorf("request delivery: %w", err)
		}
		g.reqLater(r, d, 1, 2, func(d time.Time) error {
			var asks []int64
			if err := g.d.DB.SelectContext(g.ctx, &asks, `SELECT 0 UNION ALL SELECT id FROM request_asks WHERE request_id = $1`, id); err != nil {
				return err
			}
			for i, a := range asks {
				g.tm.at(at(d, 9+float64(i)*0.2))
				if err := g.admin.Do("POST", fmt.Sprintf("/api/v1/x/requests/%d/asks/%d/called", id, a), nil, nil); err != nil {
					return err
				}
			}
			return nil
		})
		return nil
	})
	return nil
}
