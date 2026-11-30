// Package battle is Food's battle tests in a binary of their own (plugin hooks
// are process-wide): a throwaway shop on the real server with Food compiled in.
package battle

import (
	"os"
	"testing"

	"karots-suite/internal/ledgercheck/ltest"
	_ "karots-suite/plugins/food"
)

func TestMain(m *testing.M) { os.Exit(ltest.Main(m)) }

type settings struct {
	ToleranceRatio   string `json:"toleranceRatio"`
	ReviewKind       string `json:"reviewKind"`
	MarketSupplierID int64  `json:"marketSupplierId"`
}

// Food's settings: defaults, a save by the admin, a refusal for the cashier.
func TestFOOD_Settings(t *testing.T) {
	s := ltest.Shared(t).Shop
	var got settings
	s.Must(t, s.Admin.Do("GET", "/api/v1/x/food/settings", nil, &got))
	if got.ToleranceRatio != "0.0500" || got.ReviewKind != "week" || got.MarketSupplierID != 0 {
		t.Errorf("defaults %+v", got)
	}
	s.Must(t, s.Admin.Do("PUT", "/api/v1/x/food/settings", settings{ToleranceRatio: "0.08", ReviewKind: "month"}, &got))
	if got.ToleranceRatio != "0.0800" || got.ReviewKind != "month" {
		t.Errorf("saved %+v", got)
	}
	if err := s.Admin.Do("PUT", "/api/v1/x/food/settings", settings{ToleranceRatio: "2", ReviewKind: "week"}, nil); err == nil {
		t.Error("a tolerance of 200% was taken")
	}
	if err := s.Cashier.Do("PUT", "/api/v1/x/food/settings", settings{ToleranceRatio: "0.05", ReviewKind: "week"}, nil); err == nil {
		t.Error("a cashier changed Food's settings")
	}
	s.Audit(t)
}

// PLG-7: every table Food makes is in its data group.
func TestPLG7_DataGroup(t *testing.T) {
	ltest.Shared(t)
	ltest.DataGroupHoldsTables(t, "food")
}
