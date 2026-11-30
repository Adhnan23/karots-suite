package food

import "github.com/shopspring/decimal"

var one = decimal.NewFromInt(1)

// Suggest reads an ingredient's ratios (put out ÷ expected), oldest first, from
// closed reviews not left out (FOOD-7): the last three all above 1 + tol, or all
// below 1 − tol, suggest their average, rounded to 4 places.
func Suggest(ratios []decimal.Decimal, tol decimal.Decimal) (decimal.Decimal, bool) {
	if len(ratios) < 3 {
		return decimal.Zero, false
	}
	last := ratios[len(ratios)-3:]
	hi, lo := one.Add(tol), one.Sub(tol)
	above, below := true, true
	sum := decimal.Zero
	for _, r := range last {
		above = above && r.GreaterThan(hi)
		below = below && r.LessThan(lo)
		sum = sum.Add(r)
	}
	if !above && !below {
		return decimal.Zero, false
	}
	return sum.DivRound(decimal.NewFromInt(3), 4), true
}

// Creep says an amount has grown more than 3 × the tolerance above its first
// value, however many steps it took (FOOD-6).
func Creep(first, now, tol decimal.Decimal) bool {
	return now.GreaterThan(first.Mul(one.Add(tol.Mul(decimal.NewFromInt(3)))))
}
