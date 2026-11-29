package api

import (
	"slices"

	"github.com/labstack/echo/v4"

	"karots-suite/internal/apperr"
	"karots-suite/internal/middleware"
)

// Weigh & print (/weigh) is the weighing bench's page: a phone or tablet that
// prints weight stickers. It signs in as the person, never as their one device
// (its token's app claim says "weigh"), and that session reaches only the
// routes below — so signing in at the bench never takes anyone off their till,
// and it can't sell, move money or change stock (LBL-5).
const weighApp = "weigh"

// weighRoutes is every route the bench page calls, as Echo registers it.
var weighRoutes = []string{
	"POST /api/v1/presence",
	"GET /api/v1/till/config",
	"GET /api/v1/till/products",
	"GET /api/v1/till/products/barcode/:code",
	"GET /api/v1/till/products/:id",
	"GET /api/v1/till/products/:id/lots",
	"GET /api/v1/till/products/:id/label-fields",
	"POST /api/v1/till/labels",
	"POST /api/v1/till/labels/preview",
}

// fromWeigh: the session was signed in at /weigh (its token says so).
func fromWeigh(c echo.Context) bool { return middleware.TokenApp(c) == weighApp }

// weighGate holds a Weigh & print session to its routes. Other sessions pass untouched.
func weighGate(next echo.HandlerFunc) echo.HandlerFunc {
	return func(c echo.Context) error {
		if fromWeigh(c) && !slices.Contains(weighRoutes, c.Request().Method+" "+c.Path()) {
			// A sign-in answer: a till tab whose cookie became a weigh session goes to
			// /login instead of being stuck on refusals (never stop a sale).
			return apperr.Unauthorized("Weigh & print can't do that — sign in again")
		}
		return next(c)
	}
}
