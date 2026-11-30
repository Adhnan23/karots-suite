// Package food is the kitchen review for a food shop (docs/rules/plugins/food.md):
// ingredients are frozen products, the kitchen's use is core's put out
// (to_shelf), menu items are services with recipes. Food reads those rows,
// stores closed reviews and adds one Finance line. Core never imports it; it
// writes core data only through core's own routes and services.
package food

import (
	"io/fs"

	"karots-suite/internal/plugin"
	"karots-suite/plugins/food/migrations"
)

func init() { plugin.Register(&Plugin{}) }

type Plugin struct{ core plugin.Core }

func (p *Plugin) Name() string                { return "Food" }
func (p *Plugin) Key() string                 { return "food" }
func (p *Plugin) Migrations() (fs.FS, string) { return migrations.FS, "food" }

func (p *Plugin) Setup(reg *plugin.Registry) {
	p.core = reg.Core
	reg.AddDataGroup(plugin.DataGroup{Key: "food", Name: "Food / kitchen reviews",
		Tables: []string{"food_settings", "food_reviews", "food_review_lines", "food_recipe_first", "food_recipe_changes"}})
	h := handlers{p}
	a := reg.Admin() // /api/v1/x — admin + manager
	a.GET("/food/settings", h.settings)
	a.PUT("/food/settings", h.saveSettings)
}
