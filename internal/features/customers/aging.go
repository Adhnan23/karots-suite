package customers

import (
	"context"
	"time"

	"karots-suite/internal/apperr"

	"github.com/shopspring/decimal"
)

// Aging is how long a customer's balance has been owed (CUST-18).
type Aging struct {
	Oldest  *time.Time         // the oldest debit still (partly) unpaid; nil when nothing is owed
	Days    int                // whole days since Oldest
	Buckets [4]decimal.Decimal // the balance by debt age: 0–30, 31–60, 61–90, over 90 days
}

// Age splits the statement's balance by the age of the debts still unpaid in
// it: a return's credit comes off its own bill first, every other credit pays
// the oldest debit first — so what is owed is the newest debits (CUST-18).
// A balance the lines don't reach (history before payments were logged) is
// as old as the oldest line, or the customer.
func Age(st *Statement, now time.Time) Aging {
	var a Aging
	left := st.Customer.OutstandingBalance
	if !left.IsPositive() {
		return a
	}
	type debit struct {
		at  time.Time
		amt decimal.Decimal
	}
	var debits []debit
	sale := map[string]int{} // receipt → its credit sale's debit
	for _, e := range st.Entries {
		switch {
		case e.Debit.IsPositive():
			if e.Kind == "Credit sale" {
				sale[e.Ref] = len(debits)
			}
			debits = append(debits, debit{e.Date, e.Debit})
		case e.Kind == "Return":
			if i, ok := sale[e.Ref]; ok {
				debits[i].amt = decimal.Max(debits[i].amt.Sub(e.Credit), decimal.Zero)
			}
		}
	}
	oldest := st.Customer.CreatedAt
	if len(debits) > 0 {
		oldest = debits[0].at
	}
	put := func(at time.Time, amt decimal.Decimal) {
		days := max(int(now.Sub(at).Hours()/24), 0)
		a.Buckets[Bucket(days)] = a.Buckets[Bucket(days)].Add(amt)
		if a.Oldest == nil || at.Before(*a.Oldest) {
			a.Oldest, a.Days = &at, days
		}
	}
	for i := len(debits) - 1; i >= 0 && left.IsPositive(); i-- {
		take := decimal.Min(left, debits[i].amt)
		if take.IsPositive() {
			put(debits[i].at, take)
			left = left.Sub(take)
		}
	}
	if left.IsPositive() {
		put(oldest, left)
	}
	return a
}

// Bucket is a debt age's bucket: 0–30, 31–60, 61–90, over 90 days.
func Bucket(days int) int { return min(max(days-1, 0)/30, 3) }

// Due is a customer who owes, and for how long.
type Due struct {
	Customer
	Aging
}

// Dues is every customer who owes (disabled ones too), biggest balance first,
// each aged by CUST-18.
// ponytail: one statement per debtor (5 queries each); a set-based query if a
// shop ever has thousands of debtors.
func (s *Service) Dues(ctx context.Context, now time.Time) ([]Due, error) {
	rows, err := s.repo.Owing(ctx)
	if err != nil {
		return nil, apperr.Internal("failed to list customer dues", err)
	}
	out := make([]Due, 0, len(rows))
	for _, c := range rows {
		st, err := s.Statement(ctx, c.ID)
		if err != nil {
			return nil, apperr.Internal("failed to age customer dues", err)
		}
		out = append(out, Due{Customer: c, Aging: Age(st, now)})
	}
	return out, nil
}
