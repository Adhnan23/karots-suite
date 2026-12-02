# Food stage 2 — the dish at the till (design, 2026-12-02)

Design only; the plan and the build come in their own session. Parent idea: `docs/specs/food-dining.md` (stage 2 row +
"After stage 1's hand testing"). Stage 1 is built (FOOD-1–16). Since then core gained **product pictures** (PIC-1–5)
and **families** (VAR-1–24), and stage 2 sits on both: the user's order was "core first — pictures, then variants;
Food stage 2 after, on the same till picker".

Every part is a Food switch (Food → Settings, off by default except where said): a one-PC barotta shop turns on only
what it wants. Nothing here touches money outside the normal Pay ([[plugin-money-via-till]]); nothing stops a sale.

## What core already gives (checked in code)

| Need | Core today | Where |
|---|---|---|
| Dish = a service with a recipe; selling it draws the recipe | yes | `service_lines.go` ~279 |
| A per-line price on a service | `PriceOverride`, services only | `service_lines.go:210` |
| Dish + extras kept as one block, each line priced as given, removed whole | `TillApi.addServiceGroup` | `slots.ts` |
| Explicit components on a service line (scaled recipe) | `ServiceLineInput.components` | `cart/types.ts` |
| A plugin opens its panel instead of adding the picked product | `TillMenuRoot.claims` | `slots.ts` |
| Sale-level plugin notes, kept on hold / resume, handed to after-sale | `saleMeta` / `tillAfterSale` | `slots.ts` |
| Dish photos on till cards, picture backups | PIC-1–5, BAK-13–15 | done |
| One-level-at-a-time picker, one product per option | families | done — **but a service can't be a variant** (`families/group.go:154`) |

## Decisions

### 1. Sizes = a core family of dishes (needs the user's yes: core change)
"Kottu" with level Size: Small / Full; "Tea" with Size: Cup / Mug. Each size is its own service with its **own recipe**
and own price — exactly a variant. Core change: **families may hold services** (all members alike: a family is all
services or all goods; a service family has no stock, expiry, serials or buying grid). No new Food tables, and the
till, Pocket, Shelf, sheets and reports already fold families. Rule: a new VAR row; the "a service can't be a variant"
refusal becomes "a service and a stocked product can't share a family".
Food's part (Detailed kitchen on): making a size offers its recipe as the first size's × a **factor** (Half = 0.5),
pre-filled and editable — the owner's guess, learnt later like any recipe (FOOD learning, owner approves).

### 2. Add-ons
An add-on is a plain service (extra egg, cheese, parcel box), optionally with a recipe (it then draws ingredients like
any dish). Food keeps **add-on sets**: a name, its add-ons, **pick one** (which milk: condensed / powder — required)
or **any** (extras), and which dishes or categories it attaches to.
At the till, Food `claims` a dish that has a set (or notes, §3) and opens a small panel: the dish's sets, notes, qty,
Add. It adds one `addServiceGroup` (label = dish name): the dish line + one line per add-on, each at its own price. A
dish with no set and no notes is never claimed — it adds as today, one tap.
Returns: the lines return like any service lines; the review counts each add-on's recipe in "should".

### 3. Notes for the kitchen
The shop sets **quick notes** (less spicy, no onion, extra gravy) + free text. A note rides the dish line's `plugin`
data (kept on hold / resume) and Food stores it after the sale (`food_line_notes`: sale, line, note). It shows on the
cart line, **never on the receipt**; stage 3's kitchen slip prints it.
To verify in the plan: that `tillAfterSale` hands each line's plugin data with its sale item id; if not, add the
generic seam "after-sale hooks see each line's plugin data and its id" (core, any plugin).

### 4. Custom price ("make one for Rs 1,500")
In the dish panel: **Own price**, a typed amount → `PriceOverride`. Who may: Food setting (everyone / managers and
admins). Detailed kitchen: the line's components are the recipe × typed ÷ menu price, so the review's "should"
follows what was really made. Marked on the line and listed in the Dishes view (§7) so the owner sees how often.

### 5. Eat in / Takeaway price
A dish may have a **takeaway price** (empty = same price). With the switch on, the till shows an **Eat in | Takeaway**
chip (cart hint); the choice is `saleMeta.foodOrder` (kept on hold). On Takeaway, Food claims dishes that have a
takeaway price and adds them priced by `PriceOverride`; switching the chip re-prices the Food lines already in the
cart. The order type is stored per sale (`food_sale_orders`) for the Dishes view. Delivery and app types (PickMe, Uber
Eats) are stage 3, as the parent spec says — the same column, more values.

### 6. Off today
A Menu tick per dish: **Off today** (resets by itself at the next shop day — stored with its date). On a pick, Food
claims an off dish and says "Kottu is off today" with **Sell anyway** (never stop a sale). Dining's QR menu and menu
screens (stages 5–6) hide it. A greyed till card would need a generic "card badge" slot — add it only if the plan
finds it small; claiming on pick is enough for stage 2.

### 7. Dishes view (Food page tab)
For a period (Food's period picker): per dish — plates, sales, share %, trend against the previous period, custom-price
count, eat in vs takeaway; **slow dishes** (no or few plates). With recipes: food cost % and the **menu matrix**
(popularity ≥ 70% of an even share × margin vs the average margin): Stars, Popular but thin, Profitable but rare, Drop.
Sizes fold under their family (as core's lists do), expandable. Works at 360px.

### 8. Dishes in Combos (needs the user's yes: CMB-1 change)
Combos refuses services today (CMB-1). Change: plain services (not pass-through) may be members — "Kottu + tea Rs 900".
To verify in the plan: combos ring through `addGroup` (product members); a service member then needs either
`addGroup` to accept services or combos to use `addServiceGroup`, inside the Combos plugin only.

### 9. Photos
Nothing new: PIC-1–5. Food's Dish sheet shows the dish's picture and links to set it.

## Pocket Cashier
Food's claimed panel and the Eat in / Takeaway chip run on the phone through the same slots; Pocket adds
`offline/routes/food.ts` for the panel's reads (sets, notes, takeaway prices, off today) and the after-sale write.
In Pocket, never in Food (AGENTS hard rule).

## Rules to write first (`docs/rules/plugins/food.md`, FOOD-17 on; grid rows filled for return, hold / resume,
Pocket offline, product merge, review)
Sizes (VAR row + FOOD factor), add-on sets (pick one required, any), notes (not on receipt, kept on hold), custom price
(who may, scaled components), takeaway price (re-price on switch), off today (resets, Sell anyway), Dishes view figures,
Combos with services (CMB-1 changed).

## Questions for the user (yes / no, before the plan)
1. **Families may hold services** (dish sizes as a core family; changes the VAR refusal) — yes?
2. **Combos may hold dishes** (CMB-1 changed to allow plain services) — yes?
Prices: stage 2 is part of Food; no new price row.

## Order of the build (next session)
Rules → (1) services in families (core) → (2) add-on sets + panel → (3) notes → (4) custom price → (5) takeaway →
(6) off today → (7) Dishes view → (8) Combos → Pocket route → docs, shots, battle machine, mutants, full run.
