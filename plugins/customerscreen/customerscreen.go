// Package customerscreen is the screen facing the customer: idle (the shop, the clock, the admin's pictures and
// muted videos), selling (the till's view, live) and paid (the change). The till sends its view through core's
// generic till watchers; this plugin keeps the latest per till device in memory and streams it to the screens
// paired with that device. Core never imports it; its routes are at /api/v1/x/customerscreen, its screen at
// /x/customerscreen (and /second-screen), its admin page at /admin/x/customerscreen.
package customerscreen

import (
	"io/fs"

	"karots-suite/internal/plugin"
	"karots-suite/plugins/customerscreen/migrations"
)

func init() { plugin.Register(&Plugin{}) }

type Plugin struct {
	core  plugin.Core
	store *Store
}

func (p *Plugin) Name() string                { return "Customer screen" }
func (p *Plugin) Key() string                 { return "customerscreen" }
func (p *Plugin) Migrations() (fs.FS, string) { return migrations.FS, "customerscreen" }

func (p *Plugin) Setup(reg *plugin.Registry) {
	p.core = reg.Core
	p.store = NewStore(reg.Core.DB)
	reg.AddDataGroup(plugin.DataGroup{Key: "customerscreen", Name: "Customer screen",
		Tables: []string{"cs_settings", "cs_media", "cs_screens"}})
}
