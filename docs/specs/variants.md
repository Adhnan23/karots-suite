# Product variants (families) — design

Agreed with the user 2026-11-30 → 2026-12-01. Delete with its plan when the milestone is done.

## Why

Clothing, shoe, phone-case, tape and cosmetics shops sell one item in many sizes / colours / models. Today each is a
separate product: the till menu, search and every list fill up with near-copies, and prices drift apart. A **family**
groups them: one tile, one row, one price to change, while each variant keeps its own quantity.

## Goals

- A family = a name + levels (Model → Colour → Size …) whose **every final combination is a real product** (a variant):
  own stock, batches (expiry, cost, recall), barcode, sales, returns, labels — all existing rules unchanged.
- **Any number of levels.** The create screen starts with one level and **+ Add level**.
- A level has one **shared** value set; any parent may have **its own values** instead (iPhone 14 → Black, Pink, Gold
  while S21–S23 use Black, Blue, Red). Works at every depth.
- Variant name = family name + its values in level order ("Phone case iPhone 14 Gold"). **Renaming the family (or a
  value) renames every variant it touches**, always.
- **Prices:** family price / cost / wholesale is the default; a variant may have its **own** price, kept when the family
  price changes. Changing the family price rewrites every variant still on it.
- **Two ways in, both in this milestone:** (a) create grid for a new family; (b) **Make a family** from existing
  products (ticked on the Products list) — they keep id, history, stock, batches, barcodes; renamed to family + values;
  a product whose price differs from the family price keeps it as its own.
- **Leave the family:** a variant becomes a normal product again (keeps name, history).
- Families are **optional**. Nothing changes for a shop that never makes one. Medicines (Iman) stay separate products —
  never nudge them into families.

## Non-goals

- Not a stock-per-variant table: no new stock model.
- No catalogue import of families; Onboard / Karots Shelf come after the Suite (old endpoints keep working — variants
  are normal products).
- No family-level plugin data: a plugin's product section stays per product (per variant).

## Anti-goals

- Any change in money / stock / batch numbers because of a family. The auditor must not need a single family exception.
- A sale stopped because a variant is sold out (never stop a sale: greyed, still pickable).

## Storage (approach A, user's pick)

New tables (names the builder's call):
- `product_families`: name, shared fields (category, unit, tax, supplier, picture, has_expiry / track_serial /
  warranty, packs template), family selling / cost / wholesale price, family barcode, active.
- `family_levels`: family, position, name ("Colour").
- `family_values`: level, value, position, `parent_value_id` NULL = shared, set = "this parent's own values" (a parent
  with any own values uses only its own at that level).
- `products`: `family_id`, `own_price` (bool), and the variant's chosen values (a `product_variant_values` link or an
  ordered array — builder's call).

**Shared fields are copied onto each variant product**; a family save rewrites its variants in the same transaction
(names, shared fields, followed prices). Everything that reads `products` keeps working untouched.

The barcode trigger (`barcode_one_product`, migration 00003) widens: a family barcode may not equal any product / extra
barcode, and vice versa.

### Approaches considered

- **A — family record beside the products (chosen):** normalised family / levels / values; variants are products. Touches
  no money or stock code.
- **B — the family is itself a product row:** reuses the form and barcode check, but every stock / report / auditor /
  sheet / Pocket query must skip it; one miss = wrong numbers.
- **C — a shared "family name" text:** can't hold per-parent values; rename by text match. Too weak.

## Screens

- **New family:** name, prices, shared fields; Level 1 values; + Add level; per parent "own values"; preview "→ N
  variants" before saving. After: each variant editable (own price, barcode, reorder level), add / remove values (a
  removed value with stock or history → its variants leave the family; with none → disabled; never deleted).
- **Products list and every list** (Stock, Low stock / reorder, Batches, stock count, Labels, receive lines, reports,
  till counter tabs): a family is **one expandable row** (built once in `DataList`, table + 360 px cards); a search or
  scan opens it at the variant. Reports: one rolled-up row (sales, profit, stock), variants inside.
- **Till:** one tile per family → picker one level at a time, stock shown, sold-out greyed but pickable, a level with one
  choice skipped, Esc = back a level. Variant barcode → straight to the cart; family barcode → picker. **Search (C):**
  the family shows; when the typed words also match values ("case s22 black") that exact variant shows directly.
  Receipts, returns, reprints: the variant's full name. Pocket Cashier: the same picker, offline (its route file).
- **Purchasing** (shared `LineEditor`: bills, POs, receive, supplier returns, counter): picking a family opens a
  **quantity grid** (last two levels as rows × columns, tabs for earlier levels); every qty > 0 = its own line (own lot,
  cost). Family barcode → grid. Printed PO / GRN: a family is one block with its variants under it.
- **Reorder:** each variant keeps its own smart reorder level; the family is one expandable row; "add to order" fills
  the grid with the suggestions.
- **Write-offs, stock count, batches, labels, supplier returns:** pick family → variant (or the grid where qty is typed).
- **Sheets** (products import / export CSV/XLSX/ODS, count sheets): one row per variant + a family column (+ value
  columns) so a sheet round-trips; import creates / extends families.

## Rules, tests

New rule-book area `docs/rules/variants.md` (VAR-), every feature × every later action (sale, return, batch, merge,
rename, leave, import, backup / restore …), unknowns to `questions.md`. Auditor checks (variant name = family + values;
followed price = family price; shared fields equal; barcode one-owner incl. families). Battle cases per rule; family
actions in a random-days machine. Docs: guide page + screenshots.

## Decided after the builder check (user, 2026-12-01)

- **A bill / receive with a new selling price on a variant that follows the family** asks on the line: "1,700 for the
  whole family, or only Shoe X 41?" (whole family → family price changes, every following variant moves; only this one
  → it gets its own price). A variant with its own price just takes the new price, as today.
- **Picture:** the family picture by default; a variant may have its **own picture** (the red case shows red). No other
  shared field differs per variant.

## Calls made after the builder check (mine, for the user to check)

- **Cost is not followed.** A variant's `cost_price` stays its last cost paid (receiving keeps setting it). The family
  cost only pre-fills new variants and the quantity grid. Only selling and wholesale price follow the family.
- **Make a family from existing products:** values are typed per product, pre-filled from the end of each name ("Shoe
  X 41" → 41). A product whose **unit, expiry or serial setting** differs from the family's while it has stock or
  history can't join: it's listed with the reason. Category, tax, supplier, warranty and picture take the family's
  values, after a preview shows what each product will change. Packs stay with each product.
- **Adding a level later** asks which value the existing variants take (e.g. Size → "Standard"). **Removing a level**
  is allowed only when every parent has a single value at that level; otherwise it's refused with a reason.
- **Removing a value:** a variant with stock or history **leaves the family** (normal product, keeps name and history).
  One with no stock or history is disabled.
- **Merge:** works as today. The retired product leaves its family, and the survivor keeps its own family and values.
  Merging two variants of one family is allowed.
- **On a variant's form,** shared fields are read-only, with a link to the family. Plugin sections stay per variant.
- **Report roll-ups** follow the family as it is now (a live join). Sale lines already keep the name they were sold under.

## Left to the builder

Table / column names, how values are stored on a variant, grid layout details beyond the above, ordering of plan steps
(storage + rules first, then admin, till, purchasing, lists, sheets, Pocket).
