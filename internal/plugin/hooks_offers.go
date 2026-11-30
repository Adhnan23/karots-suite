package plugin

import (
	"context"

	"github.com/shopspring/decimal"
)

// Offer is a deal the shop runs that customers may be shown (a customer screen, later a shelf app): a set of
// products at a lower price. Was is the set's full price, Now what it costs, Save the difference — the owning
// plugin's own figures, never worked out again by whoever shows them.
type Offer struct {
	Key   string          `json:"key"`   // unique across sources, e.g. "combos-7"
	Kind  string          `json:"kind"`  // a short tag a customer reads ("Deal", "Sale")
	Title string          `json:"title"` // the combo's or product's name
	Items []OfferItem     `json:"items"` // the products in one set
	Was   decimal.Decimal `json:"was"`
	Now   decimal.Decimal `json:"now"`
	Save  decimal.Decimal `json:"save"`
	Ends  string          `json:"ends"` // YYYY-MM-DD, "" = no end date
}

// OfferItem is one product of an offer and its quantity in one set.
type OfferItem struct {
	ProductID int64           `json:"productId"`
	Name      string          `json:"name"`
	Qty       decimal.Decimal `json:"qty"`
}

// OfferSource is a plugin's list of the offers running now. Key is the plugin's key (a shown offer can be
// switched off by it), Name what an admin reads beside that switch. List is read-only and cheap: one or two
// queries.
type OfferSource struct {
	Key, Name string
	List      func(ctx context.Context) ([]Offer, error)
}

var offerSources hook[OfferSource]

// AddOfferSource adds a plugin's source; a source with the same key replaces the earlier one (a test process
// builds several servers).
func (r *Registry) AddOfferSource(s OfferSource) { setOfferSource(s) }

func setOfferSource(s OfferSource) {
	for i, o := range offerSources.items {
		if o.Key == s.Key {
			offerSources.items[i] = s
			return
		}
	}
	offerSources.add(s)
}

// OfferSources lists the compiled-in plugins' offer sources.
func OfferSources() []OfferSource { return offerSources.all() }

// SetOfferSourcesForTest replaces every source with these.
func SetOfferSourcesForTest(ss ...OfferSource) {
	offerSources = hook[OfferSource]{}
	for _, s := range ss {
		setOfferSource(s)
	}
}
