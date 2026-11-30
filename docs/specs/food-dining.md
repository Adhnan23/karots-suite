# Food + Dining (plugins `food`, `dining`) — the whole idea

Planned with the user 2026-11-30 from what they saw at two kinds of place, plus research. The user handed the design
decisions to me ("you get whole control", "do carefully"); every claim about core below was checked in the code.
This file is the map for both plugins and the order they're built in; each stage gets its own detailed design (and
rule-book rows) before it's built.

## The two kinds of place

**A small barotta / tea shop.** Cooks in view, one cashier. A customer tells the cashier or cooks, waits while others'
food is made, gets it, pays, leaves; prices are asked out loud. Table people take orders at the table, bring food,
tell the cashier from memory, a bill comes; small tips. Tea: "which milk?" (condensed tin, Nespray packet) — a choice
that uses different stock. Short eats (some bought in with 3–7 day expiry, many made), barotta made several times a
day from flour + oil taken from storage, curry made and reheated for days (can't be counted), gas, ingredients
bought at the market. Today: no bills, the cashier shouts orders to the kitchen. **The owner** doesn't know what he
earns or where money goes; he wants to step away and watch from home.

**A high-end family restaurant** (many like it). "Dine in or takeaway?" at the door; phone-in home delivery with a
charge; some use own riders, some PickMe / Uber Eats. Prices differ by how you eat (packaging). Paper menu card, table
person takes the order, real chefs in the back (stations, or a head chef handing out work), bill brought to the table,
tips. Courses (starters, mains, desserts, extras like soda).

**The small shop's setup (user, 2026-11-30): one PC and the application — no printer, no barcodes.** The till already
works that way: with Settings → "Ask before printing" on, a sale ends on the change and *Start next sale (Enter)*,
and nothing prints unless asked (`SaleComplete.tsx`); items are tapped from the cashier menu. So stages 1–2 need no
printer, and kitchen slips (stage 3) are optional for such a shop: its cash is held by Blind close and its
ingredients by the review; a kitchen screen (stage 6) is its "no slip, no food" if it ever wants one.

## What leaks money (both kinds)

1. **Cash at the till** — the cashier is fully responsible for the drawer.
2. **Food made with no record** — the waiter's word is the only record; food can leave the kitchen unbilled.
3. **Ingredients** — waste, staff eating, stock walking out, recipes nobody measured.

Every control below answers one of these, without asking tired staff to count every night.

## Decisions

### 1. Cash: the cashier answers for it — **Blind close** (core, agreed by the user)
Core already gives each cashier their own session and stores counted − expected (DRAW-1, DRAW-6). But the cashier sees
the expected amount while closing (`CloseRegister.tsx` "Expected in the drawer") and on the drawer pill
(`DrawerPill.tsx`), so they can count to it. **New core setting, every shop kind:** with Blind close on, the cashier
never sees the expected cash, selling or closing; they count, save, then see over / short only if the owner allows;
admin always sees it. A new DRAW rule first. **Where (user, 2026-11-30): per person** — a *Blind close* tick on
the Users page (like *Sales person* / *Karots Shelf*; a `users` column; everyone starts unticked, so nothing changes
until the owner ticks someone); core Settings → "Till & cash" keeps one shop-wide switch, *Show over / short after the
count*, for blind cashiers. Admins and managers always see everything.

### 2. Food made: **no slip, no food**
Every order goes through the system and the kitchen slip prints from it. A slip always lands on a bill; a bill can't
be closed without being paid or cancelled with a reason. Cancelling something already sent prints a CANCEL slip at
that station and needs a reason (a cooked-then-cancelled plate shows in the review).

### 3. Ingredients: **a weekly / monthly review, no nightly counting** (agreed by the user)
The user's first idea was a nightly blind count; we replaced it. Built on core's **stock freeze** (checked):
- Ingredients are **frozen** products: what's **in storage** is counted (deliveries go there), what's **out** isn't.
- The kitchen taking a bag of flour = core's **Put out** (`to_shelf`, refused beyond on hand, recorded with who, when
  and worth). That's the storeroom issue real kitchens use.
- A frozen recipe component is **never drawn down and never "found at till"** — it costs the sale at its cost price
  (`service_lines.go`, the frozen branch). So selling barotta whose flour wasn't entered exactly can't pollute stock
  (an unfrozen component would trigger `CONSUMABLE_SHORT` / FoundAtTill corrections on every sale). A frozen product
  never shows as low, so no reorder nagging.
- **Used** in a period = worth put out to the kitchen + market buys that went straight to the kitchen.
  **Should have used** = the recipe cost of what was sold (already booked per sale as the line's cost).
  **Gap** = used − should, in rupees, per ingredient where it can be (flour), in money only where it can't (curry).
  Stocking up doesn't distort it: a bulk buy sits in storage until it's put out.
- **Profit** for the period = sales − food used − expenses (gas, wages: core expenses) − app commissions.
- **Recipes learn.** The owner's first guess (50 g flour per barotta); after a few reviews Food suggests the real
  figure (put out ÷ sold). **Never silent:** the owner taps yes, or theft would be learned as normal. A slow creep
  (50 → 52 → 55 → 58) is flagged even when each step is small; a period can be left out of learning.
- **Counts are optional:** core's stock-take on storage when the owner wants one, owner spot checks.
- Core's own P&L stays per sale; Food's review page is where a food shop's owner looks, from home.

### 4. Menu items are **services with recipes**
Core sells a service by expanding its stored recipe into components (`service_lines.go` ~279) and allows a price
override only on services (`service_lines.go:210`) — which is what per-order-type prices need. So a menu item (barotta,
kottu, tea) is a service product with a recipe; bought-in short eats stay ordinary products with lots and expiry.

### 5. Buying: **Market buy**
A purchase must have a supplier and goes through order → receive → bill (`purchases.supplier_id NOT NULL`). A food
shop buys onions for cash every morning. Food adds a quick **Market buy** (item, qty, amount, paid from the till or a
locker) that records a normal core purchase from a "Market" supplier and puts it straight out to the kitchen, through
core's own services (money through `cashflow`).

### 6. Printing: **printer roles** (core seam) + new slip kinds
The suite prints two kinds of thing: **receipts** (sales, returns, expenses, money moves, and plugin slips such as
Repairs' job slip, `slipTemplates` kind `repairs.job`) and **labels** (barcodes, plugin labels such as dosage). Every
plugin slip so far goes to the receipt printer; kitchen slips are the first that must go **elsewhere** (user,
2026-11-30). Core knows two printers per PC — receipt and label (`print_machines`, `settings.WithMachinePrinters`) — but any
printer on any PC is already a target (`machine://`, the system printer list). **New generic core seam:** a plugin
declares printer roles; Setup → Printing lists them with a printer pick; core prints a slip picture to a role. Food
declares one role per **kitchen station** the shop makes. A role with no printer falls back to the receipt printer —
an order is never stopped by a printer (never stop a sale).
New slip kinds (as `slipTemplates`, so they follow the shop's receipt style): **kitchen slip** (big text, no prices,
order type / table / ready-by, course, notes, ADD / CANCEL banner), **the bill** (before Pay, for a table or open
order), **delivery slip** (phone, address, charge).

### 7. Orders and open bills
- **Order type first:** dine in, takeaway, delivery, and an app type per delivery app the shop uses (PickMe, Uber
  Eats). **Each food has its own price per type** (user). Delivery takes a phone (core customer) + address + charge.
  The apps have no public POS link (checked) — their orders are keyed in at the till; their commission % is a cost in
  the review.
- **Open bills:** core's held sale is one cashier's cart snapshot and a sales-person ticket moves on after 2 minutes —
  both one-shot. Food keeps its own open bills: a running bill that takes several sends, a label / table / ready-by
  time, a deposit (core advances), flagged when unpaid or a no-show. Paying opens it in the till and goes through the
  normal Pay — no plugin payment forms ([[plugin-money-via-till]]).
- **Service charge** (%): a Food setting, dine-in only. No Sri Lankan law found on how it's shared; not our concern.

### 8. Menu
Sizes, add-ons (a price and ingredients: extra egg, which milk), quick notes the shop sets up + free text (notes print
on the kitchen slip only), "available today", photos (kept from day one so Dining's QR menu needs nothing new),
courses (Dining).

### 9. Dining: table service on top of Food
- **Tables**, a floor plan, one open bill per table, move / merge / split, Clear table.
- **Waiter** — a new role: like core's sales person (never touches money; the server's money routes stay closed to
  them) but they **confirm and send to the kitchen**. Sales people stay off Pocket Cashier, so the waiter gets **his
  own phone page** (a plugin surface with its own sign-in, like `/weigh`): tables, menu, notes, add-ons, hold a course
  ("send mains now"), Send, the bill to the table.
- **QR on each table** over the restaurant's **guest Wi-Fi to the shop's own PC — nothing online** (user). A QR order
  lands on the waiter's list; he checks it with the table and sends. Never straight to the kitchen (fake orders).
- **Paying from the phone:** the shop's **LankaQR** shown at Pay; the customer pays in their bank app; staff confirm
  the money arrived (like card today). Gateways (PayHere) need a public address — not with nothing online.
- Later: a kitchen screen (chefs tap done, cooking times; the Customer screen's live link), menu screens on TVs.

### 10. Every part is a switch
A small shop turns on only the review, Market buy and kitchen slips; a big one turns on everything. Pocket Cashier
picks Food's till features up from its own side (AGENTS hard rule), with a route file for offline.

## Core seams (generic, never naming a plugin)

| Seam | Why | Stage |
|---|---|---|
| Blind close (setting + DRAW rule) | cash responsibility, every shop kind | 1 |
| Printer roles (plugin-declared, Setup → Printing, print a slip to a role) | kitchen stations | 3 |
| Others only if a stage's design proves the need (e.g. a till line carrying a plugin's note) | — | — |

## Stages (each usable alone)

| Stage | What | For |
|---|---|---|
| 1 | Blind close (core) · Food: frozen ingredients, Put out = to the kitchen, Market buy, the review + profit, recipes that learn | the small shop at once |
| 2 | Food menu: order types + prices per type, sizes, add-ons, notes, available today, photos | both |
| 3 | Printer roles (core) · kitchen stations + slips, ADD / CANCEL · open bills, ready-by, deposits · delivery · the bill | both — "no slip, no food" |
| 4 | Dining: tables, waiter role + phone page, courses, bill at the table, service charge | the restaurant |
| 5 | Dining: QR ordering over guest Wi-Fi, LankaQR | the restaurant |
| 6 | Kitchen screen, menu screens | if asked |

**Demo Room (user, 2026-11-30):** once Food and Dining are built and fully verified, two built-in food shops: a
**small restaurant** (one PC, no printer, Food) and a **fancy one** (Food + Dining, kitchen printers, tables, QR).

## Open (asked when their stage comes)

- Prices of Food and Dining (Shop Rules §15, the user's call).
- Is freezing ingredients for good the right reading of stock freeze (built "while a shop starts")? STK-12 has no
  time limit; Food's pages use their own words ("in the store" / "in the kitchen"), core's wording stays.
- How a till line carries a kitchen note and a course (a cart field via a generic seam, or Food's order beside the
  cart) — decided in stage 2's design.
- Pocket Cashier and offline for kitchen slips (a slip printed from a phone while the PC is down).

## Anti-goals

- No daily counting forced on staff. No silent recipe changes. Nothing online.
- Core never knows Food or Dining. Plugins change each other's data only through hooks.
- Never stop a sale: a missing printer, a dead kitchen station or a QR glitch never blocks taking money.
- Not pharmacy- or restaurant-shaped core: every core seam must make sense for any shop.

## After stage 1's hand testing (user, 2026-11-30)

- **Stage 2 (Food, switches):** sizes with their own prices (half / full; Detailed: a size uses the recipe × a factor),
  add-ons attached to their dish as a core line group (extra cheese; may have a recipe), notes, a **custom price** on a
  dish line ("make one for Rs 1,500"; Detailed: recipe × typed ÷ menu price; who may: a switch), takeaway vs eat-in
  price, available today, dish photos, a **Dishes** view (plates, sales, share, trend, slow dishes; with recipes the
  menu-engineering matrix: stars, popular-but-thin, profitable-but-rare, drop), and **dishes in Combos** (CMB-1: plain
  services may be members).
- **Dining's menu screens:** shops upload their own designs (images / short videos, made anywhere) **and** pick
  built-in smart designs filled live from the Menu (photos, prices, sold out, combos, best sellers, time of day); one
  rotation per screen; shown through the Customer screen plugin's display. No in-app editor (considered, too big).
