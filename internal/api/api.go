// Package api is karots-suite's JSON HTTP layer (/api/v1). Handlers are thin:
// bind → call a domain service → return a DTO from dto.go. One file per area;
// every protected area group uses h.protected.
package api

import (
	"context"
	"karots-suite/internal/features/presence"
	"karots-suite/internal/features/printmachines"
	"karots-suite/internal/features/screens"
	"karots-suite/internal/printing"
	"slices"

	"karots-suite/internal/apperr"
	"karots-suite/internal/config"
	"karots-suite/internal/features/auth"
	"karots-suite/internal/features/cashflow"
	"karots-suite/internal/features/cashregister"
	"karots-suite/internal/features/sales"
	"karots-suite/internal/features/settings"
	"karots-suite/internal/middleware"

	"github.com/jmoiron/sqlx"
	"github.com/labstack/echo/v4"
)

type Deps struct {
	DB           *sqlx.DB
	Cfg          *config.Config
	Auth         *auth.Service
	Settings     *settings.Service
	CashRegister *cashregister.Service
	Cashflow     *cashflow.Service
	Sales        *sales.Service
	KickDrawer   func(context.Context)
	// MountPlugins mounts the compiled-in plugins' routes onto /api/v1/x groups
	// carrying core's guards (public, signed-in, admin + manager). nil = none.
	MountPlugins func(public, cashier, admin *echo.Group)
}

type handlers struct {
	d         Deps
	protected []echo.MiddlewareFunc // jwt → unlocked → PIN chosen → on this device
	t         tillServices
	presence  *presence.Store
	machines  *printmachines.Service
	screens   *screens.Service
}

func Register(e *echo.Echo, d Deps) {
	jwt := middleware.JWTAuthWith(d.Cfg.JWTSecret, middleware.DBUserValidator(d.DB))
	limiter := auth.NewLoginLimiter()
	h := &handlers{d: d, t: newTillServices(d.DB), presence: presence.New()}
	h.machines = printmachines.NewService(d.DB)
	h.screens = screens.New(d.DB)
	printing.SetMachineSender(h.machines.Send)
	h.protected = []echo.MiddlewareFunc{jwt, shelfGate, weighGate, middleware.RequireUnlocked(), middleware.RequirePinChosen(), h.onDevice, noMoney, h.machinePrinters}

	v1 := e.Group("/api/v1")
	v1.GET("/auth/login-info", h.LoginInfo)
	v1.POST("/auth/login", h.Login, limiter)
	v1.POST("/auth/logout", h.Logout)
	v1.POST("/auth/lock", h.Lock, jwt)
	v1.POST("/auth/unlock", h.Unlock, jwt, limiter)
	v1.POST("/auth/pin", h.ChangePin, jwt, middleware.RequireUnlocked())
	v1.GET("/me", h.Me, jwt)

	h.registerKiosk(v1, jwt) // Task 6
	h.registerPresence(v1, jwt)
	h.registerPrintMachines(v1)
	h.registerSystem(v1) // Task 6
	h.registerTill(v1)
	h.registerAdmin(v1)
	h.registerCheques(v1.Group("/cheques", h.protected...))
	if d.MountPlugins != nil {
		admin := slices.Concat(h.protected, []echo.MiddlewareFunc{adminOrShelf})
		d.MountPlugins(v1.Group("/x"), v1.Group("/x", h.protected...), v1.Group("/x", admin...))
	}

	e.Any("/api/*", func(echo.Context) error { return apperr.NotFound("endpoint") })
}
