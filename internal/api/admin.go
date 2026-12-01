package api

import (
	"slices"

	"github.com/labstack/echo/v4"
)

// registerAdmin mounts the back-office API: live, unlocked,
// PIN-chosen session, admin or manager (Karots Shelf: see adminOrShelf).
func (h *handlers) registerAdmin(v1 *echo.Group) {
	g := v1.Group("/admin", slices.Concat(h.protected, []echo.MiddlewareFunc{adminOrShelf})...)
	h.registerAdminUnits(g)
	h.registerAdminCategories(g)
	h.registerAdminProducts(g)
	h.registerAdminFamilies(g)
	h.registerAdminProductForm(g)
	h.registerAdminProductPicture(g)
	h.registerAdminPacks(g)
	h.registerAdminServices(g)
	h.registerAdminGroups(g)
	h.registerAdminStock(g)
	h.registerAdminFreeze(g)
	h.registerAdminBatches(g)
	registerSupplierClaims(g, h)
	h.registerAdminStockTake(g)
	h.registerAdminIntake(g)
	h.registerAdminConversions(g)
	h.registerAdminMoney(g)
	h.registerAdminLockers(g)
	h.registerAdminLockerMoves(g)
	h.registerAdminExpenses(g)
	h.registerAdminCheques(g)
	h.registerAdminCashflow(g)
	h.registerAdminTills(g)
	h.registerAdminSales(g)
	h.registerAdminFinance(g)
	h.registerAdminReports(g)
	h.registerAdminSuppliers(g)
	h.registerAdminCustomers(g)
	h.registerAdminPurchases(g)
	h.registerAdminReorder(g)
	h.registerAdminReorderLevels(g)
	h.registerAdminPurchaseReturns(g)
	h.registerAdminUsers(g)
	h.registerAdminData(g)
	h.registerAdminSettings(g)
	h.registerAdminImports(g)
	h.registerAdminSetup(g)
	g.POST("/labels/send", h.CounterLabels) // same sticker run as the counter (task 11 adds the admin page)
}
