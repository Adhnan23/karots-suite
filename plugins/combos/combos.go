// Package combos lets a shop define product deals — a group of products at %
// off, Rs off or a set price, between optional dates — that ring as REAL
// discounted product lines kept together in the cart, so they return and
// restock like items sold one by one. Core never imports it; it attaches
// through generic hooks, its routes at /api/v1/x/combos and its React half.
package combos

import (
	"io/fs"

	"karots-suite/internal/plugin"
	"karots-suite/plugins/combos/migrations"
)

func init() { plugin.Register(&Plugin{}) }

type Plugin struct {
	core  plugin.Core
	store *Store
}

func (p *Plugin) Name() string                { return "Combos" }
func (p *Plugin) Key() string                 { return "combos" }
func (p *Plugin) Migrations() (fs.FS, string) { return migrations.FS, "combos" }

func (p *Plugin) Setup(reg *plugin.Registry) {
	p.core = reg.Core
	p.store = NewStore(reg.Core.DB)
	reg.AddOfflineData(plugin.OfflineData{Key: "combos", Build: handlers{p}.offlineData})
	reg.AddDataGroup(plugin.DataGroup{Key: "combos", Name: "Combos / deals",
		Tables: []string{"combos", "combo_items", "combo_sales", "combos_settings"}})
	reg.AddProductMerger(plugin.ProductMerger{Key: "combos", Merge: mergeProduct})
	// A sale's combos are written with it, from its own lines (CMB-5).
	reg.AddSaleLineHook(plugin.SaleLineHook{Key: "combos", Record: recordSale})
	h := handlers{p}
	t := reg.Cashier() // /api/v1/x — anyone signed in: the till
	t.GET("/combos/till", h.till)
	t.GET("/combos/settings", h.settings)
	a := reg.Admin() // admin + manager
	a.GET("/combos", h.list)
	a.GET("/combos/report", h.report)
	a.PUT("/combos/settings", h.saveSettings)
	a.POST("/combos", h.create)
	a.PUT("/combos/:id", h.update)
	a.POST("/combos/:id/active", h.setActive)
	a.DELETE("/combos/:id", h.remove)
	// Flag member products in till search so the cashier knows a combo exists.
	reg.AddProductBadgeProvider(plugin.ProductBadgeProvider{Batch: p.store.BadgesFor})
	// The combos customers may be shown (CMB-11).
	reg.AddOfferSource(plugin.OfferSource{Key: "combos", Name: "Combos (deals)", List: offers(p.store)})
}
