# Food (FOOD) — stage 1: the kitchen review

Design: git history of `docs/specs/food-stage1.md` (deleted when stage 1 was done); what's next: `docs/specs/food-dining.md`.
Code: `plugins/food` (figures.go, overview.go, counts.go, reviews.go, learn.go / apply.go, menu.go, swap.go, api.go),
`web/src/plugins/food` (Food page, Menu, Kitchen setup, To the kitchen, Kitchen buy); battle in `plugins/food/battle`.
Tables: `food_reviews`, `food_review_lines`, `food_recipe_first`, `food_recipe_changes`, `food_settings`.

## The words the rules use

- **Ingredient** — a frozen product (`products.stock_frozen`) used in at least one recipe (`product_recipes`).
  **In the store** = core's "in storage" (counted); **in the kitchen** = core's "out for sale" (not counted).
- **Menu item** — a service product with a recipe. Selling one books its frozen ingredients' cost and moves no stock
  (core, STK-12).
- **Put out** (a period) — the worth of ingredients' `to_shelf` movements going out to the kitchen, less those coming
  back (a kitchen write-off returns the item by `to_shelf` before booking the damage, STK-8). Market buys straight to
  the kitchen are put out too (STK-25).
- **Should have used** (a period) — the cost of every recipe dish made and sold: `cost_price × quantity`. A returned dish stays in (it was
  cooked); core books its cost as a loss (RET-11), so it shows once.
- **Gap** = Put out − Should have used. **Profit (food view)** = Finance's net profit, which carries −Gap as a line.
- **Ratio** (an ingredient, a review) = put out quantity ÷ expected quantity (sold × today's recipe amount).
- **Review** — a week (Mon–Sun) or month in the shop's day; **closed** = its figures stored.

## The grid

Columns: **Do** · **Store** (in the store / in the kitchen, never below zero) · **Money** (purchase, payment, P&L) ·
**Review** (the figures) · **Learn** (suggestions) · **Undo** · **Faults** (power cut, twice, two at once).

| Feature | Do | Store | Money | Review | Learn | Undo | Faults |
|---|---|---|---|---|---|---|---|
| Kitchen setup: freeze ingredients | FOOD-10 | STK-12 | — a | FOOD-2 | — b | STK-12 | PLG-5,6 |
| To the kitchen (Put out) | FOOD-1 | FOOD-1, STK-12 | — a | FOOD-2 | FOOD-7 | — c | STK-23 |
| Kitchen write-off (waste recorded) | FOOD-1 | STK-8 | STK-8 | FOOD-2 | FOOD-7 | — c | STK-23 |
| Kitchen buy (Market or a supplier), straight to the kitchen | FOOD-8 | STK-25 | FOOD-8 | FOOD-2 | FOOD-7 | — c | FOOD-8 |
| Kitchen buy, into the store (Detailed) | FOOD-8 | STK-6 | FOOD-8 | — d | — b | — c | FOOD-8 |
| Menu item sold / returned | — e | STK-12 | — e | FOOD-3 | FOOD-7 | RET | — e |
| Review: see a period | FOOD-4 | — a | FOOD-4, RPT-39 | FOOD-2,3,4 | — b | — a | — f |
| Review: close / leave out of learning | FOOD-5 | — a | — a | FOOD-5 | FOOD-7 | FOOD-5 | PLG-6 |
| Suggestion: apply / dismiss | FOOD-6 | — a | — a | FOOD-5 | FOOD-6,7 | FOOD-6 | PLG-4,6 |
| Creep warning | FOOD-6 | — a | — a | — a | FOOD-6 | — a | — f |
| Menu: a dish made or edited (+ new ingredients) | FOOD-12 | FOOD-12 | FOOD-12 | FOOD-3 | — b | — h | FOOD-12, PLG-4 |
| Swap an ingredient (and back) | FOOD-13 | — a | — a | FOOD-13 | FOOD-13 | FOOD-13 | FOOD-13, PLG-4 |
| Ingredient or dish merged (core) | FOOD-11 | — e | — a | FOOD-11 | FOOD-11 | — g | PLG-4 |
| Count what's left (optional) | FOOD-15 | — i | — a | FOOD-15 | — b | FOOD-15 | FOOD-15, PLG-4 |
| Detailed kitchen switched on / off | FOOD-14 | — a | — a | FOOD-14 | FOOD-14 | FOOD-14 | — f |
| Food not compiled in | FOOD-9 | FOOD-9 | FOOD-9 | — a | — a | — a | — f |

- `— a` Nothing moves.
- `— b` No figure the learning reads.
- `— c` No undo: put right by the opposite action (put back by a kitchen write-off, a count), both stay on the list.
- `— d` Stock in the store isn't used until put out.
- `— e` Core's sale and return rules (area 1) hold unchanged.
- `— f` Read-only.
- `— g` Core's product merge has no undo; Food follows it.
- `— i` Food keeps the count itself: core's stock never changes for it.
- `— h` Edited again (a dish is never deleted from the Menu: core's Disable does that).

## Rules

```
FOOD-1  To the kitchen and a kitchen write-off move exactly the quantity typed, through core's own actions
        (Put out, write-off), each naming who; the store never goes below zero (refused as core refuses).
        A sales person may put out (core allows it) but never a Market buy (it pays).
        Checked by: example, ledgercheck (core's STK checks).

FOOD-2  Put out (worth) for a period = Σ of its ingredients' to_shelf movements out minus back, to the cent,
        for exactly the movements dated in the shop's days of the period.
        Checked by: example (a closed review equals the live figures at close), ledgercheck (a stored
        review's put out = Σ its lines).

FOOD-3  Should have used for a period = Σ cost_price × quantity over non-void sale lines of services with a
        recipe, to the cent; a void sale leaves it. A return leaves it too: the dish was cooked and core books
        its cost as a loss (RET-11) — lowering it as well would count that cost twice on Finance (user,
        2026-11-30).
        Checked by: example. (A stored review is never recomputed: FOOD-5 says later changes leave it.)

FOOD-4  Gap = Used (FOOD-15: put out, adjusted by the counts) − Should have used. Finance carries it as the
        line "Kitchen costs" = −Gap for the same
        range (RPT-39; it was "Kitchen used beyond the recipes" — with dishes that have no recipe that read as
        waste, user 2026-11-30), so Finance's net profit already is the food view's profit; the Food page shows
        that same figure (never subtracts the Gap a second time).
        Checked by: example (both pages, the same period), ledgercheck (stored gap = put out − should).

FOOD-5  A closed review's stored figures never change when later sales, returns, recipes, prices or
        movements change; reopening is refused. Leaving it out of learning (with a note) changes only that.
        Closing the same period twice closes it once.
        Checked by: example, faults (twice, two at once, a failure at every statement), ledgercheck (a note when
        left out; a Monday week or a calendar month).

FOOD-6  Food never changes a recipe without the owner's Apply. Apply changes only the suggested ingredient, in
        every recipe that uses it, by the shown ratio (an amount per dish × ratio to 6 places, a yield ÷ ratio to 4, as core stores them),
        refused if the suggestion changed since it was shown, through
        core's recipe save (whole recipe, one transaction), and records who, when, before and after. A
        dismissed suggestion comes back only with new qualifying reviews. Creep: an amount more than 3 ×
        the tolerance above its first value shows as creep, however many steps it took.
        Checked by: example, faults (a failure leaves every recipe as it was).

FOOD-7  A suggestion needs 3 closed reviews, not left out, whose ratios for that ingredient sit on the same
        side of 1 by more than the tolerance (default 5 %); its ratio is their average.
        Checked by: example (tables of ratios).

FOOD-8  Kitchen buy is one core walk-in delivery, in one transaction with its payment: from the Market (small
        buys: one supplier for them all) it's paid in full now from the till or a locker — the Market is never
        owed; from any other supplier it's paid now or on credit like any delivery. Whatever it buys becomes a
        kitchen item (FOOD-14); "Straight to the kitchen" puts every line out (STK-25), so the
        store is unchanged. A power cut leaves all of it or none; sent twice, it's booked once.
        Checked by: example, faults (power cut, twice).

FOOD-9  With Food not compiled in, every core figure is what core alone computes (no P&L line, no tab), and
        frozen ingredients stay frozen and sell as core sells them.
        Checked by: example (core-only build).

FOOD-10 Kitchen setup sets up only products the owner picks: through core's freeze (STK-12) and core's not for
        sale (SALE-57: the till never offers an ingredient). It never
        unfreezes or changes a recipe by itself.
        Checked by: example.

FOOD-11 A product merge (core's ProductMerger) leaves no Food row on the merged-away product: a closed
        review's line moves to the kept product, and a review holding both becomes one line with the
        quantities and worth added and the ratio worked out again (its totals never change, FOOD-5); a
        recipe amount's first value and the suggestion history move with it, the kept product's own first
        value winning, as core keeps the kept product's recipe line. Learning carries on from the moved
        history. (Decided 2026-11-30, the user left it to me.)
        Checked by: example, ledgercheck (no Food row names a merged-away product).

FOOD-12 Menu: a dish is a core service and its recipe is core's — never a second store. Saving a dish writes, in
        one transaction, its new ingredients (stocked products, counted in storage and not for sale, SALE-57), the
        service (name, price, category; a new one in the shop's default unit) and its whole list of ingredients
        through core's recipe save (the recipe's cost lines stay). Amounts are typed in kitchen units — grams for
        a kg ingredient, ml for a litre one, its own unit otherwise — and stored in the ingredient's unit (80 g →
        0.08 kg). Cost per plate = Σ amount × the ingredient's cost price; profit per plate = price − that. A dish
        with a "makes n" line is edited in Services, not here. A failure at any step leaves nothing behind.
        Checked by: example, faults (a failure at every statement), unit tests (kitchen units).

FOOD-13 Swap: "use B instead of A" changes, in one transaction through core's recipe save, every chosen dish
        that uses A: A's line becomes B at A's amount × the factor typed (1 = the same), added to B's amount if the
        dish already has B. It is recorded (who, when, each dish before → after); Swap back is a swap the other way.
        Learning starts fresh for both ingredients: only weeks that start after the swap can suggest for them.
        Checked by: example, faults (a failure leaves every recipe as it was).

FOOD-14 Simple first (user, 2026-11-30, after looking at how restaurant systems work): Food starts with
        nothing to learn. Kitchen items are set up once, kitchen buys go straight to the kitchen (Market buy),
        and a dish is a name and a price. The Food page reads, for a week or month: Spent on the kitchen (put
        out, FOOD-2), Food sales (the dishes' revenue as Finance counts it: services that aren't pass-through,
        after bill discounts, tax and returns), Food cost % = spent (or used, FOOD-15) ÷ food sales, and
        Profit = Finance's net profit. "Detailed kitchen" (off by default) shows recipes, the recipe check,
        suggestions, closing reviews and Swap; switching it on or off never changes a figure.
        When spending runs ahead of sales in a period with no count of its own (a big market day, a Monday
        morning), the page says so in words, with the usual food cost % of the 28 days before it as a guide
        to what was really used. The guide is never written into any figure.
        Checked by: example.

FOOD-15 Count what's left (optional): a count of kitchen items (usually the 5–10 dearest) is kept for its
        day, one per day (saving that day again replaces it), each item at its cost price then. Food never
        changes core's stock for it. Every period reads Food used = put out + left before − left after, where
        left before = the latest count on or before the day before it starts and left after = the latest
        count on or before its last day (none = 0). So food still in the kitchen is never a cost until it's
        used, and periods add up: each count moves its leftovers into the next period, never twice (the
        periodic inventory method, user 2026-11-30: profit went negative on big buying days). A period with
        no count of its own reads spent. An item a count leaves out is taken as none left. A count entered
        late moves the periods around it, as a stock-take does. Kitchen setup shows the last count's day (or
        that there's none yet), as a reminder; nothing is ever forced.
        Checked by: example (week and Finance agree; consecutive weeks add up to their month), faults.

FOOD-16 The recipe check is only trusted when the sales can say what was used: in a period where a dish
        with no recipe sold, no ingredient line has a ratio, so no suggestion comes from it, and the review
        names those dishes and their plates.
        Checked by: example.
```
