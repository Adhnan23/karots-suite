# Product variants (families) — implementation plan

> **For agentic workers:** REQUIRED SUB-SKILL: superpowers:executing-plans (native, Opus executes and self-reviews
> each gate — user's working style). Steps use `- [ ]`; tick as you go.

**Goal:** a shop groups products into a family (any number of levels, shared values with per-parent exceptions);
every variant stays a real product; the till, purchasing, lists, sheets and Pocket understand families.

**Architecture:** new tables `product_families`, `family_levels`, `family_values`, `product_variant_values` +
`products.family_id / own_price / own_picture`. A new service `internal/features/families` owns them and, in one
transaction per save, rewrites its variants' copied fields (name, shared fields, followed prices). Nothing in stock,
sales, lots or money changes; screens learn to show a family as one row / one tile.

**Tech stack:** Go (Echo, sqlx, goose, Postgres 17), React + TS (TanStack Query / Router), Vitest, Playwright, battle.

**Spec:** `docs/specs/variants.md` (read it first; its "Decided" and "Calls" sections are binding).

## Global constraints

- AGENTS.md hard rules: rule book first → failing test naming the rule → code; files ≤ 500 lines; core plugin-inert;
  theme tokens only; admin works at 360 px; `make types` after DTO changes; `make core-only` before every commit.
- Variant name = family name + " " + values in level order, joined by " " ("Phone case iPhone 14 Gold").
- Followed fields: selling_price, wholesale_price (unless `own_price`), picture_url (unless `own_picture`),
  category_id, unit_id, tax_rate, preferred_supplier_id, has_expiry, track_serial, warranty_months, name.
  **Not followed:** cost_price (family cost only pre-fills), barcode, reorder_level, packs, plugin data.
- A family barcode and every product / extra barcode are one-owner across both (DB trigger).
- Never stop a sale: sold-out variants are greyed but pickable.
- Migration number: `00049_product_families.sql`.

## Review focus (tests for these live in the owning task)

1. Two values with the same text under different parents (S21 Black, iPhone 14 Black) → two distinct variants, rename of
   one parent's "Black" touches only its variants (Task 2).
2. A family rename while a variant is in a held sale / cart → the sale line keeps the name it was rung with (Task 3).
3. Make a family where one product is already in another family → refused with the reason (Task 4).
4. Family barcode equal to a variant's extra barcode → refused, both directions (Task 1).
5. A cashier types a value only ("black") → the family shows, not 15 rows (Task 6).

---

### ✅ Task 1: Rule book + schema

**Files:** Create `docs/rules/variants.md`, `migrations/00049_product_families.sql`; Modify `docs/rules/README.md`
(VAR id, area link), `AGENTS.md` (migrations list: 00049), `docs/rules/questions.md` (only if a `?` remains).

- [ ] Write `docs/rules/variants.md`: grid rows = family made (grid), Make a family, level added / removed, value added /
  renamed / removed (with / without stock), family edited (name, shared field, price), variant own price / picture,
  Leave, merge, receive with a new price, sale / return / held sale, import / export, backup / restore; columns
  = Do · Names · Prices · Guard · Undo · Lists/Reports · Faults. Rules VAR-1… covering every spec decision and call.
- [ ] Migration: the four tables + three product columns; `barcode_one_product` extended so `product_families.barcode`
  is checked against products / product_barcodes and back (advisory lock on the code, as today).
- [ ] Ledgercheck `internal/ledgercheck/variants.go`: VAR name (variant name = family + values), followed prices
  equal, shared fields equal, every variant has exactly one value per level of its family, family barcode one-owner.
  Corrupt a row per check in `internal/ledgercheck/variants_db_test.go` to prove each fires.
- [ ] Battle test `TestVAR_BarcodeOneOwner` (review focus 4) fails → passes with the migration.
- [ ] `make test` green; commit `docs: rules — VAR …` then `feat: families schema …`.

### ✅ Task 2: Family service (create, edit, levels, values)

**Files:** Create `internal/features/families/{tree.go,tree_test.go,service.go,write.go,repository.go}`.

**Produces:**
- `Expand(levels []Level) []Combo` — pure: every final combination honouring per-parent own values; `Combo{Values []ValueRef}`.
- `VariantName(family string, values []string) string`.
- `(*Service) Create(ctx, in FamilyInput) (*Family, error)` — makes the family and one product per combo.
- `(*Service) Update(ctx, id int64, in FamilyInput) error` — rewrites followed fields on variants in the same tx.
- `(*Service) AddLevel(ctx, id int64, name, existingValue string) error`, `RemoveLevel(ctx, id, levelID int64) error`
  (refused unless every parent has one value there), `SetValues(ctx, levelID int64, parentValueID *int64, values []string) error`
  (new combos → new products; a removed combo with stock / history → Leave, else disabled).
- `(*Service) Get(ctx, id) (*Family, error)` with levels, values, variants (id, values, stock, own price).

- [ ] `tree_test.go`: shared colours × 3 models + iPhone own colours = 3×3 + 3 = 12 combos; one-level family; three levels
  with an override at level 2 only; duplicate value text under different parents (review focus 1).
- [ ] Battle `cases_variants_test.go`: VAR create / rename / price follow / own price kept / add level asks the value /
  remove level refused / remove value with stock leaves — each named by its rule, failing first.
- [ ] Implement; `ltest.Check` clean after every case. Commit.

### ✅ Task 3: Make a family, Leave, merge, receive price

**Files:** Create `internal/features/families/group.go`; Modify `internal/features/products/merge.go`,
`internal/features/purchases/purchases.go` (`RefreshProductPricing`), DTO for receive lines.

**Produces:** `(*Service) Group(ctx, in GroupInput) (*Family, []Refused, error)` (`GroupInput{FamilyInput; Members
[]Member{ProductID int64; Values []string}}`; refuses a member in another family, or with stock/history whose unit /
expiry / serial differs); `GroupPreview(ctx, in) ([]MemberChange, []Refused, error)`; `Leave(ctx, productID) error`;
`SuggestValues(names []string, family string) [][]string` (tail of the name).
Purchase / receive line gains `priceFor string` ("" | "family" | "variant"); on a following variant, "family" sets the
family price via `Update`, "variant" sets `own_price` + price.

- [ ] Battle cases: group keeps ids / stock / history / differing price as own; refused member reasons (review focus 3);
  Leave; merge of a variant (retired leaves, survivor keeps family); receive "family" vs "variant"; held sale keeps
  its rung name after a rename (review focus 2). Fail first → implement → commit.

### ✅ Task 4: Admin API + DTOs

**Files:** Create `internal/api/{dto_families.go,admin_families.go,admin_families_test.go}`; `make types`.
Routes on admin: `GET/POST /admin/families`, `GET/PUT /admin/families/:id`, `POST /admin/families/:id/levels`,
`DELETE /admin/families/:id/levels/:lid`, `PUT /admin/families/:id/values`, `POST /admin/families/group/preview`,
`POST /admin/families/group`, `POST /admin/products/:id/leave-family`, `POST /admin/families/picture` (reuses PIC upload).
Product DTOs gain `familyId`, `familyName`, `variantValues []string`, `ownPrice`, `ownPicture`.
- [ ] Family pictures go in the picture backups (BAK-13–15 read `product_families.picture_url` too) — battle case.
- [ ] Handler tests (role guards, validation, 404s) → implement → commit.

### ✅ Task 5: Admin screens — family form, grid, Make a family, product form lock

**Files:** Create `web/src/features/admin/families/{FamilyForm.tsx,LevelsEditor.tsx,VariantsTable.tsx,MakeFamily.tsx,queries.ts,levels.ts,levels.test.ts}`,
route `web/src/routes/_authed/admin/families/…`; Modify `ProductForm.tsx` (shared fields read-only + "Edit family"
link on a variant; own price / own picture switches), `ProductsPage.tsx` (tick rows → Make a family; New family).
- [ ] `levels.test.ts` mirrors `Expand` (same cases as Task 2, keep both in step).
- [ ] e2e `web/e2e/variants-admin.spec.ts`: create Phone case (2 levels, iPhone own colours) → 12 variants listed;
  Make a family from 3 products with preview; edit a variant's own price. 360 px screenshot self-reviewed, every palette rule.
- [ ] Commit.

### ✅ Task 6: Till — family tile, picker, search C, family barcode

**Files:** Create `web/src/features/till/catalog/VariantPick.tsx` (+ test); Modify `internal/features/products/search.go`
(families collapse unless the words also match values), `internal/api/till_catalog.go` (`GET /till/families/:id`
→ levels + variants with stock; barcode lookup answers a family), `dto_till.go` (`TillProduct.FamilyID`,
`TillProduct.IsFamily` — a family row, never added as a line), `useEntry.ts` / `useAddProduct.ts` (family → picker),
`ProductTile.tsx`.
- [ ] Go tests: search "phone case" → one family row; "case s22 black" → that variant; "black" → family (review focus 5);
  family barcode → family. Vitest: picker steps one level at a time, single-choice level skipped, Esc back, sold-out
  greyed but pickable. e2e till: tap tile → model → colour → line "Phone case S22 Black". Commit.
- [x] **DONE (2026-12-01, PKT-17, Pocket's own `families` part + VariantSheet):** Pocket Cashier: the picker works offline (needs the families in its copy: a Pocket-only change; until then a phone lists each variant as a product) — `web/src/plugins/pocketcashier/offline/routes/core.ts` answers
  `/till/families/:id` from the offline copy (+ test). Pocket-only change.

### ✅ Task 7 (grid + price ask, PO / GRN family block, reorder family block (each variant ticks + qty = the grid) done; LEFT: counter find): Purchasing — quantity grid, receive price ask, PO / GRN print, reorder

**Files:** Create `web/src/features/purchasing/VariantGrid.tsx` (+ test); Modify `LineEditor.tsx` (family → grid;
family barcode → grid), receive line price prompt ("for the whole family or only <variant>?" — a dialog, never a
toast), `PurchaseDocs.tsx` (family block), `reorder/ReorderBlock.tsx` (family expandable; add to order fills grid).
- [ ] Vitest: grid makes one line per qty > 0; three levels → tabs for level 1. e2e: a bill for Shoe X via the grid;
  receive with a new price asks and "whole family" moves every following variant. Commit.
- [x] Counter find (`features/counter/ProductFind`, write-offs, labels): a family result opens to its variants; supplier
  returns' ProductPicker lists variants by name. Commit.

### ✅ Task 8 (Products, Stock, Batches, count sheet, Inventory, Top products via `families/group.tsx`; Reorder / Low stock via `blocks.ts`; Labels picks one product — nothing to fold): Lists — expandable family rows

**Files:** Modify `web/src/components/admin/DataList.tsx` (`groupBy?: (row) => {key,label,summary} | null`, rows of
a group fold under one expandable header, table + cards); apply on Products, Stock, Low stock, Batches, stock count,
Labels, counter tabs; reports with a product breakdown roll a family up (sales, profit, stock) with variants inside.
- [x] Vitest for DataList grouping (+ `group.test.ts`, `blocks.test.ts`); 360 px checked by hand. Commit.

### ✅ Task 9: Sheets — export / import / count sheets

**Files:** Modify `internal/api/admin_import_products.go`, products export, count sheet (`products/countsheet.go`).
Columns `Family` and `Options` ("Model: S22 | Colour: Black"). Import: rows sharing a Family make / extend it
(levels from the Options keys in first-seen order). IMP rules extended in `docs/rules/stock.md` / `variants.md`.
- [ ] Battle `cases_import_test.go`: export → import into a fresh shop round-trips families exactly. Commit.

### Task 10 (machine, power cuts, guide, Demo Room, shot spec done; LEFT: mutate, docs-shots, coverage map, clean test-all): Random days, docs, proof

- [ ] Family actions (create, group, rename, price, leave, receive by grid, sell via picker) in a battle machine;
  `make battle`; `make mutate` on `internal/features/families` → close gaps.
- [ ] Docs: `docs/guide/stock.md` Families section, README grid line, shots (`shots.spec.ts`: family form, picker,
  grid), a Demo Room shop gets a family (gen data). `make docs-shots`.
- [ ] `make test-all COVER=1` green; coverage map datasets re-uploaded; `docs/status.md` updated; delete this plan and
  the spec in the final commit.
