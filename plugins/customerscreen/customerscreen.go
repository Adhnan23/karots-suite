// Package customerscreen is the screen facing the customer: idle (the shop, the clock, the admin's pictures and
// muted videos), selling (the till's view, live) and paid (the change). The till sends its view through core's
// generic till watchers; this plugin keeps the latest per till device in memory and streams it to the screens
// paired with that device. Core never imports it; its routes are at /api/v1/x/customerscreen, its screen at
// /x/customerscreen (and /second-screen), its admin page at /admin/x/customerscreen.
package customerscreen

import (
	"io/fs"

	"karots-suite/internal/middleware"
	"karots-suite/internal/plugin"
	"karots-suite/plugins/customerscreen/migrations"
)

func init() { plugin.Register(&Plugin{}) }

type Plugin struct {
	core    plugin.Core
	store   *Store
	hub     *hub
	tickets tickets
}

func (p *Plugin) Name() string                { return "Customer screen" }
func (p *Plugin) Key() string                 { return "customerscreen" }
func (p *Plugin) Migrations() (fs.FS, string) { return migrations.FS, "customerscreen" }

func (p *Plugin) Setup(reg *plugin.Registry) {
	p.core = reg.Core
	p.store = NewStore(reg.Core.DB)
	p.hub = newHub()
	p.tickets = tickets{}
	reg.AddDataGroup(plugin.DataGroup{Key: "customerscreen", Name: "Customer screen",
		Tables: []string{"cs_settings", "cs_media", "cs_screens"}})

	h := handlers{p}
	t := reg.Cashier() // anyone at a till: its view, pairing a screen
	t.PUT("/customerscreen/view", h.view)
	t.POST("/customerscreen/paid", h.paid)
	t.POST("/customerscreen/pair", h.pair)
	t.GET("/customerscreen/linked", h.linked)
	pub := reg.Public() // the screen itself: nobody signs in on it; its key and one-time tickets
	pub.POST("/customerscreen/screens", h.newScreen)
	pub.POST("/customerscreen/ticket", h.ticket)
	pub.GET("/customerscreen/stream", h.stream)
	a := reg.Admin() // admin + manager: the screen's colours, lines, slideshow and screens (CSC-7)
	a.GET("/customerscreen/look", h.look)
	a.GET("/customerscreen/settings", h.getSettings)
	a.PUT("/customerscreen/settings", h.putSettings)
	a.GET("/customerscreen/media", h.media)
	a.POST("/customerscreen/media", h.upload)
	a.PUT("/customerscreen/media/order", h.order)
	a.PUT("/customerscreen/media/:id", h.seconds)
	a.DELETE("/customerscreen/media/:id", h.deleteMedia)
	a.GET("/customerscreen/screens", h.screens)
	a.DELETE("/customerscreen/screens/:id", h.unlink)
	a.PUT("/customerscreen/design", h.putDesign, middleware.RequireSystemUser()) // the system user's (CSC-6)
}
