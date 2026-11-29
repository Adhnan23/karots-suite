package app

import (
	"context"
	"fmt"
	"time"

	"karots-suite/internal/api"
	"karots-suite/internal/config"
	"karots-suite/internal/features/audit"
	"karots-suite/internal/features/expenses"
	"karots-suite/internal/features/heldsales"
	"karots-suite/internal/features/lockers"
	"karots-suite/internal/features/products"
	"karots-suite/internal/features/stock"
	"karots-suite/internal/plugin"
	"karots-suite/internal/uploads"

	"github.com/jmoiron/sqlx"
	"github.com/labstack/echo/v4"
)

// startPlugins builds the registry over the same wired services core uses (so a
// plugin's sale, expense or money move is identical to a core one), runs every
// compiled-in plugin's Setup, and feeds the product func-vars the till reads from
// the plugin hooks. Returns the route mounter for api.Deps.MountPlugins.
func startPlugins(e *echo.Echo, db *sqlx.DB, cfg *config.Config, svc *Services) func(public, cashier, admin *echo.Group) {
	mux := plugin.NewMux()
	reg := plugin.NewRegistry(plugin.Core{
		DB: db, Cfg: cfg,
		Audit:        audit.NewService(db),
		Settings:     svc.Settings,
		CashRegister: svc.CashRegister,
		Sales:        svc.Sales,
		Expenses:     expenses.NewService(db),
		Products:     products.NewService(db),
		Stock:        stock.NewService(db),
		Cashflow:     svc.Cashflow,
		Lockers:      lockers.NewService(db),
		Uploads:      uploads.Dir{Root: cfg.UploadsFolder()},

		ProductSheetNameTaken: api.ProductSheetNameTaken,
		Auth:                  svc.Auth,
		Held:                  heldsales.NewService(db),
		TillCopy:              func(ctx context.Context) (any, error) { return api.BuildTillCopy(ctx, db) },
		TillCopyVersion:       func(ctx context.Context) (string, error) { return api.TillCopyVersion(ctx, db) },
		RecentSales: func(ctx context.Context, after int64, since time.Time, lastAt string, limit int) (any, error) {
			return api.BuildRecentSales(ctx, db, svc.Sales, after, since, lastAt, limit)
		},
	}, mux, e)
	plugin.SetupAll(reg)
	bridgeProductHooks()
	return mux.Mount
}

// bridgeProductHooks sets each products func-var only when some plugin provides
// it (a core-only build leaves them nil). Every provider's result is merged; a
// provider that errors is skipped, so a plugin issue never breaks the till.
func bridgeProductHooks() {
	if ms := plugin.ProductMergers(); len(ms) > 0 {
		products.MergeHook = func(ctx context.Context, tx *sqlx.Tx, from, into int64) error {
			for _, m := range ms {
				if err := m.Merge(ctx, tx, from, into); err != nil {
					return fmt.Errorf("%s: %w", m.Key, err)
				}
			}
			return nil
		}
	}
	if ms := plugin.SupplierMovers(); len(ms) > 0 {
		products.SupplierMoveHook = func(ctx context.Context, tx *sqlx.Tx, from, to int64) error {
			for _, m := range ms {
				if err := m.Move(ctx, tx, from, to); err != nil {
					return fmt.Errorf("%s: %w", m.Key, err)
				}
			}
			return nil
		}
	}
	if ps := plugin.ProductBadgeProviders(); len(ps) > 0 {
		products.BadgeProvider = func(ctx context.Context, ids []int64) map[int64][]string {
			out := map[int64][]string{}
			for _, p := range ps {
				m, err := p.Batch(ctx, ids)
				if err != nil {
					continue
				}
				for id, b := range m {
					out[id] = append(out[id], b...)
				}
			}
			return out
		}
	}
	if ps := plugin.ProductSaleSuggestionProviders(); len(ps) > 0 {
		products.SaleSuggestionProvider = func(ctx context.Context, ids []int64) map[int64]products.SaleSuggestion {
			out := map[int64]products.SaleSuggestion{}
			for _, p := range ps {
				m, err := p.Batch(ctx, ids)
				if err != nil {
					continue
				}
				for id, s := range m {
					if _, taken := out[id]; !taken { // first plugin to suggest wins: one prompt per line
						out[id] = products.SaleSuggestion{DiscountType: s.DiscountType, DiscountValue: s.DiscountValue, Label: s.Label, Prompt: s.Prompt}
					}
				}
			}
			return out
		}
	}
	if ps := plugin.ProductTillLineProviders(); len(ps) > 0 {
		products.TillLineProvider = func(ctx context.Context, ids []int64) map[int64]string {
			out := map[int64]string{}
			for _, p := range ps {
				m, err := p.Batch(ctx, ids)
				if err != nil {
					continue
				}
				for id, s := range m {
					if out[id] == "" {
						out[id] = s
					}
				}
			}
			return out
		}
	}
	if ps := plugin.ProductMetaProviders(); len(ps) > 0 {
		products.MetaProvider = func(ctx context.Context, ids []int64) map[int64]string {
			out := map[int64]string{}
			for _, p := range ps {
				m, err := p.Batch(ctx, ids)
				if err != nil {
					continue
				}
				for id, s := range m {
					if out[id] != "" {
						s = out[id] + " · " + s
					}
					out[id] = s
				}
			}
			return out
		}
	}
	if ps := plugin.ProductDetailContributors(); len(ps) > 0 {
		products.DetailContributor = func(ctx context.Context, id int64) []products.DetailRow {
			return detailRows(ctx, id, func(p plugin.ProductDetailContributor) func(context.Context, int64) ([]plugin.DetailRow, error) {
				return p.Rows
			}, ps)
		}
	}
	if ps := plugin.ProductLabelFieldProviders(); len(ps) > 0 {
		products.LabelFieldProvider = func(ctx context.Context, id int64) []products.DetailRow {
			return detailRows(ctx, id, func(p plugin.ProductLabelFieldProvider) func(context.Context, int64) ([]plugin.DetailRow, error) {
				return p.Rows
			}, ps)
		}
	}
	if rs := plugin.ReviewSources(); len(rs) > 0 { // REV-1, REV-2
		products.ReviewSource = func(ctx context.Context) (map[int64][]products.ReviewNote, error) {
			out := map[int64][]products.ReviewNote{}
			for _, r := range rs {
				m, err := r.Notes(ctx)
				if err != nil {
					continue // one plugin failing never hides core's list
				}
				for id, texts := range m {
					for _, t := range texts {
						out[id] = append(out[id], products.ReviewNote{Plugin: r.Key, Text: t})
					}
				}
			}
			return out, nil
		}
		products.ReviewClear = func(ctx context.Context, id int64) error {
			for _, r := range rs {
				if err := r.Clear(ctx, id); err != nil {
					return err
				}
			}
			return nil
		}
	}
	if ps := plugin.ProductSearchContributors(); len(ps) > 0 {
		products.SearchContributor = func(ctx context.Context, q string) ([]int64, error) {
			var out []int64
			for _, p := range ps {
				if ids, err := p.Match(ctx, q); err == nil {
					out = append(out, ids...)
				}
			}
			return out, nil
		}
	}
	if rs := plugin.RuleSuppliers(); len(rs) > 0 {
		products.RuleSupplierFor = func(ctx context.Context, ids []int64) (map[int64]products.RuleSupplierOf, error) {
			out := map[int64]products.RuleSupplierOf{}
			for _, r := range rs { // the first answer per product wins
				m, err := r.For(ctx, ids)
				if err != nil {
					return nil, err
				}
				for id, v := range m {
					if _, ok := out[id]; !ok {
						out[id] = products.RuleSupplierOf{SupplierID: v.SupplierID, Why: v.Why}
					}
				}
			}
			return out, nil
		}
		products.RuleSupplierProducts = func(ctx context.Context, supplierID int64) ([]int64, error) {
			var out []int64
			for _, r := range rs {
				ids, err := r.Products(ctx, supplierID)
				if err != nil {
					return nil, err
				}
				out = append(out, ids...)
			}
			return out, nil
		}
	}
	if len(plugin.FreezeGuards()) > 0 {
		stock.FreezeRefusals = plugin.FreezeRefusals
	}
}

func detailRows[P any](ctx context.Context, id int64, rows func(P) func(context.Context, int64) ([]plugin.DetailRow, error), ps []P) []products.DetailRow {
	var out []products.DetailRow
	for _, p := range ps {
		rs, err := rows(p)(ctx, id)
		if err != nil {
			continue
		}
		for _, r := range rs {
			out = append(out, products.DetailRow{Label: r.Label, Value: r.Value})
		}
	}
	return out
}
