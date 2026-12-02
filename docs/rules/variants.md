# Variants: product families (VAR)

One item sold in many sizes / colours / models (user, 2026-11-30 → 2026-12-01; design in git history: `docs/specs/variants.md`).
A **family** groups them; every **variant** is still a real product, so every stock, lot, sale, return and money rule
in areas 1–7 holds for it unchanged. Families are optional: a shop that never makes one sees nothing new (medicines
stay separate products).

Code: `internal/features/families`, `internal/api/admin_families.go`, `web/src/features/admin/families/`,
`web/src/features/till/catalog/VariantPick.tsx`, `web/src/features/purchasing/VariantGrid.tsx`.

## The words the rules use

- **Level** — one way the item differs (Model, Colour, Size), in order. Any number of levels.
- **Value** — one choice at a level (S22, Black). A level's values are **shared** by every parent. A parent may **leave
  out** some shared values (the iPhone 14 has no Red) and have **extra values of its own** (size S also comes in Green
  and Pink).
- **Combination** — one value at every level. Each combination is exactly one variant product.
- **Followed fields** — what a variant copies from its family: name (family + values), category, unit, tax, supplier,
  expiry / serial / warranty settings, selling and wholesale price (unless **own price**), picture (unless **own
  picture**). **Not followed:** cost (the last cost paid), barcodes, reorder level, packs, stock, plugin data.

## The grid

Columns: **Do** · **Names** (variant names, what sales keep) · **Prices** · **Guard** (refusals) · **Undo** ·
**Lists** (lists, reports, sheets) · **Faults** (power cut, two at once).

| Feature | Do | Names | Prices | Guard | Undo | Lists | Faults |
|---|---|---|---|---|---|---|---|
| Family made (create screen) | VAR-1,2 | VAR-3 | VAR-5,6 | VAR-1,9 | VAR-13,15 | VAR-20 | VAR-23 |
| Make a family (existing products) | VAR-14 | VAR-3,14 | VAR-14 | VAR-14 | VAR-15 | VAR-20 | VAR-23 |
| Family edited (name, shared field) | VAR-4 | VAR-3 | — a | VAR-4 | VAR-4 | VAR-20 | VAR-23 |
| Family price changed | VAR-5 | — b | VAR-5 | — c | VAR-5 | VAR-20 | VAR-23 |
| Variant own price / own picture | VAR-5,7 | — b | VAR-5 | — c | VAR-5,7 | — c | — e |
| Level added / removed | VAR-10,11 | VAR-3,10,11 | — b | VAR-11 | VAR-10,11 | VAR-20 | VAR-23 |
| Value added / renamed | VAR-12 | VAR-3 | VAR-12 | VAR-1 | VAR-13 | VAR-20 | VAR-23 |
| Value removed | VAR-13 | — b | — b | VAR-13 | — d | VAR-20 | VAR-23 |
| Variant leaves the family | VAR-15 | VAR-15 | VAR-15 | — c | VAR-14 | VAR-20 | — e |
| Product merged (a variant either side) | VAR-16 | VAR-16 | — b | — c | — d | VAR-20 | — e |
| Family barcode | VAR-9 | — b | — b | VAR-9 | VAR-9 | — c | VAR-9 |
| Sold at the till (picker, search, scan) | VAR-18 | VAR-3 | VAR-8 | VAR-18 | VAR-8 | VAR-20 | VAR-8 |
| Bought / received (grid, new price) | VAR-19 | — b | VAR-6,17 | VAR-17 | VAR-8 | VAR-20 | VAR-8 |
| Sheets: export / import / count | VAR-21 | VAR-21 | VAR-21 | VAR-21 | — d | VAR-21 | VAR-23 |
| Backup / restore | VAR-22 | VAR-22 | VAR-22 | — c | — d | — c | VAR-22 |

- **a** — a shared-field edit never touches prices (prices have their own row).
- **b** — this action doesn't change it.
- **c** — nothing can be refused or shown here beyond the family's own rows.
- **d** — undone by the opposite action (add back the value, make the family again), never by a special undo.
- **e** — a single-row change: the save either happens or doesn't.

## Rules

- **VAR-1** A family has a name, at least one level and at least one value per level. Every combination becomes one
  variant product (stock 0, the family's price, cost pre-filled from the family); the screen shows how many before
  saving. A value can't appear twice in the same set (same level and parent, ignoring case and spaces). *example.*
- **VAR-2** At a level, a parent has the shared values it doesn't leave out, then its own extra values (user,
  2026-12-01: own values add to the shared ones; ticks leave shared ones out). Renaming or re-pricing a shared value
  reaches every parent that has it. Leaving one out releases those variants (VAR-13); ticking it back makes them. This
  works at any depth. An extra with the same text as another parent's (S21 Black, iPhone 14 Black) is its own value.
  *example, ledgercheck.*
- **VAR-3** A variant's name is the family name and its values in level order, one space apart ("Phone case iPhone 14
  Gold"). Renaming the family or a value renames every variant it touches in the same save. A sale line, held sale,
  receipt, bill or return keeps the name it was made with. *example, ledgercheck.*
- **VAR-4** Followed fields are copied onto every variant, and a family edit rewrites all of them in the same save. On a
  variant's own form they're read-only, with a link to the family. Anything else that changes one on a variant (a
  category merge, a dated batch marking expiry, a plugin) changes the family, and so every variant. The database keeps
  this whoever writes (migration 00050). *example, ledgercheck.*
- **VAR-5** A variant's selling price is, in order: its **own price** if it has one; else the price of a **value** it
  has that carries one (S = 120, M = 150, L = 180 — when values at several levels carry one, the last such level wins);
  else the **family price** (user, 2026-12-01: sizes can cost different). Wholesale is decided the same way (a value's
  wholesale price, else the family's).
  Changing the family price or a value's price moves every variant it decides and no other. A variant given its own
  price keeps it; switching own price off puts it back on the value's / family's price. A price written straight onto a
  variant that differs from that (a delivery, Shelf, an import) makes it its own. *example, ledgercheck.*
- **VAR-6** Cost is never followed: each variant keeps the last cost paid for it. A value's cost, else the family
  cost, only pre-fills new variants (a size L costs more to buy). *example.*
- **VAR-7** A variant shows the family picture unless it has its own; changing the family picture never replaces an own
  picture. *example.*
- **VAR-8** Each variant keeps its own stock, lots (expiry, cost, recall), barcodes, reorder level, packs and plugin data.
  Making, editing or leaving a family never changes a stock quantity, a lot, a sale, a balance or any money figure:
  every rule of areas 1–7 holds for a variant as for any product. *ledgercheck, machine.*
- **VAR-9** A family may have a barcode. One code belongs to one owner: a family barcode can't equal any product's
  barcode or extra barcode, and the other way round (refused with why, both ways, even when two saves race).
  Scanning it — or typing it in any search that knows families — opens the picker at the till, the grid on a bill, and
  the family's variants on a counter tab (write-off, labels). *example, ledgercheck.*
- **VAR-10** Adding a level asks which value the existing variants take; they get it and are renamed. No stock or
  history moves. *example.*
- **VAR-11** Removing a level is allowed only when every parent has a single value there; the variants drop that value
  and are renamed. Otherwise it's refused with why. *example.*
- **VAR-12** Adding a value makes the new combinations' variants (VAR-1); renaming a value renames its variants (VAR-3).
  *example.*
- **VAR-13** Removing a value: a variant that has stock or any history (sale, purchase, movement, lot) **leaves the
  family** (VAR-15); one with neither leaves it too and is turned off. Nothing is ever deleted. *example.*
- **VAR-14** **Make a family** from existing products: each keeps its id, stock, lots, barcodes and history; its values
  are typed (suggested from the end of its name); it's renamed by VAR-3; a selling / wholesale price that differs from
  the family's is kept as its own price. A preview lists every change first. A product already in a family, or one
  with stock or history whose unit, expiry or serial setting differs from the family's, can't join (listed with why).
  Category, tax, supplier, warranty and picture take the family's. All in one save or none. *example.*
- **VAR-15** A variant can **leave** its family: it becomes a normal product with the same name, price (now its own) and
  history. *example.*
- **VAR-16** Merging products works as before; the retired product leaves its family, and the one kept keeps its own
  family and values. *example.*
- **VAR-17** A bill or delivery that brings a new selling price for a variant on the family price asks: **the whole
  family** (the family price changes, VAR-5) or **only this one** (it gets its own price). A variant with its own price
  just takes the new price, as any product. A line whose selling price is still the price its product had before the
  bill brings no new price: another variant of the same family on that bill, left at the old price, follows the new
  family price (it never becomes its own at the old one). *example.*
- **VAR-18** At the till a family is one card and one search result; tapping it opens a picker one level at a time
  (stock shown; a sold-out choice is greyed but still pickable — never stop a sale; a level with one choice is skipped;
  Esc goes back a level). Searching shows the family, unless the words typed also match its values and narrow it to 3
  variants or fewer, then those variants show ("case s22 black"; "black" alone still shows the family). Screens that
  don't open the picker (counter tabs, plugins) list the variants as products. A variant's barcode adds it straight away. Turned-off variants aren't offered. Pocket Cashier does the
  same offline. *example.*
- **VAR-19** On a bill, order, delivery or return to a supplier, picking a family opens a quantity grid; every quantity
  above zero becomes its own line (own lot, own cost). *example.*
- **VAR-20** Lists (Products, Stock, Low stock, Batches, stock count, Labels, counter tabs) show a family as one
  expandable row; reports roll a family up (sales, profit, stock) as it is now, with its variants inside; printed
  orders and deliveries show a family as one block. *example.*
- **VAR-21** The products sheet has **Family** and **Options** ("Model: S22 | Colour: Black") columns: an export
  imported into an empty shop gives the same families, levels, values and variants. Rows sharing a Family make or
  extend it; a row whose Options don't fit the family's levels is refused with why. Count sheets list each variant.
  *example.*
- **VAR-22** Backups carry families, levels, values and family pictures (BAK-13); a restore gives them back exactly.
  *example.*
- **VAR-23** Every family change is one transaction: a power cut or a refusal leaves the shop as before or as after,
  never half-renamed or half-priced. *example, machine.*
- **VAR-24** Karots Shelf (a person with the tick) and Onboard make and change families as the back office does —
  New family, Edit family (name, price, levels, values, a parent's own values), a variant's own price and Leave — through
  the same routes and rules; nothing else of the back office opens to Shelf. *example.*
