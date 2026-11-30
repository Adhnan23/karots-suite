# Food stage 1 — Blind close + the kitchen review (design)

Part of [food-dining.md](food-dining.md) (the whole idea). Designed 2026-11-30; the user handed the decisions to me
("do carefully"). Every core fact below was read in the code; "check in plan" marks the few to confirm with a test
before relying on them.

**What a shop gets:** the cashier answers for the cash (Part A, core, every shop kind); the owner sees from home what
the kitchen used against what was sold, and real profit, with no nightly counting (Part B, plugin `food`).

---

## Part A — Blind close (core)

### What changes
- **Users → a person → "Blind close"** tick (a `users.blind_close` column, wired like `can_use_shelf`:
  `internal/features/auth`, `middleware/flags.go`, `/me`). Everyone starts unticked: nothing changes at a shop until
  the owner ticks someone. Admins and managers are never blind, whatever their tick (it isn't offered for them).
- **Settings → Till & cash → "Show over / short after the count"** (`settings.blind_show_difference`, default off):
  whether a blind cashier sees the difference once their count is saved.

### Rules (new, `docs/rules/money.md`)
- **DRAW-21** A blind cashier is never told the drawer's expected cash, nor anything it can be worked out from (cash
  sales, pay-ins, withdrawals, the drawer's total), while selling, moving money or closing — on the till, the counter,
  Pocket Cashier, printed slips, or in any answer the server sends them. What they typed themselves (their opening
  count, their closing count) they may see. *Hidden by the server, not only the screen.*
- **DRAW-22** A blind cashier's close stores counted, expected and the difference exactly as any close (DRAW-1); they
  see the difference afterwards only when the shop's "Show over / short after the count" is on. Admin and manager
  always see every figure (Tills, the Z report, Close for them).
- **DRAW-23** A refusal for a blind cashier never names the amount: "the till hasn't enough cash for this" instead of
  "the till only has Rs …" (`cashflow.go:352`). The refusal itself is unchanged (DRAW-3, DRAW-16).

### Where the expected cash leaks today (all to close)
| Place | File | For a blind cashier |
|---|---|---|
| Drawer state (`DrawerSummary`: cashSales, payIns, withdrawals, expected) | `internal/api/till_drawer.go`, `dto_drawer.go` | the server sends these as "" |
| Close result (expectedCash, difference) | same | expected ""; difference only with the setting on |
| Drawer pill (cash in drawer) | `web/src/features/till/drawer/DrawerPill.tsx` | no amount |
| Close dialog "Expected in the drawer" | `CloseRegister.tsx:82, 103` | not shown |
| Money move "In the drawer now", withdraw check | `MoneyMove.tsx:33, 60` | not shown; the server refuses (DRAW-23) |
| Pay screen "In drawer", short-for-change | `web/src/features/till/pay/ChangeBanner.tsx:33, 97` | not shown |
| Counter X / Z read | `web/src/features/counter/receipts/ZPage.tsx:56`, `counter_z.go` | expected / difference only per DRAW-22 |
| The printed close / Z slip | `internal/escpos` (close receipt) — check in plan | same as the screen |
| Pocket Cashier drawer + offline copy (`CopySession.Expected`, `pocketcashier/drawer.ts`) | `dto_copy.go`, `web/src/plugins/pocketcashier` | "" from the server; Pocket hides its own running figure for a blind cashier (the change is in Pocket, from its side) |

Not in scope: Recharge's device float counts ("expected float" per device) — a plugin's float, not the cash drawer;
add later only if a shop asks.

### Tests
Battle cases per rule (`cases_money_test.go`): a blind cashier's drawer, close, money move, Z read and copy carry no
expected; the stored close is identical to a seen one (ledgercheck DRAW-1 unchanged); refusals carry no amount.
Playwright: the till as a blind cashier shows no amount anywhere on drawer / Pay / close.

---

## Part B — Food stage 1 (plugin `food`)

### The model (built on core's stock freeze, STK-12)
- **Ingredients** (flour, oil, eggs, milk powder, chicken…) are **frozen** products. **In storage** is counted
  (deliveries go there). **In the kitchen** is not counted. Food's pages say "in the store" / "in the kitchen"; core's
  own words ("in storage" / "out for sale") stay as they are.
- **Menu items** (barotta, kottu, tea, omelette) are **services with recipes** (core `product_recipes`). Selling one
  costs its frozen ingredients at their cost price and moves no stock (`service_lines.go`, frozen branch) — never a
  `CONSUMABLE_SHORT`, never a found-at-till correction.
- **Bought-in food** (short eats with 3–7 day expiry, soft drinks) stays **ordinary products** with lots and expiry,
  counted and sold as any shop does; waste is a core write-off (damage).
- Curry and other things nobody can count: an ingredient row "Curry (made)" priced per serving is allowed, or simply
  no recipe line — the review then shows it in money only, inside the total.

### Screens
1. **Food → Kitchen setup** (admin): a checklist that reads core — which recipe ingredients aren't frozen yet
   (one tap freezes them, core `/stock/freeze`), which menu items have no recipe, how long since storage was
   counted. Recipes themselves are edited where core edits them (the service's recipe), never a second editor.
2. **To the kitchen** (till tab + admin): the store's ingredients with what's in the store; tap one, type the
   quantity, done → core **Put out** (`/stock/:id/to-shelf`, every till user, refused beyond what's in the store,
   recorded with who / when / worth). Whoever holds the store key records it (cashier or owner).
3. **Market buy** (till tab + admin): supplier defaults to a "Market" supplier Food creates once; lines of ingredient
   + qty + amount; paid now from the till or a locker; **"Straight to the kitchen"** ticked by default. Uses core's
   walk-in delivery (`CounterReceiveWalkIn`: purchase + pay now, one transaction).
4. **Kitchen review** (admin and manager; the owner from home over Tailscale as today): pick week (Mon–Sun) or month;
   the figures below; per ingredient table; **Close review** stores the figures so history never shifts.

### Core seams Part B needs (generic)
- **Deliver straight out:** on a walk-in delivery, a line of a frozen product may be marked *out on arrival*: the
  purchase adds it to storage and puts it out in the **same transaction** (a to_shelf movement). Any frozen shop can
  use it ("goods went straight onto the shelf"). New STK rule; `counter_receive.go` + `stock.MoveToShelf` gets a
  transaction variant.
- **Plugin P&L lines may be negative:** `plugin.PLIncome` amounts already add into net profit
  (`admin_finance.go:64`) but `FinancePage.tsx:97` always prints "+". Show the sign from the amount. Food adds one
  line: **"Kitchen costs"** (−gap), so core's Finance page is right for a food shop too.

### The figures (period = [from, to) in the shop's day)
- **Ingredients** = frozen products used in at least one recipe.
- **Put out** = Σ worth of to_shelf movements of ingredients going **out** in the period (including market buys
  straight to the kitchen), minus those coming **back** (STK-8: a kitchen write-off first returns the item by to_shelf,
  then books the damage — so recorded kitchen waste leaves the gap and shows as a loss instead). *Check in plan: the
  sign and worth of to_shelf in both directions, with a test.*
- **Should have used** = Σ over sale lines of services with a recipe: cost_price × qty, returned or not. This is the
  cost booked at the time of sale; a returned dish's cost moves to Losses (RET-11), so it stays here once.
- **Gap** = Put out − Should have used. Positive: more left the store than the sales explain (waste not recorded,
  staff food, theft, a recipe too small, or a cost price that moved). Negative: recipes too big, or the kitchen is
  using up what it already held.
- **Profit (food view)** = Finance's net profit for the period, which already carries Food's line "Kitchen used
  beyond the recipes" (−Gap). The review shows that figure; it never subtracts the Gap a second time.
- **Per ingredient** (quantities): put out (net) vs expected = Σ sold (returns included: they were cooked) × today's recipe amount. The
  page says it uses today's recipes. Price changes affect money only, never these quantities.

### Recipes that learn
- Each closed review keeps, per ingredient, **ratio = put out ÷ expected** (when both > 0).
- After **3 closed reviews** whose ratios sit on the same side of 1 by more than the shop's tolerance (default 5%),
  Food suggests: "Barotta uses about 56 g flour, not 50 g." The suggestion scales the ingredient in **every** recipe
  that uses it by the average ratio (it can't know which dish took the extra; the page says so).
- **Never silent:** the owner taps **Apply** (core's recipe save, the whole recipe replaced as core does) or
  **Dismiss**. Each applied change is kept (who, when, before → after).
- **Creep:** Food remembers each ingredient amount's **first** value; when the current one has grown past the
  tolerance × 3 (15%) from it through applied steps, the review shows it in red even if each step was small.
- **Leave out of learning:** a closed review can be marked (with a note): a stock-up week, a festival, a broken
  freezer. Its figures still count for profit.
- Storage counts: the review shows days since the store was last counted (core stock-take) and suggests one after
  30 days; a count's difference is core's adjustment, already in profit.

### Food's own data (own migrations, `goose_db_version_food`)
- `food_reviews` (period, kind week / month, closed_by / at, left_out + note, the stored totals).
- `food_review_lines` (review, ingredient, put out qty / worth, expected qty, ratio).
- `food_recipe_first` (recipe product, ingredient, first amount) and `food_recipe_changes` (who, when, before, after).
- Settings: tolerance %, review kind default, the Market supplier id.
Nothing of core's is written except through core's own services (freeze, put out, delivery, recipe save).

### Rules (new, `docs/rules/plugins/food.md`)
- **FOOD-1** Put out, Market buy and kitchen write-offs move exactly the quantities typed; the store never goes below
  zero (core STK-12 refusal); every one names who.
- **FOOD-2** Put out (worth) in a period = Σ of its to_shelf movements of ingredients, out minus back, to the cent.
- **FOOD-3** Should have used = the cost of recipe sale lines, returns included (RET-11 books a
  returned dish as a loss), to the cent.
- **FOOD-4** Gap = Put out − Should; Finance's "Kitchen costs" line = −Gap for the same period, so
  Finance's net profit is the food view's profit (the review never subtracts the Gap twice).
- **FOOD-5** A closed review never changes when later sales, returns, recipes or prices change.
- **FOOD-6** A recipe is never changed by Food without the owner's Apply; Apply changes only the suggested
  ingredient, in every recipe that uses it, by the shown ratio, rounded to the unit's precision.
- **FOOD-7** A left-out review never feeds a suggestion; a suggestion needs 3 qualifying closed reviews.
- **FOOD-8** Market buy with "Straight to the kitchen" leaves the store unchanged and puts the whole quantity out, in
  one transaction with the purchase and its payment; a power cut leaves all of it or none.
- **FOOD-9** Turning Food off (plugin not compiled in) leaves every core figure as core alone computes it; frozen
  products stay frozen.
Each with a battle case; ledgercheck gets FOOD-2/3/4 recomputed from rows.

### Who may do what
- To the kitchen, Market buy: every till user except a sales person (they never handle money; Put out alone is
  allowed for them in core, but Market buy pays). Admin anywhere.
- Kitchen review, Apply / Dismiss, Close review, Kitchen setup: admin; manager sees the review.

### Pocket Cashier
To the kitchen and Market buy are till tabs; Pocket picks them up from its own side later (AGENTS rule), with a route
file for offline. Not in stage 1's first cut; the plan says when.

### Docs, demo, legal (when built)
`docs/guide/plugins/food.md`, README plugin table, `shots.spec.ts` — which needs a **food shop in the Demo Room**
(user: after Food and Dining are built and fully verified, two food shops — a small restaurant and a fancy one;
see food-dining.md). Stage 1's guide shots come from the dev shop until then. Price in Shop Rules §15: **ask the user.**

### Not in stage 1
Menu sizes / add-ons / order types / prices per type (stage 2), kitchen slips, printer roles, open bills, delivery
(stage 3), Dining (4–5).

## Revision after hand testing (user, 2026-11-30)

Research on how restaurant systems work (Toast/xtraCHEF, Square, Petpooja, Loyverse, MarginEdge) and the user's
"restaurants don't like things that make their work more complicated" turned Food into three levels:

1. **Simple (default):** set up kitchen items once, Market buy straight to the kitchen, dishes are a name and a
   price. The Food page: spent on the kitchen, food sales, **food cost %**, profit, and the trend (FOOD-14).
2. **Count what's left (optional):** the 5–10 dearest items at the end of a week or month; food used = left before
   + put out − left after, the standard restaurant formula (FOOD-15).
3. **Detailed kitchen (a switch):** recipes, the recipe check (actual vs recipes), suggestions, closing reviews,
   Swap — as built in Tasks 8–11. The recipe check only counts in periods where every dish sold has a recipe
   (FOOD-16). No estimated per-dish cost without a recipe: one honest food cost % instead.
