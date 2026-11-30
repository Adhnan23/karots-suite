# Fields to show + defaults on the product form — Implementation Plan

> Executed inline (Opus), one commit per task, tick as done.

**Goal:** the shop's admin hides optional fields on the product form and sets defaults for new products; a hidden
field that holds a non-default value shows on edit.
**Architecture:** one JSONB setting read/written by two routes; all show/default logic is a pure TS module used by
`ProductForm`; plugin sections gain `label` + `useFilled` on the existing slot.
**Spec:** `docs/specs/product-form-fields.md`

## Global constraints
- Core stays plugin-inert: plugin sections are keyed by `slot.key`, never named in core.
- Files ≤ 500 lines; theme tokens only; works at 360px.
- Rule ids `FORM-1…5` in `docs/rules/stock.md` (area 4, beside IMP / CAT / REV); SALE-57 amended (default can tick it).

## Review focus
- A product saved while a field is hidden keeps that field's value (edit never sends a blank for a hidden field).
- Duplicate of a product with wholesale set, wholesale hidden → wholesale shows (copy's filled fields show).
- A default supplier that was later disabled → new product gets none, no error.
- A service: Not for sale / supplier / reorder / serial defaults don't apply.
- Settings written by a later build (unknown keys) still load and survive a save.

### Task 1: rules
- [x] FORM-1…5 + grid row in `docs/rules/stock.md`; SALE-57 amended; commit `docs: rules — FORM-1–5 product form fields and defaults`.

### Task 2: server — setting, routes, notForSale on create
**Files:** `migrations/00047_product_form.sql`; `internal/features/settings/product_form.go` (type `ProductForm{Hidden []string; Defaults map[string]json.RawMessage}` with Scan/Value tolerant like `sell_layouts.go`, `ValidProductForm`); settings.go field + `SetProductForm`; `internal/api/admin_product_form.go` (`GET /admin/product-form` admin+manager, `PUT` admin only); DTO `ProductFormDTO{hidden, defaults{taxRate,supplierId,reorderAuto,reorderLevel,trackSerial,warrantyMonths,notForSale}}` in `dto_catalog.go`; `ProductRequest.NotForSale` (create only) → `writeRow.NotForSale` → insert (`not_for_sale = $19 OR $20`, never on a service).
**Test:** `internal/battle/cases_product_form_test.go` — `TestFORM1_ShopWideAdminOnly` (admin PUT → manager/cashier GET sees it; cashier PUT 403; bad tax / warranty 601 → 400), `TestFORM2_NotForSaleOnCreate` (create with notForSale → admin product reads it; a service with notForSale stays sellable).
- [ ] failing tests → code → `make types` → green → commit.

### Task 3: pure form logic (Vitest)
**Files:** `web/src/features/admin/products/formFields.ts` + `.test.ts`.
- `CORE_FIELDS: {key,label}[]` — `local, wholesale, tax, supplier, reorder, barcodes, packs, serial, notForSale`.
- `applyDefaults(blank: ProductRequest, d: ProductFormDefaults, isService: boolean): ProductRequest`.
- `filledCore(p: AdminProduct | undefined, counts: {barcodes,packs}, d): Set<string>` — key filled when value non-empty and ≠ default.
- `visible(key, hidden: string[], filled: Set<string>): boolean` = `!hidden.includes(key) || filled.has(key)`.
- Tests name FORM-2 / FORM-4 (wholesale set + hidden → shows; tax = default + hidden → hidden; reorder Auto when default Auto → hidden).
- [ ] commit.

### Task 4: the form + the switches sheet + plugin slot
- `slots.ts`: `ProductFormSection` gains `label: string`, `useFilled?: (productId: number) => boolean`; the four plugins fill them.
- `ProductForm.tsx`: wrap each optional block in `visible(...)`; new product → `applyDefaults`; Not for sale toggle on create; footer "N fields hidden" + header button (admin) opening `FieldsSheet.tsx` (switches + defaults, saves PUT).
- Split ProductForm if it passes 500 lines.
- [ ] `make test-web` + typecheck green, screenshots at 1280 and 360 self-reviewed → commit.

### Task 5: docs + finish
- [ ] `docs/guide` products page section; delete this plan + spec; status.md line; commit. Start `make dev` for the user.
