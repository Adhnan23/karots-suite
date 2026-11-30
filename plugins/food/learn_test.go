package food

import (
	"testing"

	"github.com/shopspring/decimal"
)

func decs(ss ...string) []decimal.Decimal {
	out := make([]decimal.Decimal, len(ss))
	for i, s := range ss {
		out[i] = decimal.RequireFromString(s)
	}
	return out
}

// FOOD-7: three ratios on the same side of 1 by more than the tolerance suggest their average.
func TestFOOD7_Suggest(t *testing.T) {
	tol := decimal.RequireFromString("0.05")
	for _, c := range []struct {
		ratios []string
		ok     bool
		avg    string
	}{
		{[]string{"1.12", "1.10", "1.13"}, true, "1.1167"},
		{[]string{"1.12", "0.98", "1.13"}, false, ""},
		{[]string{"1.12", "1.10"}, false, ""},
		{[]string{"0.90", "0.92", "0.91"}, true, "0.91"},
		{[]string{"1.05", "1.10", "1.10"}, false, ""},              // exactly 1 + tol is not beyond it
		{[]string{"0.80", "1.12", "1.10", "1.13"}, true, "1.1167"}, // only the last three count
		{[]string{"1.12", "1.10", "1.13", "1.00"}, false, ""},
	} {
		avg, ok := Suggest(decs(c.ratios...), tol)
		if ok != c.ok || (ok && !avg.Equal(decimal.RequireFromString(c.avg))) {
			t.Errorf("FOOD-7 %v: got %s %v, want %s %v", c.ratios, avg, ok, c.avg, c.ok)
		}
	}
}

// FOOD-6: creep is more than 3 × the tolerance above the first value.
func TestFOOD6_Creep(t *testing.T) {
	tol := decimal.RequireFromString("0.05")
	first := decimal.RequireFromString("0.050")
	if !Creep(first, decimal.RequireFromString("0.058"), tol) {
		t.Error("0.058 from 0.050 is creep")
	}
	if Creep(first, decimal.RequireFromString("0.057"), tol) || Creep(first, decimal.RequireFromString("0.0575"), tol) {
		t.Error("0.057 / 0.0575 from 0.050 is not creep")
	}
}
