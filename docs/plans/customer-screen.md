# Customer screen Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** A plugin `customerscreen` that shows the customer an idle screen saver, the live cart and an After Pay
screen, in four designs the system user picks and the shop admin colours, texts and fills with pictures and muted videos.

**Architecture:** The till (core) hands a generic *till view* to a new `tillWatchers` slot; the plugin forwards it
(fire-and-forget, debounced) to its server routes, which keep the latest view per till device in memory and stream it
over SSE to every screen paired with that device. The screen is a plugin surface (`/x/customerscreen`) that works the
same on a second monitor now and a tablet / Karots Shelf later.

**Tech Stack:** Go (Echo, sqlx, goose plugin migrations), React + TanStack Query, Motion via `tx()`, theme tokens.

**Spec:** `docs/specs/customer-screen.md` (mockups: `.superpowers/brainstorm/43678-1795962317/content/idle-designs-v3.html`,
`selling-v1.html`).

## Global Constraints

- Core is plugin-inert: core Go / `web/src` outside `web/src/plugins` never names `customerscreen`; seams are generic.
- A customer screen never slows or stops a sale: every push is fire-and-forget; errors are swallowed on the till.
- The cart is never stored: no table holds a till view; memory only.
- Design keys: `poster | split | clock | tiles` (default `split`). Chosen only by the system user.
- Admin owns: colours, idle big + small line, paid big + small line, slideshow (pictures + videos, order, seconds per
  picture), ticker lines, ads-while-selling switch, paid seconds (default 6).
- Media are **files in `uploads/customerscreen/` next to the binary, never in the database**; the table holds the URL.
  Videos: MP4 / WebM only, ≤ 50 MB each, ≤ 500 MB of media in all; played `muted autoplay playsinline`, to their end.
  Pictures: scaled down to ≤ 1920 px on the server.
- The files are never backed up; a listed file that's missing is skipped on the screen and shown as "File missing —
  upload it again" on the admin page.
- Theme tokens only on admin / Appearance UI (`theme/guard.test.ts`). The screen page's colours come from the admin's
  colour set as CSS variables, defaulting to the shop palette's tokens.
- Files ≤ 500 lines. Admin page works at 360 px. Rule book → failing test → code. No AI attribution in commits.
- Rule ids `CSC-n`, file `docs/rules/plugins/customerscreen.md`.
- Price Rs. 1,000 one time (Shop Rules §15, own row).

## Review Focus

1. **Till offline from the plugin route / server slow** → the till sells normally; no toast, no spinner. Test in Task 6.
2. **Two screens on one till, one screen re-paired to another till** → both screens follow; a re-paired screen stops
   receiving the old till. Test in Task 4.
3. **Server restarts mid-sale** → screens reconnect (EventSource retry) and show idle until the next till change; the
   next change shows the whole cart, not a diff. Test in Task 4 (view is always the whole state).
4. **Cashier holds / clears the sale, locks or signs out** → screen goes idle (empty view pushed; sign-out / lock pushes
   empty). Test in Task 3.
5. **A huge or wrong media upload** (a 40 MB video, a .mov, a PDF renamed .jpg) → refused with a plain message, nothing
   stored. Test in Task 5.

---

### Task 1: Rule book

**Files:**
- Create: `docs/rules/plugins/customerscreen.md`
- Modify: `docs/rules/plugins/README.md` (its row), `docs/rules/questions.md` only if something is unknown

- [ ] **Step 1: Write the area file** in the plugins' format (see `docs/rules/plugins/requests.md`): code / tables
  line, the words, the grid (Features: Pair, Push view, Paid, Stream, Settings, Media, Design, Unpair × Do / Screen
  / Till (core) / Backup / Faults), and these rules, each with `Checked by:`:
  - CSC-1 A pairing code is 6 digits, shown by an unlinked screen, valid 10 minutes, used once; pairing links that
    screen to the till device that typed it (one screen → one till; a till may have several screens).
  - CSC-2 A screen shows **idle** when its till's view has no lines (or there is no view yet), **selling** while it
    has lines, **paid** for `paid_seconds` after a sale, then idle.
  - CSC-3 The figures a screen shows are the till's own: total = `saleTotal`, You save = line discounts + the bill
    discount, change = the sale's `changeGiven`; nothing is re-computed on the screen.
  - CSC-4 A push that fails, is slow, or meets no paired screen never delays, blocks or warns the till.
  - CSC-5 No till view is stored in the database (memory only; a restart forgets them).
  - CSC-6 The design is set only by the system user; anyone else gets 404.
  - CSC-7 Colours, lines, ticker, slideshow order / seconds, ads switch and paid seconds are set by admin or manager;
    an empty line isn't shown.
  - CSC-8 Media are files in `uploads/customerscreen/`, never in the database: pictures (PNG / JPEG / WebP, scaled
    to ≤ 1920 px) and videos (MP4 / WebM, ≤ 50 MB); ≤ 500 MB in all; anything else refused, no file or row left.
  - CSC-9 A screen's key reads only its own till's view and the shop's look; without a valid key nothing; unlinking
    (admin) or re-pairing cuts the old stream within one ping.
  - CSC-10 Settings, the media list and screens go into backups (data group); the media files never do. A listed
    file that's missing is skipped by the screen (the slideshow goes on) and shown as "File missing — upload it
    again" on the admin page; a restored shop's screens reconnect.
  - CSC-11 Signing out, locking, holding a sale and New Sale push an empty view (the screen goes idle).
- [ ] **Step 2: Commit** `docs(rules): customer screen (CSC)`.

### Task 2: Generic core seams (React)

**Files:**
- Modify: `web/src/plugins/slots.ts` (types + `tillWatchers`, `appearanceSections`; `Surface.secondScreen?`)
- Create: `web/src/features/till/cart/view.ts`, `web/src/features/till/cart/view.test.ts`
- Modify: `web/src/features/till/TillProvider.tsx` (call watchers on state change; empty on unmount / sign-out / lock)
- Modify: `web/src/features/till/checkout/useCheckout.ts` (call `onPaid` after the sale commits, beside `tillAfterSale`)
- Modify: `web/src/routes/_authed/admin/system.appearance.tsx` (render `appearanceSections` in a `Fold` each)
- Create: `web/src/routes/second-screen.tsx` (renders the first surface with `secondScreen: true`, else a plain
  "Nothing to show on this screen" page in theme tokens)
- Test: `web/src/routes/-second-screen.test.tsx`

**Interfaces — Produces:**
```ts
export type TillViewLine = { key: number; name: string; qty: number; unitPrice: number; discount: number; net: number; group: string }
export type TillView = { lines: TillViewLine[]; count: number; lastKey: number; customer: string; saved: number; total: number }
export type TillPaid = { total: number; given: number; change: number; methods: string[]; customer: string; saved: number }
export type TillWatcher = { key: string; onView(v: TillView): void; onPaid(p: TillPaid): void }
export type AppearanceSection = { key: string; title: string; hint?: string; Section: ComponentType }
// slots: tillWatchers: [] as TillWatcher[], appearanceSections: [] as AppearanceSection[]
// Surface gains: secondScreen?: boolean
export function tillView(s: TillState, customerName: string): TillView   // cart/view.ts
```

- [ ] **Step 1: Failing tests** in `view.test.ts`: a cart of 2 × Panadol 120, a two-member group "Tea + Bun combo"
  with fixed per-unit discounts summing 50, Anchor 1250 at 5 % → `total === 1577.5`, `saved === 112.5`,
  `lines[1].group === 'Tea + Bun combo'`, `lastKey === s.lastAddedKey`, `count === 4`; a bill discount of 100 fixed →
  `saved` grows by 100 and `total === saleTotal(s)`; a payout line counts in `total` and never in `saved`; an empty
  cart → `{ lines: [], count: 0, total: 0, saved: 0 }`.
- [ ] **Step 2: Run** `cd web && bunx vitest run src/features/till/cart/view.test.ts` → FAIL (no module).
- [ ] **Step 3: Implement `tillView`** from `totals.ts` only (`lineNet`, `lineDiscount`, `saleTotal`,
  `billDiscount`); `count` = sum of qty of non-payout lines rounded to 3 dp.
- [ ] **Step 4: Watchers in `TillProvider`**: a `useEffect` on `[state.lines, state.billDiscount,
  state.billDiscountType, state.customerId]` calls each watcher's `onView` inside `try {} catch {}`; on unmount (sign
  out, lock route) it sends `tillView` of an empty state. `useCheckout` calls `onPaid({ total: num(res.total), given:
  num(res.paidAmount), change: num(res.changeGiven), methods: res.methods, customer: res.customerName, saved })` with
  `saved` from the state before reset, each in `try/catch`.
- [ ] **Step 5: Test** a watcher that throws does not stop `run` completing (extend the existing checkout test file
  that mocks `api`: push a throwing watcher, assert the sale still dispatches `newSale`).
- [ ] **Step 6: `/second-screen` route + Appearance sections**; test: with a surface `{ key: 'demo', secondScreen:
  true }` registered the route renders it; with none it shows "Nothing to show on this screen".
- [ ] **Step 7: Run** `make test-web` and `make check-core` → PASS. **Commit** `feat(till): till watchers, Appearance
  sections and a second-screen page for plugins`.

### Task 2b: Core uploads folder

**Files:**
- Create: `internal/uploads/uploads.go` (+ `uploads_test.go`)
- Modify: `internal/plugin` (`Core.Uploads` for plugins), `internal/app` (serve `/uploads/*`), `.gitignore` (`uploads/`)

**Interfaces — Produces:**
```go
type Dir struct{ Root string }                         // <dir of the binary>/uploads (dev: ./uploads)
func (d Dir) Save(plugin, ext string, r io.Reader, max int64) (url string, size int64, err error) // .tmp, fsync, rename; url = /uploads/<plugin>/<random>.<ext>
func (d Dir) Remove(url string) error                  // only inside Root; a missing file is fine
func (d Dir) Exists(url string) bool
```
- [ ] **Step 1: Failing tests**: `Save` past `max` leaves no file (no `.tmp` either); `Remove("/uploads/../x")` is
  refused; `/uploads/<p>/<f>` answers a Range with 206, `../` with 404, a missing file with 404; backups never contain
  anything from `uploads/` (a backup taken with a file present has the same tables-only shape).
- [ ] **Step 2: Run → FAIL, implement, run → PASS. Commit** `feat(uploads): a files folder for plugins, served
  as-is, never backed up`.

### Task 3: Plugin skeleton, tables, ledger checks

**Files:**
- Create: `plugins/customerscreen/{plugin.json,customerscreen.go,store.go,ledger.go}`,
  `plugins/customerscreen/migrations/{embed.go,0001_customerscreen.sql}`, `plugins/customerscreen/store_db_test.go`
- Create: `web/src/plugins/customerscreen/index.tsx` (empty `register` for now)

**Interfaces — Produces:**
```sql
cs_settings (id smallint PK CHECK (id = 1), design text NOT NULL DEFAULT 'split' CHECK (design IN ('poster','split','clock','tiles')),
  colours jsonb NOT NULL DEFAULT '{}', idle_big text NOT NULL DEFAULT '', idle_small text NOT NULL DEFAULT '',
  paid_big text NOT NULL DEFAULT 'Thank you!', paid_small text NOT NULL DEFAULT '', ticker text[] NOT NULL DEFAULT '{}',
  ads_while_selling bool NOT NULL DEFAULT true, paid_seconds int NOT NULL DEFAULT 6 CHECK (paid_seconds BETWEEN 2 AND 30),
  updated_at timestamptz NOT NULL DEFAULT now())         -- one row inserted by the migration
cs_media (id bigserial PK, kind text CHECK (kind IN ('picture','video')), url text NOT NULL UNIQUE, size bigint,
  seconds int NOT NULL DEFAULT 8 CHECK (seconds BETWEEN 2 AND 120), position int NOT NULL, name text, created_at timestamptz)
cs_screens (id bigserial PK, name text NOT NULL DEFAULT '', key_hash text UNIQUE NOT NULL, code text, code_until timestamptz,
  device text, linked_at timestamptz, last_seen timestamptz, created_at timestamptz NOT NULL DEFAULT now())
```
```go
type Settings struct { Design string; Colours map[string]string; IdleBig, IdleSmall, PaidBig, PaidSmall string; Ticker []string; AdsWhileSelling bool; PaidSeconds int }
func (s *Store) Settings(ctx) (Settings, error); func (s *Store) SaveSettings(ctx, Settings) error; func (s *Store) SetDesign(ctx, string) error
func (s *Store) MediaList(ctx) ([]Media, error)  // no bytes
func (s *Store) AddMedia(ctx, Media) (Media, error)  // the file is already saved by uploads.Dir; DeleteMedia removes it after the row
func (s *Store) ReorderMedia(ctx, ids []int64) error; func (s *Store) UpdateMedia(ctx, id int64, seconds int) error; func (s *Store) DeleteMedia(ctx, id int64) error
func (s *Store) NewScreen(ctx) (id int64, key, code string, err error); func (s *Store) Pair(ctx, code, device string) (int64, error)
func (s *Store) ScreenByKey(ctx, key string) (Screen, error); func (s *Store) Screens(ctx) ([]Screen, error); func (s *Store) Unlink(ctx, id int64) error
```
Keys: 32 random bytes hex, stored as SHA-256 hex. Codes: 6 random digits, unique among live codes.

- [ ] **Step 1: Failing store tests** (`store_db_test.go`, `ltest.NewDB(t)`): settings row exists with defaults; a
  code pairs once and then `Pair` with it returns an error; an expired code (code_until past) fails; pairing sets
  `device`; a delete removes the row and then its file; `ReorderMedia` sets positions 0..n-1.
- [ ] **Step 2: Run** `make test PKG=./plugins/customerscreen/...` (or `go test -exec bin/testdb …`) → FAIL.
- [ ] **Step 3: Implement** plugin (`Key() "customerscreen"`, `Name() "Customer screen"`), migration, store;
  `reg.AddDataGroup(plugin.DataGroup{Key: "customerscreen", Name: "Customer screen", Tables: []string{"cs_settings",
  "cs_media", "cs_screens"}})`.
- [ ] **Step 4: Ledger checks** (`ledger.go`): CSC-1 no two live codes equal and no linked screen without device;
  CSC-8 sizes within limits, total ≤ 500 MB, every url under `/uploads/customerscreen/`. In the test, corrupt a row to prove each fires (`ltest.Check`).
- [ ] **Step 5: Run** → PASS. `make plugins P=all && make build` compiles; `make core-only`. **Commit**
  `feat(customerscreen): tables, store, pairing codes (CSC-1, CSC-8, CSC-10)`.

### Task 4: Live views and the stream (Go)

**Files:**
- Create: `plugins/customerscreen/hub.go` (in-memory latest view per device + subscribers), `api_live.go`,
  `hub_test.go`, `api_live_test.go`

**Interfaces:**
- Consumes: Task 3 store.
- Produces (routes under `/api/v1/x`):
  - Cashier: `PUT /customerscreen/view` body `View` (the `TillView` JSON) — keyed by `X-Ks-Device`; the server adds
    `cashier` (the signed-in user's name). `POST /customerscreen/paid` body `Paid`. `POST /customerscreen/pair`
    `{code}` → `{screenId}`. `GET /customerscreen/linked` → `{screens: n}` for this device.
  - Public: `POST /customerscreen/screens` → `{key, code}` (rate-limited by IP like sign-in); `POST
    /customerscreen/ticket` `{key}` → `{ticket, code?}` (code while unlinked; refreshes an expired one);
    `GET /customerscreen/stream?t=<ticket>` SSE.
  - SSE events: `look` (settings + media list, on connect and on every settings / media change), `view` (`{cashier,
    view}` on connect and every push), `paid` (`Paid`), `linked` (when a waiting screen gets paired), `ping` every 20 s.
```go
type Hub struct{ /* mu; views map[device]Live; subs map[device]map[*sub]struct{}; waiting map[screenID]*sub */ }
func (h *Hub) Push(device string, l Live)            // replaces, fans out
func (h *Hub) Paid(device string, p json.RawMessage)
func (h *Hub) Subscribe(device string) (*sub, Live, func())
func (h *Hub) Look(b []byte)                         // fan out to all
func (h *Hub) Cut(screenID int64)                    // unlink / re-pair
```
  Tickets as in `plugins/pocketcashier/feed.go` (one-time, a minute).

- [ ] **Step 1: Failing hub tests**: two subscribers on one device both get a push; a subscriber on device B gets
  nothing from A; `Cut` closes that screen's channel; a late subscriber gets the latest view at once; a slow
  subscriber (full channel) drops the oldest, never blocks `Push` (time-boxed test, < 50 ms).
- [ ] **Step 2: Failing API tests** (`ltest` shop with the plugin): new screen → code; cashier pairs with it; ticket →
  stream receives `view` with `cashier` set after a `PUT /view`; a wrong / missing ticket → 401; a used ticket → 401;
  re-pairing the screen to another device: the old device's push no longer reaches it; no `cs_*` column holds a
  line name after pushes (CSC-5).
- [ ] **Step 3: Run** → FAIL. **Step 4: Implement**; the stream writes with a flush per event and returns on
  context done. **Step 5: Run** → PASS. **Commit** `feat(customerscreen): live till views to paired screens
  (CSC-1, 2, 5, 9)`.

### Task 5: Settings, media and design routes (Go)

**Files:**
- Create: `plugins/customerscreen/api_admin.go`, `media.go`, `api_admin_test.go`

**Interfaces — Produces:**
- Admin (`reg.Admin()`): `GET/PUT /customerscreen/settings` (`Settings` minus `Design`, plus read-only `design`),
  `GET /customerscreen/media`, `POST /customerscreen/media` (multipart `file`), `PUT /customerscreen/media/order`
  `{ids}`, `PUT /customerscreen/media/:id` `{seconds}`, `DELETE /customerscreen/media/:id`,
  `GET /customerscreen/screens`, `DELETE /customerscreen/screens/:id` (unlink → `Hub.Cut`).
- System only (`reg.Admin()` + `middleware.RequireSystemUser()`): `PUT /customerscreen/design` `{design}`.
- Files are served by core's `/uploads/*` (Task 2b). Adverts aren't secret (my call; no key in URLs).
- Upload streams to `uploads.Dir.Save` with the per-kind max, then checks the total (≤ 500 MB) and the content; a
  refused file is removed before answering.
- Every change calls `Hub.Look` so screens update live.
```go
func sniffMedia(b []byte, name string) (kind, mime string, err error) // http.DetectContentType + extension; mp4/webm/png/jpeg/webp only
```
Pictures: `receiptimg`-style decode + scale to ≤ 1920 px, re-encoded JPEG (PNG kept if it has transparency).

- [ ] **Step 1: Failing tests**: cashier PUT settings → 403; manager PUT → 200; non-system admin PUT design → 404,
  system → 200 and a stream gets `look`; design `"neon"` → 422; 51 MB mp4 → 422 "too big" and no file left in `uploads/`; a `.mov` → 422; a PDF named
  `.jpg` → 422; a 3000 px PNG comes back ≤ 1920 px; ticker of 21 lines
  or a line over 200 chars → 422 (my limits); empty lines are dropped on save.
- [ ] **Step 2–4: Run → FAIL, implement, run → PASS.** Audit each change (`audit.ActionSettings`-style, as core).
- [ ] **Step 5: Commit** `feat(customerscreen): settings, slideshow media and the design (CSC-6, 7, 8)`.

### Task 6: The till side (React)

**Files:**
- Modify: `web/src/plugins/customerscreen/index.tsx`
- Create: `web/src/plugins/customerscreen/push.ts`, `push.test.ts`, `PairPanel.tsx`

**Interfaces:**
- Consumes: Task 2 `TillWatcher`, Task 4 routes.
- Produces: `createPusher(send: (path: string, body: unknown) => Promise<unknown>, waitMs = 120): TillWatcher`.

- [ ] **Step 1: Failing tests** (`push.test.ts`, fake timers): five `onView` calls within 120 ms send one PUT with the
  last view; `onPaid` sends at once and cancels a pending view; a `send` that rejects or never resolves doesn't throw
  and the next view still goes; while a send is in flight, newer views coalesce into one follow-up.
- [ ] **Step 2: Run** → FAIL. **Step 3: Implement**; `send` uses `api` with a 2 s abort and catches everything.
  Only pushes when `GET /linked` said `screens > 0` (checked on mount and after pairing, re-checked every 60 s), so
  tills without screens send nothing.
- [ ] **Step 4: `PairPanel`** as a `tillActions` entry "Customer screen": a 6-digit field (PinField-like, no browser
  memory), Link → success shows "Linked — the screen now follows this till"; also lists how many screens follow it.
- [ ] **Step 5: Run** `make test-web` → PASS. **Commit** `feat(customerscreen): the till sends its view, Customer
  screen pairing (CSC-4, 11)`.

### Task 7: The screen page (four designs × idle / selling / paid)

**Files:**
- Create in `web/src/plugins/customerscreen/screen/`: `Screen.tsx` (surface: key in `localStorage`
  `ks-cs-key`, pairing code view, EventSource with reconnect via a fresh ticket), `state.ts` + `state.test.ts`
  (phase machine), `Slideshow.tsx` (pictures for `seconds`, videos `muted autoplay playsinline` to `ended`, preloads
  next; a file that fails to load (`onError`, 404) is skipped at once and the slideshow goes on — all missing → the
  design's no-photo look), `Ticker.tsx`, `Clock.tsx`, `colours.ts` (+ test), `designs/{Poster,Split,ClockTicker,Tiles}.tsx`,
  `designs/parts.tsx` (CartLines, TotalBlock, PaidBlock shared)
- Modify: `index.tsx` (`s.surfaces.push({ key: 'customerscreen', Surface: Screen, secondScreen: true })`)

**Interfaces — Produces:**
```ts
type Phase = { kind: 'idle' } | { kind: 'selling'; view: TillView } | { kind: 'paid'; paid: TillPaid; until: number }
function next(p: Phase, ev: { type: 'view'; view: TillView } | { type: 'paid'; paid: TillPaid } | { type: 'tick'; now: number }, paidSeconds: number, now: number): Phase
const COLOUR_KEYS = ['bg','text','muted','panel','panelText','accent','save','highlight','strip','stripText'] as const
function screenVars(colours: Record<string,string>): Record<`--cs-${string}`, string> // missing → var(--<palette token>)
```
Design props: `{ look: Look; phase: Phase; cashier: string; shop: ShopInfo }` (shop name / address / phone / logo from
the existing public login info).

- [ ] **Step 1: Failing `state.test.ts`**: empty view → idle; lines → selling; paid → paid until `now + paidSeconds`;
  a view with lines during paid → selling at once (next customer); a tick past `until` → idle; an empty view during
  paid keeps paid until it ends (core resets the cart right after Pay).
- [ ] **Step 2: Failing `colours.test.ts`**: a set colour wins; a missing one falls back to its palette token;
  invalid CSS colour strings are dropped (reuse `features/appearance/colourValue.ts`).
- [ ] **Step 3: Run → FAIL. Implement** `state.ts`, `colours.ts`, then the four designs as in the mockups
  (`idle-designs-v3.html`, `selling-v1.html`): sizes in `cqw` on a container, so any monitor scales; 4:3 and portrait
  stack (cart above total; slideshow below) without overflow. Empty idle / paid lines aren't rendered. The highlighted
  line = `view.lastKey`. Card / other tenders: "Paid by <method>" instead of the change. No ads while selling when
  `adsWhileSelling` is off.
- [ ] **Step 4: Run** `make test-web` → PASS. **Step 5: UI gate:** Playwright screenshots of each design × idle /
  selling / paid × Studio + Night × light / dark at 1920×1080, plus 1024×768 and 1080×1920 for Split; review each
  against the mockups (edges, nothing clipped, text readable). **Commit** `feat(customerscreen): the screen — four
  designs, slideshow with muted video, After Pay (CSC-2, 3)`.

### Task 8: Admin page and Appearance section

**Files:**
- Create: `web/src/plugins/customerscreen/admin/{ScreenPage.tsx,TextsForm.tsx,SlideshowEditor.tsx,ColoursEditor.tsx,Screens.tsx,Preview.tsx}`,
  `web/src/plugins/customerscreen/DesignPicker.tsx`, `api.ts`
- Modify: `index.tsx` (`apps` tile "Customer screen" → `/admin/x/customerscreen`, `adminPages`, `appearanceSections`
  `{ key: 'customerscreen', title: 'Customer screen', Section: DesignPicker }`)

- [ ] **Step 1: Build** with the admin kit (`PageHead`, `FormSheet`, fields, `ConfirmButton`): Texts (idle big / small,
  paid big / small, ticker lines, paid seconds, ads-while-selling), Slideshow (upload, drag to reorder — reuse
  `layoutDrag.ts`'s pattern — seconds per picture, video shows its length, delete, "x MB of 500 MB used", "Pictures and videos aren't backed up — keep your own copies", and a missing file's row says "File missing — upload it again" (`GET /media` returns `missing: true` from `Dir.Exists`)), Colours
  (one row per `COLOUR_KEYS`, swatch + value, "Reset to palette"), Screens (name, linked till, last seen, Unlink).
  Preview: the real design component in a 16:9 box, tabs Idle / Selling / Paid with a sample cart. DesignPicker:
  four cards drawing the real designs with sample data; Save via `PUT /design`.
- [ ] **Step 2: Vitest** for the pieces with logic: the MB counter, the reorder sends ids in shown order, Reset to
  palette clears every key.
- [ ] **Step 3: UI gate:** screenshots of the admin page at 360 px and 1280 px in Studio + Night light / dark, the
  Appearance section; nothing overflows (check card edges). **Commit** `feat(customerscreen): admin page — texts,
  slideshow, colours, screens; design on Appearance (CSC-6, 7)`.

### Task 9: Setup — second monitor

**Files:**
- Modify: `cmd/setup/linux_open.go`, `cmd/setup/windows_open.go`, `cmd/setup/browsers.go` (+ their tests), the Setup
  page's step options (`cmd/setup/page.go`), `internal/shopconf/shopconf.go` only if the choice must survive Update
  (it must: store `SecondScreen bool` there — the Builder's profile shows it per shop)
- Rule: add `SET-n` "Second screen" to `docs/rules/install.md` first.

- [ ] **Step 1: Rule + failing tests**: with `SecondScreen` on and a Chromium / Edge kiosk, the script starts a
  second relaunch loop opening `<tillURL>/second-screen` with its own profile and `--window-position=<x>,<y>` of the
  second display (Linux: from `xrandr --listmonitors`; Windows: `[System.Windows.Forms.Screen]::AllScreens`), same
  sentinel; Firefox kiosk → Setup log says "second screen needs Chrome or Edge" and skips it; one monitor at sign-in →
  loop waits and retries every 30 s, never blocks the till's loop. Kiosk exit (`killKiosk`) stops both (it matches
  `--kiosk` already — test it).
- [ ] **Step 2: Run → FAIL, implement, run → PASS.** Try on the `karots-main` VM with a second virtual display.
- [ ] **Step 3: Commit** `feat(setup): a second full-screen page on the second monitor (SET-n)`.

### Task 10: Battle tests, mutation

**Files:**
- Create: `plugins/customerscreen/battle/battle_db_test.go`

- [ ] **Step 1:** One case test per CSC rule on `ltest.Main` shop (names `TestCSC1_…`): pair, push, paid, idle after
  paid seconds (fake clock or short paid_seconds 2), unlink cuts, restart (new Hub) → idle; a sale with the plugin's
  route returning 500 (test hook) still completes and audits clean (CSC-4). `ltest.Check` after each.
- [ ] **Step 2:** `make battle` (detached, logs on disk) and `make mutate` for `plugins/customerscreen` (shards,
  NVMe); kill or explain each survivor. **Commit** `test(customerscreen): battle cases per rule, mutants read`.

### Task 11: Docs, shots, legal, Demo Room

- [ ] README plugin table + badge count; `docs/guide/plugins/customerscreen.md` (what it does, pairing, Setup's second
  monitor, the admin page); its row in `docs/guide/plugins/README.md`.
- [ ] `shots.spec.ts`: plugin key in the list; shots of the four designs (selling) + idle Split + the admin page.
  Demo Room: each built-in shop gets a few slideshow pictures + lines in its gen, so shots aren't empty. `make docs-shots`.
- [ ] Legal: First Schedule tick box (`order-form.html`), Shop Rules §15 row "Customer screen: a screen facing the
  customer — the cart as it's rung up, the change, and your own pictures and videos when nobody's buying" Rs. **1,000**
  (one time), "Everything" row's plugin count (eleven → twelve), bump the Shop Rules version on the cover; `make
  agreement`; `internal/docscheck` passes.
- [ ] **Commit** `docs: customer screen — guide, shots, legal (Rs. 1,000)`.

### Task 12: Whole review and full run

- [ ] Review the whole diff against the spec and this plan's Review Focus; fix findings test-first.
- [ ] `make test-all` → all green; `make check-core`; update `docs/status.md`; delete `docs/specs/customer-screen.md`
  and this plan in the final commit.
