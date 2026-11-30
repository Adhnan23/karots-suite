// Package food is the kitchen review for a food shop (docs/rules/plugins/food.md):
// ingredients are frozen products, the kitchen's use is core's put out
// (to_shelf), menu items are services with recipes. Food reads those rows,
// stores closed reviews and adds one Finance line. Core never imports it; it
// writes core data only through core's own routes and services.
package food

import (
	"context"
	"io/fs"
	"time"

	"karots-suite/internal/plugin"
	"karots-suite/plugins/food/migrations"

	"github.com/shopspring/decimal"
)

func init() { plugin.Register(&Plugin{}) }

type Plugin struct{ core plugin.Core }

func (p *Plugin) Name() string                { return "Food" }
func (p *Plugin) Key() string                 { return "food" }
func (p *Plugin) Migrations() (fs.FS, string) { return migrations.FS, "food" }

func (p *Plugin) Setup(reg *plugin.Registry) {
	p.core = reg.Core
	reg.AddDataGroup(plugin.DataGroup{Key: "food", Name: "Food / kitchen reviews",
		Tables: []string{"food_settings", "food_reviews", "food_review_lines", "food_recipe_first", "food_recipe_changes", "food_counts", "food_count_lines"}})
	// FOOD-4: Finance's net profit carries the kitchen gap, so it is the food view's profit.
	reg.AddPLIncome(plugin.PLIncome{Label: "Kitchen costs", Amount: func(ctx context.Context, from, to time.Time) (decimal.Decimal, error) {
		c, err := KitchenCost(ctx, p.core.DB, from, to)
		return c.Neg(), err
	}})
	reg.AddProductMerger(plugin.ProductMerger{Key: "food", Merge: mergeProduct}) // FOOD-11
	h := handlers{p}
	reg.Cashier().GET("/food/kitchen", h.kitchen)      // anyone signed in: the till's kitchen tabs
	reg.Cashier().POST("/food/kitchen/setup", h.setUp) // Market buy: what it buys becomes a kitchen item
	a := reg.Admin()                                   // /api/v1/x — admin + manager
	a.GET("/food/settings", h.settings)
	a.PUT("/food/settings", h.saveSettings)
	a.GET("/food/figures", h.figures)
	a.GET("/food/reviews", h.reviews)
	a.POST("/food/reviews", h.closeReview)
	a.POST("/food/reviews/:id/left-out", h.leftOut)
	a.GET("/food/suggestions", h.learning)
	a.POST("/food/suggestions/:componentId/apply", h.decideSuggestion(true))
	a.POST("/food/suggestions/:componentId/dismiss", h.decideSuggestion(false))
	a.GET("/food/counts", h.countSheet)
	a.POST("/food/counts", h.saveCount)
	a.GET("/food/menu", h.menu)
	a.POST("/food/menu", h.saveDish)
	a.PUT("/food/menu/:id", h.saveDish)
	a.POST("/food/menu/swap", h.swap)
	a.GET("/food/menu/swaps", h.swaps)
	a.POST("/food/menu/swaps/:id/back", h.swapBack)
}
