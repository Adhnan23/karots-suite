# Weight labels and Weigh & print — Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or
> superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Weight stickers (Code 128 carrying product, batch and weight) printed from the label pages and a phone bench
page, sold at the till and on Pocket Cashier with no typing; shop name, packed date and expiry date as label texts.

**Architecture:** A pure encode/decode of `KW<productId>L<batchId>X<thousandths>` shared by the till, Pocket and the
label pages. The till adds the label's batch directly (`lot` on the existing `add` action) or falls back to its normal
add flow. A second core label kind `weight` joins the label registry (Image mode) and rides the existing Classic TSPL
request (`format: 'CODE128'`). Weigh & print is a Shelf-style session (`App = "weigh"`, its own route list, never a
device) behind a full-screen `/weigh` route.

**Tech Stack:** Go (Echo, sqlx), React + TS (TanStack Router/Query), Vitest, Playwright, TSPL.

**Spec:** `docs/specs/2026-11-29-weight-labels.md` (read it first; this plan argues from it).

## Global Constraints

- AGENTS.md hard rules: core is plugin-inert (`make check-core`); anything for the phone till goes in `pocketcashier`;
  files ≤ 500 lines; theme tokens only (`theme/guard.test.ts`); admin pages and `/weigh` work at 360 px; till stays desktop.
- Behaviour starts in the rule book: Task 1 before any code; each later test names its rule id.
- Code format, verbatim: `KW<productId>L<batchId>X<quantity in thousandths>`, case-insensitive; `L0` = no batch;
  quantity 1–999999 thousandths (0.001–999.999).
- No price on a weight label (Price is never offered as a weight label text).
- Packed date = the print day, text `Packed 29 Nov 2026`; expiry text `Exp 12 Mar 2027` (`en-GB`, day numeric, month short, year numeric).
- Weight text = quantity with 3 decimals + unit abbreviation: `1.250 kg`.
- Karots Suite Onboard and Karots Shelf are not touched by this plan.
- Never stop a sale: a gone / warned / no batch → the till's normal flow with the label's quantity.
- Commits: one per task, conventional titles (release notes are cut from them), no AI attribution.

## Review Focus

1. **A weight sticker scanned for a product whose unit no longer allows decimals, or a service / deleted product** →
   nothing added, message "This weight sticker is for an item that can't be sold by weight now". Test: Task 3 `weight
   sticker for an item not sold by weight adds nothing`.
2. **The label's batch sold out between printing and the sale, or the bag weighs more than the batch has left** → normal
   flow / the till's existing split onto the next lot (never refused). Tests: Task 3 `gone batch falls back`, `over the
   batch splits`.
3. **Two bags from the same batch in one sale** → one line, quantities added (repeat-scan behaviour). Test: Task 3.
4. **Weigh & print session reaching a sale, money, stock or admin route** → 403; and signing in there never moves the
   person off their PC till (one person, one device). Tests: Task 8.
5. **A lowercase or partly mangled code** (`kw12l0x1250`, `KW12L0X`, `KW12X1250`, `KW0L1X5`) → lowercase reads; the
   others are not weight codes (fall to search / unknown). Test: Task 2.

---

### Task 1: Rule book

**Files:**
- Create: `docs/rules/labels.md`
- Modify: `docs/rules/sales.md` (append SALE-54, SALE-55), `docs/rules/README.md` (add `LBL` to the prefix list and a
  link line like MENU's)

- [ ] **Step 1: Write `docs/rules/labels.md`** — header (Code: `web/src/features/print/labels/`, `web/src/features/counter/labels/`,
  `web/src/features/weigh/`, `internal/api/counter_labels.go`, `internal/api/weigh.go`), a short grid (rows: Price label,
  Weight label, Weigh & print; columns: Print · Till scan · Phone scan · Later sale), and rules:
  - **LBL-1** A weight sticker's code is `KW<productId>L<batchId>X<thousandths>`; encoding then decoding gives back the
    same product, batch and quantity; anything else is not a weight code.
  - **LBL-2** A weight label never shows a price; one of its two texts is always the weight with the unit.
  - **LBL-3** Expiry on a label: offered only for a product that tracks expiry; one batch date in stock → used; several
    → the person picks the batch (default the one sold first); none → the line prints empty and the page says so first.
    On a weight label it is the chosen batch's date.
  - **LBL-4** Packed date is the day the label is printed.
  - **LBL-5** A Weigh & print session reaches only its routes (find products and their lots, label previews and
    printing, the till config); it is never a device under one person, one device; a deactivated person can't sign in.
  - **LBL-6** Only a product whose unit allows decimals, active and not a service, gets a weight label.
- [ ] **Step 2: Append to `docs/rules/sales.md`:**
  - **SALE-54** A weight sticker adds its product × quantity: from its batch at that batch's price, with no "which
    price?", when that batch is in stock, not expired and not recalled; otherwise through the normal add with that
    quantity (the pop-up when it would show). Same on Pocket Cashier, online and offline.
  - **SALE-55** A weight sticker for a product that can't be sold by weight now (unit without decimals, inactive,
    service, gone) adds nothing and says why.
- [ ] **Step 3: Commit** `docs(rules): weight stickers and label texts (LBL-1–6, SALE-54, SALE-55)`

### Task 2: The code

**Files:**
- Create: `web/src/features/print/labels/weightCode.ts`, `web/src/features/print/labels/weightCode.test.ts`
- Modify: `web/src/features/till/cart/entry.ts`, its test `web/src/features/till/cart/entry.test.ts` (create if absent)

**Interfaces:**
- Produces: `type WeightCode = { productId: number; batchId: number; qty: number }`;
  `encodeWeight(w: WeightCode): string`; `decodeWeight(code: string): WeightCode | null`;
  `Entry` gains `{ kind: 'weight'; productId: number; batchId: number; qty: number }`.

- [ ] **Step 1: Failing tests** (`LBL-1`):
  - `encodeWeight({productId:1234,batchId:5678,qty:1.25})` → `'KW1234L5678X1250'`; `qty:0.0004` → throws (below 0.001);
    `qty:999.999` → `'…X999999'`; `qty:1000` throws.
  - round trip for qty 0.001, 1, 2.5, 999.999 and batch 0.
  - `decodeWeight`: `'kw12l0x1250'` → `{12,0,1.25}`; `null` for `'KW12L0X'`, `'KW12X1250'`, `'KW0L1X5'` (product 0),
    `'KW12L1X0'`, `'KW12L1X1000000'`, `' KW12L1X5 '` trimmed → ok, `'4792024012348'`.
  - `parseEntry('KW12L3X500')` → `{kind:'weight',productId:12,batchId:3,qty:0.5}`; digits still `barcode`; `KQ…` still `quick`.
- [ ] **Step 2:** `cd web && bunx vitest run src/features/print/labels/weightCode.test.ts src/features/till/cart/entry.test.ts` → FAIL.
- [ ] **Step 3: Implement.** Regex `^KW(\d{1,9})L(\d{1,12})X(\d{1,6})$/i` on the trimmed code; qty = thousandths / 1000;
  encode rounds `qty * 1000` to an integer. `parseEntry` checks `decodeWeight` before the `KQ` match.
- [ ] **Step 4:** same command → PASS.
- [ ] **Step 5: Commit** `feat(labels): the weight sticker's code — product, batch and weight in one Code 128 (LBL-1)`

### Task 3: Selling a weight sticker at the till

**Files:**
- Modify: `web/src/features/till/cart/lines.ts` (add `weightLot`), `web/src/features/till/catalog/useAddProduct.ts`,
  `web/src/features/till/catalog/useEntry.ts`
- Create: `web/src/features/till/catalog/useAddWeight.ts`
- Test: `web/src/features/till/cart/lines.test.ts` (or the existing lines test file), `web/src/features/till/catalog/useAddWeight.test.tsx`

**Interfaces:**
- Consumes: `WeightCode`, `Entry` kind `weight` (Task 2).
- Produces: `weightLot(lots: Lot[], batchId: number, today?: string): Lot | undefined` (the lot when `batchId > 0`,
  found, `num(qtyRemaining) > 0` and `!lotWarned`); `sellableByWeight(p: TillProduct): boolean`
  (`p.unitAllowDecimal && !p.isService`); `useAddProduct()` now returns `(p: TillProduct, units?: number) => void`
  (given `units` replaces the scanned pack's and skips the pack question); `useAddWeight(): (w: WeightCode) => Promise<void>`.

- [ ] **Step 1: Failing tests** (`SALE-54`, `SALE-55`):
  - `weightLot`: found + in stock → that lot; `qtyRemaining '0'` → undefined; expired / recalled → undefined; `batchId 0` → undefined.
  - `useAddWeight` (render with `TillProvider` + mocked `api`): batch in stock → dispatched line has that `batchId`, its
    price, qty 1.25, and no `pricePick` opened; batch gone with lots disagreeing → `pricePick` opened with `units 1.25`;
    batch gone, lots agree → line added with qty 1.25; product with `unitAllowDecimal:false` → nothing added and toast
    `This weight sticker is for an item that can't be sold by weight now`; 404 product → same toast;
    the same sticker twice → one line, qty 2.5; 2 kg over a 1.5 kg batch → two lines (existing split), 1.5 + 0.5.
- [ ] **Step 2:** run them → FAIL.
- [ ] **Step 3: Implement.** `useAddWeight` fetches `/till/products/:id` and `/till/products/:id/lots`; with a
  `weightLot` dispatches `{ type: 'add', product, lot, lots, units: w.qty }`, else calls `useAddProduct()(p, w.qty)`.
  `useEntry` handles `e.kind === 'weight'` before `barcode`.
- [ ] **Step 4:** run → PASS; `bunx vitest run src/features/till` all green.
- [ ] **Step 5: Commit** `feat(till): a weight sticker scans in as its item, batch and weight — no typing, no price question while its batch lasts (SALE-54, SALE-55)`

### Task 4: Weight stickers on Pocket Cashier

**Files:**
- Modify: `web/src/plugins/pocketcashier/addFlow.ts`, `web/src/plugins/pocketcashier/screens/Sell.tsx`
- Test: `web/src/plugins/pocketcashier/addFlow.test.ts`, the Sell screen test (or a new `Sell.weight.test.tsx`)

**Interfaces:**
- Consumes: `decodeWeight`, `weightLot`, `sellableByWeight`.
- Produces: `AddStep` `add` variant gains `lot?: Lot`; `weightFlow(copy: TillCopy, p: CopyProduct, w: WeightCode): AddStep | null`
  (null = not sellable by weight).

- [ ] **Step 1: Failing tests** (`SALE-54` phone): copy lots for the product (`copy.priceOptions[id]`) include the batch →
  `{kind:'add', lot, units:1.25}`; batch not in the copy and lots disagree → `{kind:'price', units:1.25}`; not in the copy,
  no lots → `{kind:'add', units:1.25}`; `unitAllowDecimal:false` → `null`. Sell screen: typing `KW…` adds the line offline
  and shows the same message as the PC for `null`.
- [ ] **Step 2:** run → FAIL. **Step 3:** implement (Sell's `code()` checks `decodeWeight` first; product from the copy by id).
- [ ] **Step 4:** run → PASS; `bunx vitest run src/plugins/pocketcashier` green; `make check-core` OK.
- [ ] **Step 5: Commit** `feat(pocketcashier): weight stickers scan in on the phone too, offline included (SALE-54)`

### Task 5: Shop name, packed date and expiry as label texts

**Files:**
- Modify: `web/src/features/counter/labels/slots.ts` (+ `slots.test.ts`), `web/src/features/counter/labels/LabelsTab.tsx`
  (`Designer`), `web/src/features/admin/intake/IntakePage.tsx`
- Create: `web/src/features/counter/labels/BatchPick.tsx` (choose a batch: price, expiry, qty left; default first FEFO)

**Interfaces:**
- Produces: `type LabelExtras = { shop: string; today: string /* YYYY-MM-DD */; expiry: string | null /* null = not tracked; '' = tracked, no date */ }`;
  `slotOptions(name: string, price: string | null, fields: DetailRow[], x?: LabelExtras): SlotOption[]` — `price null` omits
  Price (weight labels); `SlotOption` gains `disabled?: boolean`; keys `shop`, `packed`, `expiry`;
  `labelDate(iso: string): string` (`29 Nov 2026`); `expiryChoice(lots: Lot[]): { lot?: Lot; ask: Lot[] }`
  (one distinct date → that lot; several → `ask`; none with a date → neither). `BatchPick` props
  `{ lots: Lot[]; value: number; onChange(batchId: number): void }`.

- [ ] **Step 1: Failing tests** (`LBL-3`, `LBL-4`): `slotOptions` with extras lists Shop name (`Karots Mart`),
  Packed date (`Packed 29 Nov 2026`), Expiry (`Exp 12 Mar 2027`); `expiry: null` → Expiry `disabled`, label
  `Expiry date — not tracked`; `price: null` → no `price` option. `expiryChoice`: one date over two lots → that lot, no ask;
  two dates → ask both, first is soonest; no dates → neither.
- [ ] **Step 2:** run → FAIL. **Step 3:** implement; `Designer` reads `/till/products/:id/lots` when Expiry is chosen and
  shows `BatchPick` only when `ask` is non-empty; with no date in stock it shows "No expiry date in stock — that line prints
  empty" before Print. Intake passes the received batch's expiry as `x.expiry`. Shop name from `configQuery`'s `shop.name`.
- [ ] **Step 4:** run → PASS (`bunx vitest run src/features/counter src/features/admin/intake`).
- [ ] **Step 5: Commit** `feat(labels): shop name, packed date and expiry date as label texts; several expiry dates ask which batch (LBL-3, LBL-4)`

### Task 6: The weight label kind (Image mode + Appearance)

**Files:**
- Create: `web/src/features/print/labels/weight/index.ts` (`WEIGHT_KIND`, `WEIGHT_SAMPLE`, `toWeightLabel`),
  `weight/classic.tsx`, `weight/bold.tsx`, `weight/minimal.tsx`, `weight/styles.test.tsx`
- Modify: `web/src/features/print/labels/kit.ts` (type `WeightLabel`), `registry.ts` (`[PRICE_KIND, WEIGHT_KIND, ...slots.labelTemplates]`)

**Interfaces:**
- Produces: `type WeightLabel = { weight: string /* '1.250 kg' */; weightFirst: boolean; other: Slot; code: string; otherLines: number; otherSize: string }`;
  `WEIGHT_KIND: LabelKind<WeightLabel>` (`kind: 'weight'`, `label: 'Weight label'`, styles `classic` | `bold` | `minimal`);
  `toWeightLabel(r: LabelRequest, weightFirst: boolean, cfg): WeightLabel`.
  Sample: other `{key:'name', text:'Red Rice (Kekulu)'}`, weight `1.250 kg`, code `KW1234L5678X1250`.
- [ ] **Step 1: Failing tests:** each style renders the weight text and a Code 128 that decodes (reuse the decode helper
  the price styles' `decode.test.tsx` uses) to the sample's code at 50×25 and 38×25; Appearance's label styles list has a
  "Weight label" group (`labelKinds()` contains `weight`); `theme/guard.test.ts` passes.
- [ ] **Step 2:** run → FAIL. **Step 3:** implement with the existing label kit parts (`codes.tsx`, `fit.tsx`, `INK`).
- [ ] **Step 4:** run → PASS (`bunx vitest run src/features/print src/features/appearance src/theme`).
- [ ] **Step 5: Commit** `feat(labels): the weight label kind — Classic, Bold weight and Minimal in Image mode (LBL-2)`

### Task 7: Printing weight labels from the label pages

**Files:**
- Create: `web/src/features/counter/labels/WeightDesigner.tsx` (product → batch → weight → copies → Print; used by Task 9 too)
- Modify: `web/src/features/counter/labels/LabelsTab.tsx` and `web/src/features/admin/labels/LabelsPage.tsx`
  (a **Price label / Weight label** switch, Weight only when `unitAllowDecimal`)
- Test: `web/src/features/counter/labels/WeightDesigner.test.tsx`

**Interfaces:**
- Consumes: `encodeWeight`, `WEIGHT_KIND`, `toWeightLabel`, `slotOptions(…, null, …, x)`, `BatchPick`, `printLabel`.
- Produces: `<WeightDesigner p={LabelProduct & { unitAbbr: string; unitAllowDecimal: boolean; hasExpiry: boolean }} sym defSize path?: string onPrinted?: (row: { name: string; weight: string; at: Date }) => void />`
  (`path` default `/till/labels`; admin passes `/admin/labels/send`).
- [ ] **Step 1: Failing tests** (`LBL-2`, `LBL-6`, `SALE-54` print side): two lots → `BatchPick` shown, default the first;
  one lot → no picker, its id in the code; none → `L0`; typing `1.25` and Print calls `printLabel` with `kind:'weight'`,
  classic body `{ code:'KW<id>L<batch>X1250', format:'CODE128', top/bottom = weight + other in the chosen order, count:1 }`;
  after Print the weight box is empty and focused, batch kept; Print disabled for weight ≤ 0 or > 999.999; no `price`
  option in the other-text select; the weight's position (top/bottom) sticks via `saveSlot('weight', …)`.
- [ ] **Step 2:** run → FAIL. **Step 3:** implement. **Step 4:** run → PASS; check `LabelsTab.tsx` ≤ 500 lines.
- [ ] **Step 5: UI gate:** screenshots of the till Labels tab (weight mode) and admin Labels at 360 px (Studio light,
  Night dark) into `web/shots/weight/`; self-review against `docs/design/theme.md`; delete the shots after.
- [ ] **Step 6: Commit** `feat(labels): weight labels from the till's Labels tab and Setup → Barcode labels — pick the batch once, type each bag's weight`

### Task 8: The Weigh & print session (server)

**Files:**
- Create: `internal/api/weigh.go` (`weighApp = "weigh"`, `weighRoutes`, `fromWeigh`, `weighGate`), `internal/api/weigh_test.go`
- Modify: `internal/api/auth.go` (`Login`: `app == "weigh"` → no `takeDevice`, `WithApp(token, weighApp)`),
  `internal/api/device.go` (`movedTo` returns "" for `fromWeigh`), `internal/api/api.go` (add `weighGate` after `shelfGate`),
  `internal/api/dto.go` (`LoginRequest.App` comment: `"shelf" | "weigh"`) → `make types`

**Interfaces:**
- Produces: `weighRoutes` = exactly: `GET /api/v1/me`, `POST /api/v1/presence`, `GET /api/v1/till/config`, `GET /api/v1/till/products` (search),
  `GET /api/v1/till/products/:id`, `GET /api/v1/till/products/:id/lots`,
  `GET /api/v1/till/products/barcode/:code`, `GET /api/v1/till/products/:id/label-fields`, `POST /api/v1/till/labels`,
  `POST /api/v1/till/labels/preview` (check each path against the registered Echo route names; `/me` and `/auth/*` are jwt-only).
- [ ] **Step 1: Failing Go tests** (`LBL-5`), each a sales person and a cashier: sign in with `app:"weigh"` → 200, cookie
  set; then a `till/labels` print (with `KAROTS_NO_SPOOL`) → 204; `POST /till/sales`, `POST /till/drawer/…`,
  `POST /admin/stock/adjust`, `GET /admin/products` → 403 `Weigh & print can't do that`; the same person signed in on a
  PC device first stays on it (a request from that PC device after the weigh sign-in is not `SESSION_LOCKED`);
  a deactivated user's weigh sign-in → refused as any sign-in.
- [ ] **Step 2:** `make test` for `./internal/api` (or `go test -exec "$PWD/bin/testdb exec" ./internal/api -run Weigh`) → FAIL.
- [ ] **Step 3:** implement (mirror `shelf.go`'s gate; no tick — every role may use it).
- [ ] **Step 4:** run → PASS; `make check-core` OK.
- [ ] **Step 5: Commit** `feat(labels): Weigh & print signs in on its own — label routes only, never a device, so the person stays on their till (LBL-5)`

### Task 9: The `/weigh` page

**Files:**
- Create: `web/src/routes/weigh.tsx` (full screen, outside the signed-in shells, like `x.$key.$.tsx`),
  `web/src/features/weigh/WeighPage.tsx` (sign-in + bench), `web/src/features/weigh/WeighSignIn.tsx`,
  `web/src/features/weigh/WeighPage.test.tsx`
- Modify: `web/src/api/session.ts` only if `redirectFor` would bounce `/weigh` (it must not)

**Interfaces:**
- Consumes: `WeightDesigner` (Task 7), the existing product search (`searchQuery`), `PinField`, `POST /auth/login` with `app:'weigh'`.
- Produces: route `/weigh`.
- [ ] **Step 1: Failing tests:** not signed in → phone + PIN form (`autocomplete="off"`, PIN `type="text"` with
  `-webkit-text-security`, per AGENTS); sign in posts `app:'weigh'`; signed in → search box (a scanned barcode picks the
  product), then `WeightDesigner`; a print adds a row to "Printed just now" (product, weight, time, newest first, last 10);
  an `UNAUTHORIZED` / `SESSION_LOCKED` answer shows the sign-in again (never navigates to `/login` or `/lock`); a print
  that fails with a network error shows "The PC can't be reached — nothing was printed".
- [ ] **Step 2:** run → FAIL. **Step 3:** implement (phone-first; works at 360 px; tokens only).
- [ ] **Step 4:** run → PASS.
- [ ] **Step 5: UI gate:** `/weigh` at 360 px and 768 px, Studio light + Night dark + Bazaar light, signed out and mid-bagging;
  self-review (card edges stay inside at 360 px, memory `shot-review-edges`); delete the shots after.
- [ ] **Step 6: Commit** `feat(labels): Weigh & print — a phone page at the weighing bench: pick the item and batch, type each bag's weight, print`

### Task 10: End to end, docs, screenshots

**Files:**
- Create: `web/e2e/weight-labels.spec.ts`
- Modify: `web/e2e/pocket.spec.ts` (or `pocket-plugins.spec.ts`) — one offline weight scan; `web/docs-shots/shots.spec.ts`
  (weight label + `/weigh` shots); `docs/guide/printing.md`, `docs/guide/till.md`, `docs/guide/stock.md` (intake label texts),
  `docs/guide/plugins/pocketcashier.md` (weight stickers work on the phone), README feature grid if it lists labels;
  `docs/status.md` (Waiting for the next Release).
- [ ] **Step 1: Playwright** (import `test` from `e2e/fixtures.ts`): admin gives a kg product two lots at different prices;
  a sales person signs in at `/weigh` on a 360 px page, picks the product and the dearer batch, types 1.25, prints
  (Classic and Image modes, `KAROTS_NO_SPOOL`); reads the printed code from the print request; a cashier on the PC till
  types that code → one line, 1.250 kg, the dearer batch's price, no "Which price?" dialog; the sales person is still on
  their PC till afterwards; sell out that batch and scan again → "Which price?" with 1.250.
  Pocket: offline, typing a weight code adds the line.
- [ ] **Step 2:** `cd web && bunx playwright test e2e/weight-labels.spec.ts` → PASS (and the Pocket spec).
- [ ] **Step 3:** guides updated; `make docs-shots` (a running Demo Room) for the new shots; check them by eye.
- [ ] **Step 4:** `make test-all` → green (log in `~/.cache/karots-logs/full-*`); delete this plan and the spec
  (`docs/plans/`, `docs/specs/`), update `docs/status.md`.
- [ ] **Step 5: Commit** `docs: weight labels and Weigh & print in the guides, screenshots and status`
