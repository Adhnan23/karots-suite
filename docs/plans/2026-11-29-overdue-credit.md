# Overdue credit (2026-11-29)

The admin sees who owes, how much and **for how long**, and who is **overdue**. No messages to customers.

User's decisions (2026-11-29): payments pay the oldest bills first (FIFO aging, changes RPT-20); overdue after the
shop's days, which a customer can override (like suppliers' expiry warn days); shown on Customer dues, the dashboard
and the customer's page.

Today's bug: a credit sale keeps `status = 'credit'` after it is paid, so "Oldest unpaid" is the oldest credit sale
ever — a regular who pays every month reads 400 days.

## Design

- **Aging (pure):** `customers.Age(entries, balance, now)` over the statement's lines. A return's credit comes off its
  own bill (same receipt) first; every other credit (payments, kept change, a negative opening) pays the oldest debit
  first. What's left of each debit is aged by its date (opening = the customer's made date, a bounced cheque = its
  bounce day). Returns the oldest unpaid date and the balance split into 0–30 / 31–60 / 61–90 / 90+.
  If the lines don't reach the balance (history before payments were logged), the rest is the oldest line's age.
- **Dues** (`customers.Service.Dues`): every owing customer + their aging + overdue days. ponytail: one statement per
  owing customer (5 queries each); a set-based query if a shop has thousands of debtors.
- **Overdue days:** `settings.customer_overdue_days` (default 30, 0 = never) and `customers.overdue_days` (NULL =
  the shop's). Overdue = oldest unpaid older than the days. Never touches the till (never stop a sale).
- **Screens:** Customer dues — Overdue KPI (amount, count), "overdue" tag, Overdue only filter, buckets by bill age;
  dashboard — an Overdue tile to the report; customer page — "oldest unpaid 12 Sep · 45 days" + overdue tag; customer
  form — "Overdue after (days)", blank = the shop's; Settings → Customers — the shop's days.

## Tasks

- [ ] 1. Rule book: CUST-18 (aging), CUST-19 (overdue), RPT-20 (buckets by bill age), grid row "Overdue days set".
- [ ] 2. `Age` + unit tests; battle `TestCUST18_*` / `TestRPT20_*` failing first; `Dues` service; the dues API on it.
- [ ] 3. Migration 00043; settings + customer DTOs (`make types`); overdue on dues, dashboard, customer detail;
      battle `TestCUST19_*`.
- [ ] 4. UI: dues, dashboard tile, customer page, customer form, settings field; shots at 360 px + desktop, both modes.
- [ ] 5. Docs: guide (customers, reports, settings), README grid if headline, docs shots, status; `make test-all`.
