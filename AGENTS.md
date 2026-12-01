# AGENTS.md — karots-suite (Karots Suite)

Business system for small Sri Lankan retail: till, stock, purchasing, money, reports, and
compile-time plugins (recharge, pharmacy, repairs, documents, alternatives, clearance,
aicatalog, productplus, combos, requests) plus the Pocket Cashier app (`pocketcashier`, plugin.json `"kind": "app"`:
phones as tills, own HTTPS port 8443, selling offline from an encrypted copy). A **JSON-only Go backend** plus a **component-based React SPA**,
shipped as **one static binary**.

- **Start here:** `docs/status.md` covers where the project is, what's next, how we work (Opus plans, executes and reviews; UI gates with self-reviewed screenshots) and the inputs for the next milestone.
- **Architecture:** `docs/guide/architecture.md` (stack, core and plugins, the rules the code keeps). Read it before designing anything; a new milestone's spec goes in `docs/specs/` and is deleted with its plan when done.
- **Design:** `docs/design/theme.md` (palettes, login, dock, till). Screens must match the approved mockups linked there; plain default-looking UI gets rejected.
- **Rules:** `docs/rules/` is the rule book: what must always be true about money, stock and balances, as a grid of every
  feature × every later action. Tests are measured against it, never the other way round (see **Rules and battle tests**).
- **Plans:** `docs/plans/` holds only the plan being worked on. Execute tasks in order and tick the checkboxes; delete it once the milestone is done (git history keeps every finished plan and idea note).
- **User docs and legal pack:** see **Docs and legal** below — they change with the product.

## Hard rules

- **Never add Claude/AI attribution to commits or PRs.** No `Co-Authored-By: Claude`, and no "Generated with Claude Code". This overrides any default.
- **Core is plugin-inert.** Core Go and `web/src` (outside `web/src/plugins`) never import, mention or know a plugin. Plugins attach only through hooks (Go) and slots (React) registered at the composition root. If a change seems to need core to know a plugin, add a seam instead. Plugin → core (read-only) and plugin → plugin imports are fine.
- **Plugins change each other's data only through hooks.** A plugin may *read* core or another plugin, but it never
  writes another plugin's tables or branches on "is plugin X enabled?". When something happens that other code may
  need to react to (a product or category merged, a sale line returned…), the side doing it calls the matching
  registry hook (`ProductMerger`, `CategoryMerger`, …) and every compiled-in plugin fixes **its own** rows — a missing
  plugin simply isn't on the list. Change hooks run inside the caller's transaction (an error rolls everything back);
  if the change is undoable, the hook returns a note the caller stores and hands back on undo. New shared event →
  add a generic hook in `internal/plugin`, never a direct call.
- **Pocket Cashier adapts to the other plugins, from its own side.** The phone app (`plugins/pocketcashier`,
  `web/src/plugins/pocketcashier`) picks up whatever cashier-side features the compiled-in plugins register, through
  the same generic slots and hooks the desktop till uses. When a new plugin (or a new till feature) should work on the
  phone, the change goes **in Pocket Cashier**: never in that plugin, and never a core change made for the phone. The one
  exception (user, 2026-11-05): a plugin may declare what its till screens read offline with `reg.AddOfflineData`; its logic
  doesn't change and it never mentions Pocket Cashier. It
  uses the slots the till does (`tillMenu`, `tillActions`, hints, `drawerSections`, `returnLineFields`, `tillTenders`,
  `tillAfterSale`) over `phoneTillApi`. Offline, `offline/fetch.ts` answers the screens' calls from `offline/routes/<key>.ts`
  and saves writes as `call` actions, which the server replays through the real route as that person; something made offline
  is called by a `tempNumber` (9e15 up) until then. **A new plugin that sells needs its route file there**, or its screen
  only works online.
- **Money and sales.** `internal/features/*` holds the domain logic. Money goes only through `cashflow.Move/MoveTx`. Sales are the source of truth for revenue.
- **Docs and legal move with the product.** A new plugin, feature, screen, service or price isn't done until its docs,
  screenshots and legal pack are updated (checklist under **Docs and legal**). `internal/docscheck` fails `make test`
  when a plugin is missing from them.
- **Every change in behaviour starts in the rule book** — a new feature, plugin, screen action, report, install /
  update / backup step, or a change to any of them (money, stock and balances most of all). First write the new rule,
  or improve the existing one, in `docs/rules/` (new feature = a new row in its area's grid, every square filled; a
  changed rule needs the user's yes; unknowns go in `questions.md`), then a failing test that names it, then the code.
  A bug fixed = the rule it broke (or the rule nobody had written) + a test that failed first. Never change a rule or
  weaken a test to fit the code. Only look-and-feel (layout, colours, wording) skips the rule book.
- **Files stay organised by concern, at 500 lines or fewer** (Go and TS).
- **Desktop till, mobile admin.** Every admin page, report and chart must work at 360px. The till is desktop/kiosk only.
- **Palettes, each with light and dark.** Components use theme tokens only (CSS variables — colours, `--radius`, `rounded-pill`, `--shadow`, `--glass`, `duration-(--dur)`, Motion via `tx()`), never raw colour classes, pixel corners or literal timings (`theme/guard.test.ts` fails on them), and never branch on which palette is active. See `docs/design/theme.md`: theme **Dock** has 22 built-ins (Studio, Night, Bazaar, Lagoon, Catppuccin + 17 famous / colourful ones, theme.md §1) and custom palettes, chosen shop-wide by the system user (`settings.skin`); **mode** (light/dark) is per device (`ks-mode` in `localStorage`). One CSS file per built-in in `web/src/theme/palettes/dock/`. Every screen works with every palette in both modes.

## Rules and battle tests

Core, every plugin and installing / running a shop are proven area by area (areas listed in `docs/rules/README.md`;
all done 2026-11-22). Each layer catches what the others miss:

| Layer | Where | Runs in |
|---|---|---|
| Rule book: feature × action grid, rule ids (`SALE-`, `DISC-`, `TEND-`, `RET-`, `TILL-`, `DRAW-` …) | `docs/rules/` | — |
| Auditor: read-only SQL, one check per rule visible in data | `internal/ledgercheck` (`ltest.Check`) | every battle test, a Demo Room year |
| Battle: a throwaway shop on the real server; a case test per rule; random shop days (`rapid`, own price check); power cuts (the real binary killed); two tills; double Pay | `internal/battle` | `make test` (short), `make battle` (long) |
| Proofs: money maths in Lean 4; Go and the till held to its cases | `proofs/` (`make proofs`, GitHub `proofs.yml`) | on change |
| Mutation: planted mistakes the tests must notice | `make mutate` (gremlins, Stryker) | by hand, per area |

**Doing a new area or feature (any behaviour, not only money):** fill its grid in `docs/rules/<area>.md` (every feature × every later
action; past `fix(` commits become rules; unknowns to `questions.md`, asked in one batch) → add its checks to
`internal/ledgercheck/<area>.go` (corrupt a row in the test to prove each fires) → case tests per rule in
`internal/battle/cases_<area>_test.go` → its actions in a random-days machine → `make battle`, `make mutate` → close
the gaps → `make test-all COVER=1` → update the coverage map (https://claude.ai/artifact/GSvAu11weLXS7PjRD4G8u9:
re-upload its four JSON datasets). After the 7 core areas, each plugin the same way (its own rules and checks).

**Writing tests that run side by side:** every Go package gets its own seeded database (`scripts/testdb`), every
Playwright worker its own server and database (`scripts/e2e-servers.sh`, ports 3100+i, Pocket 8543+i). So a test
never leans on what another file left behind (create what it needs, look things up exactly), a battle shop is
`newShop(t)` (+ `t.Parallel()`), and a throwaway database in Go is `ltest.NewDB(t)` (a copy of a migrated template).

## Docs and legal

| What | Where | Rebuilt by |
|---|---|---|
| README (pitch, feature grid, plugin table, badges) | `README.md` | hand |
| Guides for owners, resellers, developers | `docs/guide/` (one page per area, `plugins/<key>.md` per plugin) | hand |
| Screenshots | `docs/images/<area>/<name>.jpg` | `make docs-shots` (a running Demo Room; `web/docs-shots/shots.spec.ts`) |
| Licence and service terms | `LICENSE` (plain text; the PDFs read it) | hand |
| The agreement in the usual Sri Lankan form (`preamble.html` parties + recitals → terms from `LICENSE` → `attestation.html` IN WITNESS WHEREOF → `order-form.html` First Schedule, Order Details → Second / Third Schedules from `LICENSE`), Shop Rules & Service Guide (prices, free vs paid, refunds, shop rules), filled samples (agreement + notice), balance notice, lawyer review | `docs/legal/agreement/*.html`, `sample-kit.js` + `sample.js` / `sample-notice.js`, `lawyer-items.json`, `agreement.css` → `docs/legal/*.pdf` | `make agreement` |
| Legal research + lawyer checklist | `docs/legal/README.md` | hand |
| Third-party notices | `THIRD_PARTY_NOTICES.md` | `go run ./scripts/notices > THIRD_PARTY_NOTICES.md` |

**When you add a plugin:** README plugin table + badge count, `docs/guide/plugins/<key>.md` + its row in
`docs/guide/plugins/README.md`, the key in `shots.spec.ts`'s plugin list → `make docs-shots`, a tick box in the First
Schedule (`order-form.html`), a price row in the Shop Rules (§15) and the "all N plugins" Everything row (ask the user the price), then
`make agreement`. `internal/docscheck` checks all of these.

**When you add or change a feature or screen:** the guide page for its area (and README's grid if it's headline),
new / retaken screenshots (`make docs-shots`, add the shot to `shots.spec.ts` if it's a new screen — fill empty states
first), and a Demo Room data change if the shot needs it.

**When a service, price, refund or support rule changes (user's decision only):** `shop-rules.html` (bump its
version on the cover), `LICENSE` Second Schedule / clauses that mention it, the Order Details if a field changes, `sample.js`
if the sample no longer fits, `docs/legal/README.md` + `lawyer-items.json` if it raises a legal question, then
`make agreement`. Prices live only in `shop-rules.html` §15.

**When dependencies change:** regenerate `THIRD_PARTY_NOTICES.md`.

**karots-setup embeds `LICENSE` and `docs/legal/karots-suite-shop-rules.pdf`** (its "I agree" tick and the
recorded SHA-256s): after changing either, run `make agreement` and commit before a Release, so shops accept the
version they were given.

**Legal text** is a draft for a Sri Lankan attorney-at-law (`LICENSE` carries the DRAFT line the PDFs print). Never
present it as reviewed; record the lawyer's changes from the review form, then drop the DRAFT line.

## Layout

```
cmd/server/           boot, migrations, flags (-migrate -seed -demo -reset -init -support-pin; -backup <dir> /
                      -restore <file> for Setup — the till must be stopped);
                      enabled_plugins.go is GENERATED (committed core-only)
cmd/bootstrap/        Shop Builder: no flags = browser app — the shop list (shops.json profiles: plugins, OS,
                      database mode, ports, secrets, install id, channel) + Quick build; -shop <key|all>, -list;
                      writes both plugin lists, builds, restores them core-only. A shop build =
                      dist/<key>/ karots-setup + karots-setup.exe (a cashier PC may run the other system) + install.conf + the binary ("Add installer" off = binary only)
cmd/setup/            karots-setup, the shop's installer: double-click → page (UAC / pkexec) → modular steps per
                      role (main PC | cashier PC) and mode (file | server); only applies install.conf; -yes headless (+ -accept-terms).
                      "I agree" to the terms (root package `karots` embeds LICENSE + the Shop Rules PDF) gates Install /
                      Update and is recorded in terms-accepted.txt.
                      Uninstall (backup first → kept in C:\Karots backups / ~/Karots backups; nothing removed if it
                      fails), Bring back a shop at a first install, mode change on Update (backup → new mode → restore)
cmd/demo/             the Demo Room (one double-click binary, every plugin): launcher (lock on the demo's own install
                      ID, shop picker, proxy that adds the chrome, receipt + label printer emulators) re-runs itself
                      as -child per shop (plugin.Only, its own throwaway database, the real BuildServer); -templates
                      builds each built-in shop's year (make demo). Nothing is kept: data wiped at start and exit
internal/demo/        shops/ (the six built-in shops + make-your-own), gen/ (a shop's life through the real services
                      and API: the time machine moves every date; Past / Today; plugin gens; Sim = the shop selling
                      on its own + cheats), printer/ (decode ESC/POS + TSPL jobs), templates/ (embedded years),
                      ui/ (built chrome), allplugins/; gentest/ = plugin shops (DEMO_SHOP=<key>). Core never imports it
internal/shopconf/    install.conf — the Builder ⇄ installer contract (install settings + the final .env)
shops.json            every shop's profile, committed (private repo — it holds each shop's secrets)
internal/filedb/      file mode: the shop's own PostgreSQL 17 in data/ next to the binary (no DATABASE_URL +
                      a `-tags filemode` build, which embeds bundle/postgres.txz — placed by the builder)
plugins/<key>/        a plugin's Go half: plugin.json, init() → plugin.Register, own migrations
                      (goose_db_version_<key>), JSON routes on reg.Admin()/Cashier() → /api/v1/x/…
internal/app/         BuildServer + services.go (service construction + core seam wiring)
internal/api/         JSON /api/v1 — dto.go (all request/response types) + one file per area
                      till*.go — /api/v1/till/* (config, catalog, customers, drawer, sales, held, printing)
                      counter*.go — the till's counter tabs (dto_counter.go); reprints take ?size=58|80
                      admin*.go — /api/v1/admin/* (admin + manager): catalog (dto_catalog.go), stock
                      (dto_stock.go), purchasing — suppliers, purchases, reorder, returns, money sources
                      (dto_purchasing.go) — and people — customers, users (admin only) (dto_people.go);
                      sheets.go = CSV/XLSX/ODS download + import helpers
internal/spa/         go:embed of the built SPA (dist/) + index.html fallback
internal/features/*   domain services
internal/features/palettes/ custom palettes (CSS kept as-is; settings.skin = custom-<id>; public palette.css)
internal/features/reorder/ smart reorder levels: calc.go (pure arithmetic) + run.go (nightly 03:00 / boot when stale);
                      Auto products get reorder_level written, every product reorder_calc (the reason lines)
internal/update/      self-update (M8c): signed manifest in the shop's bucket folder (channel), check / download /
                      swap / BootGuard rollback; restart = exit 75, the supervisor (systemd / karots-start) starts it
internal/features/printmachines/ a cashier PC's printers: the helper (`karots-setup -print-agent <main>`, cmd/setup/print_agent.go) calls
                      out to the main PC; machine:// targets; a request's printers follow its socket address (settings.WithMachinePrinters)
internal/plugin/      plugin registry + data/behaviour hooks (Go side); started by internal/app/plugins.go
internal/middleware/  JWT cookie auth + guards (lock, PIN, role, system, kiosk, supplier)
docs/guide/ docs/images/ user docs + screenshots; docs/legal/ licence PDFs (agreement/ = sources); internal/docscheck
                      = plugins vs docs / legal guard; web/docs-shots/ = screenshot spec + agreement.ts (PDF printer)
migrations/           00001_baseline.sql (the first schema), 00002 sale line groups, 00003 product barcodes, 00004 recovery extra charge, 00005 product packs, 00006 backup copies, 00007 till closed_by; 00008 reorder auto + low-stock permission, 00009 unset (0) levels → Auto, 00010 print as (classic | image), 00011 custom palettes, 00012 label pictures (label_print_as + label_styles), 00013 itemised line groups; 00014 cheque payment method, 00015 cheques; 00016 sale replay (client_ref, rung_at, sale_flags), 00017 till review note, 00018 active device (one person, one device); 00019 expiry warning days (shop + supplier); 00020 give back (lot told date, given-back write-offs); 00021 recall (lot recalled, stop selling); 00022 loss credits waiting for a bill; 00023 loyalty_points dropped; 00024 discount payment method; 00025 sales person + tickets (held_sales.to_cashier, sales.prepared_by); 00026 ticket numbers unique; 00027 print machines (a cashier PC's print helper); 00028 receipts always print as pictures (print_as dropped); 00029 a cashier's linked barcode waits for review; 00030 unit costs keep 4 decimals; 00031 the shop's default unit (units.is_default); 00032 Karots Shelf access (users.can_use_shelf); 00033 receipt text size (settings.receipt_text_size); 00034 receipt thank-you line (settings.receipt_thanks); 00035 stock freeze (products.stock_frozen, settings.freeze_new_products, to_shelf movement); 00036 Sell page layouts (settings.sell_layouts, screen_sizes); 00037 a returned serial sells again (unique only while not returned); 00038 a sale's till session (sales.session_id: drawer cash and the Z count by it); 00039 a credit payment's one-time reference (customer_payments.client_ref); 00040 recovery undo (lot + cost before, a credit's bills and old debt, one recovery per loss); 00041 a return's till session (sale_returns.session_id: the Z's refunds given); 00042 stock put on the books marked (reference_type 'opening': an opening quantity, + Add batch / intake, a product's first stock — never a found-stock profit); 00043 overdue days (settings.customer_overdue_days, customers.overdue_days); 00044 a bill's received date (purchases.received_at, PUR-15); 00045 blind close (users.blind_close, settings.blind_show_difference); 00046 not for sale (products.not_for_sale, SALE-57); 00047 product form (settings.product_form, FORM-1); 00048 product picture (products.picture_url, PIC-1); 00049 product families (product_families, family_levels, family_values, product_variant_values; products.family_id / own_price / own_picture; barcode one owner incl. families, VAR); 00050 variants follow their family whoever writes them (triggers: names, shared fields both ways, a price written on a variant = its own) + purchase_items.price_for (VAR-17); 00051 a value's own selling price (family_values.selling_price, VAR-5); 00052 a value's wholesale price and cost (VAR-5, 6); 00053 a parent leaves out shared values (family_value_skips; own values add, VAR-2); next is 00054_
web/                  Vite + React + TS app → builds into internal/spa/dist
  go.mod              EMPTY module fence — stops `go ./...` walking node_modules. Do not delete.
  src/api/            client.ts (api<T>, ApiError), session.ts (meQuery, redirectFor), types.gen.ts
  src/components/ui/  shadcn primitives (owned, themeable)
  src/components/admin/ admin kit: PageHead, DataList (table/cards), FormSheet, PickerShell, Pager,
                      fields, ConfirmButton, EmojiPicker — every admin screen is built from these
  src/theme/          tokens.css + palettes/dock/*.css (palettes/tokens.ts = the token list), appearance.ts,
                      mode.ts, motion.ts (tx() for Motion), guard.test.ts,
                      AdminShell (dock, no sidebar) + Dock/Shelf/PhoneTabs/CommandPalette, TillShell, nav
  src/features/appearance/ Appearance (system user): PalettePicker, PaletteEditor (+ EditorControls, PreviewStrip,
                      draft.ts live preview, presets.ts), paletteCss.ts (palette file read/write), ReceiptStyles
  src/features/auth/  LoginHero, PinField (no browser memory), PinPad, AutoLock
  src/features/*      screens by area; src/routes/ = TanStack Router file routes
  src/features/till/  sell screen: cart/ (pure logic + reducer, Vitest), drawer/, catalog/, cart-ui/, pay/, checkout/
                      state in TillProvider (per-user sessionStorage); dialogs via TillUi; data via api.ts queries
  src/features/print/ Image printing: picture.ts (slip → PNG at printer dots), templates/ (one per slip kind),
                      styles/<key>/ (the eleven receipt styles' kits + whole-slip overrides; STYLES in styles/index.ts),
                      labels/ (labels as pictures: kit (paper, kinds, INK), codes (bars / QR at whole dots + quiet
                      zones), registry (kinds + fallbacks), picture (labelPictureQuery), print (printLabel: Image or
                      Classic, a failed picture prints Classic), LabelView; price/ = core's eight price styles)
  src/features/counter/ till tabs other than Sell (returns, credit, receipts, write-off, convert, labels, low stock,
                      warranty, suppliers, expenses): CounterPage (find | act), ProductFind/SaleFind, queries.ts
  src/features/admin/ admin screens by area (products, categories, units, groups, services, stock,
                      intake, conversions, labels); shared pickers: CategoryPicker, ProductPicker
  src/features/purchasing/ suppliers, purchases (entry / receive / PO + GRN docs), reorder, returns;
                      shared LineEditor + totals (margin guard) used by the counter too, MoneySourcePicker
  src/features/people/ customers, users, OpeningSheet (old balance), StatementSheet (print)
  src/routes/_authed/print/  printable pages (receipt, X/Z report, order, PO, GRN, statement, label sheet) — paper/ink tokens
  demo/               the Demo Room's pages + chrome (vanilla TS, own Vite build → internal/demo/ui/dist; make demo-web)
  src/plugins/        slots.ts + GENERATED enabled-plugins.ts (committed core-only) + <key>/index.tsx
                      (each plugin's React half: export default register(slots))
  src/plugins/slots.ts  typed plugin slots (apps, adminPages → /admin/x/<key>/*, tillMenu, tillActions,
                        tillCartHints, tillLineHints, drawerSections (on: open|close), tillTenders (offline?), surfaces (/x/<key>, own sign-in),
                        tillTabs, pageActions (a button on another plugin's page: it renders them without knowing who added them), tillReceiptKinds, slipTemplates (a plugin slip's Image-mode
                        template, by its ?data=1 kind — drawn with the style kit it gets, so it
                        follows every receipt style; label + sample for Appearance), labelTemplates (a plugin's
                        label kind "<plugin>.<kind>": sample + styles, Classic first; print it with printLabel),
                        returnLineFields, reportCards, settingsSections,
                        productFormSections, before/after-sale); TillApi.addGroup = cart line groups
                        (kept together, stored on sale_items.line_group*, printed as one block);
                        TillApi.addPayout = money given to the customer (a sale may total below zero)
scripts/              check-core.sh, e2e-users.sql (fixed e2e logins, not -seed's demo ones) + e2e-till.sql, notices/,
                      testdb/ (a database per Go test package), e2e-servers.sh (Playwright's servers), full-run.sh,
                      test-times.sh (where a run's time goes)
internal/ledgercheck/ the auditor (read-only rule checks); ltest/ = throwaway DBs + Check for tests
internal/battle/      battle tests (test files only): throwaway shop, cases per rule, random days, power cuts
proofs/               Lean 4.15 proofs of the money maths + cases/*.json the Go server and the till must match
docs/rules/           the rule book (grid per area, questions.md)
```

## Stack

- **Backend:** Go, Echo v4, sqlx, goose, Postgres 17. Postgres-only SQL is deliberate (pg_trgm, `::numeric`, `RETURNING`, `ON CONFLICT`).
- **Frontend:**
  - bun, Vite, React, TypeScript strict
  - TanStack Router, Query, Table, Form + Zod (add Table and Form when first needed)
  - Tailwind v4, shadcn/ui, sonner, lucide
  - ECharts for charts, Motion for animation
- **Types:** tygo generates `web/src/api/types.gen.ts` from `internal/api/dto.go`. Never hand-edit the generated file.
- **TanStack skills:** before TanStack work, run `intent list` in `web/` and `intent load` the matching skill.

## API conventions

- All JSON lives under `/api/v1`. Success is plain JSON. Errors are `{"error":{"code","message"}}`, from `apperr`.
- JSON fields are camelCase. Money is sent as decimal strings, never floats. Dates are ISO 8601.
- Protected groups use `h.protected` (jwt → unlocked → PIN chosen). `/me` and `/auth/*` are jwt-only by design.
- **Session codes the SPA routes on:** `UNAUTHORIZED` → `/login`, `SESSION_LOCKED` → `/lock`, `PIN_CHANGE_REQUIRED` → `/account/pin`.
- **Session cookie:** `pos_token`, httpOnly, SameSite=Strict. No token is ever visible to JS.
- **Device id:** every call carries `X-Ks-Device` (`web/src/lib/device.ts`); signed-in screens and the lock page beat
  `POST /presence` for the admin's Who's on now (`internal/features/presence`, in memory).
- **A new API area:** add DTOs to `dto.go` (or its `dto_<area>.go`), then `make types`, then write handlers in `internal/api/<area>.go`.
- **Thermal printing stays in Go** (`internal/escpos`). A4 and PDF documents are React print routes.

## Dev workflow

- **Ports:** Postgres `suite_db` on **5433** (400 connections, `docker-compose.yml`), Go server on **3000**, Vite on **5173**
  (proxies `/api`). Playwright's servers take **3100–3102** and Pocket **8543–8545** while it runs, so a dev server on 3000 / 8443 can
  keep running.
- `make db-up` → `make migrate` → `make dev` (air + Vite).
- **Tests:** `make test-all` = everything before a Release, side by side (Go, Vitest, Playwright, then check-core; ~9½ min on
  this PC, logs in `~/.cache/karots-logs/full-*`; `COVER=1` adds coverage). Alone: `make test` (Go, every package on its
  own database, all cores), `make test-web` (Vitest), `cd web && bunx playwright test` (3 workers, `E2E_WORKERS=n`;
  builds and seeds its own servers). `make battle` / `make proofs` / `make mutate` as above. Nothing reaches a real
  printer (`KAROTS_NO_SPOOL`). Run long ones detached with logs on disk (power cuts).
  **Use the machine fully:** Postgres data (`SUITE_PG_DATA` in `.env`) and heavy scratch dirs on the NVMe
  (`/mnt/nvme_512GB/karots/`), mutant replays as side-by-side shards (`scripts/replay-mutants.py … i/n`, ~9 on this PC;
  `SKIP=` resumes). Watch `vmstat` early in a long run and measure, never assume (2026-11-21: 5–8× faster).
- `make types` after any `dto.go` change. `make build` → `make verify-portable` (static, `CGO_ENABLED=0 GOAMD64=v1`).
- **Demo Room:** `make demo` (or Shop Builder → Demo Room) → `dist/demo/karots-suite-demo-room` + `.exe` (every built-in shop's
  year, ~6 min, kept in the user cache and reused while nothing that shapes the data changed — `cmd/bootstrap/demoyears.go`;
  `make demo-fresh` forces them; needs
  `POS_SUPPORT_SECRET` for its rotating unlock code, install id in `internal/demo/INSTALL_ID`). `make demo-dev` = this
  machine only, no years (shops build a 60-day past live); `KS_DEMO_UI_DIR=internal/demo/ui/dist` serves the chrome from
  disk. Owner contact on the watermark: `internal/demo/brand.go`.
- **Plugins:** `make plugins P=all` (or `P=clearance,…`) compiles plugins into the working tree for dev;
  `make core-only` puts the lists back — **never commit a plugin selection**. `make check-core` (in
  `make verify`) fails if core names a plugin or a list isn't core-only. Playwright builds with every
  plugin. A shop build: `make bootstrap` (Shop Builder in the browser).
- **Shop builds:** `make bootstrap` → Shops → **Release…** (build + publish to the shop's folder in the `karots-suite`
  R2 bucket; `make shop S=al-raj`) or **Test build** (local only, marked "Test build" on the Data page; `make shop-test
  S=al-raj`). A shop's **first install must be a Release**, or its Data page says "No update published". Release refuses
  uncommitted changes (except `shops.json` and the plugin lists) and code `make test-all` hasn't passed (BLD-6: a whole pass records its commit in `~/.cache/karots-logs/passed-commits`; later `docs/`-only commits still count). `.env` needs `POS_SUPPORT_SECRET`, `R2_*`, `CATALOGUE_DIR` (BLD-7),
  `UPDATE_BASE_URL`; `SUITE_RELEASE_KEY` is made on the first build — **keep a copy** (shops only take updates signed by
  it). Shops update from Setup → Data → Updates → Update (never by themselves). **Backup copies** (M8c2): every
  automatic backup is also copied to the shop's copy folder (USB / network; Builder preset `BACKUP_COPY_DIR`, then the
  Data page owns it — `backup_copies` table, never backed up) and, for paying shops, sealed to Karots cloud (Builder
  `.env` `CLOUD_BACKUP_URL/KEY_ID/SECRET`, tick per shop; `docs/cloud-backup-bucket.md`). A Windows
  server-mode main PC: tick **+ PostgreSQL** (or `-postgres`) to put the PostgreSQL installer (cached once in the user
  cache, SHA-256 pinned in `internal/shopconf`) beside the files — Setup uses it before winget / downloading. Carry `dist/<key>/` to the shop; double-click `karots-setup` there (Linux headless: `sudo
  ./karots-setup -yes -accept-terms`). A changed profile reaches a shop by building again and running Setup → Update — a
  **file ⇄ server change** is noticed there and carries the data across once "Change it" is ticked (`-change-mode`).
  **Move a shop to another PC:** Setup → Uninstall on the old one (its final backup), then the shop's folder + that backup
  on the new PC → Setup offers it under "Bring back a shop" (`-restore <file>`). Headless: `-uninstall
  [-remove-postgres] [-keep-dir …]`; `-no-backup` is for technicians only. Look at the
  installer page without installing: `karots-setup -dry` beside an install.conf. `build.ps1` = make on Windows.
- **File mode** (one-PC shops): Shop Builder → Database "One PC", or `go run ./cmd/bootstrap -plugins none
  -mode file`. Run the binary with no `DATABASE_URL` (and no `.env` setting it): data, auto-backups and the
  generated secret go to `data/` beside it (`-data` / `FILE_DB_PORT`, default 5434). `go test ./internal/filedb`
  downloads PostgreSQL once into the user cache (skipped with `-short` or offline).
- **The dev DB is disposable.** Drop and re-migrate freely.
- **Work style:** one task at a time, test-first, one commit per step, working on `main` (local).

## Hidden behaviours (must keep working)

- **System user** `0000000001`: its PIN rotates hourly (install ID + HMAC); `POS_SYSTEM_PIN` overrides it, with `2273` as the dev fallback. It's invisible to the shop and excluded from Activity and audit. It reaches Appearance by tapping its own name 8 times in the avatar menu — no nav item, ever.
- **Login-page Konami** (↑↑↓↓←→←→BA) reveals the install ID and server time. The install ID is also logged to the console.
- **Clock easter egg:** 7 taps on the login / lock clock (within 3s) open a games menu (`GameMenu.tsx`; tap or 1 2 3; closing a game returns to it) — coin catch (`CoinGame.tsx`), falling blocks (`BlockGame.tsx`) or Shop Rush (`ShopGame.tsx`: ring up a customer, then drag the customer's money into the cash drawer and give change from the shop's own notes (`loginInfo.notes/coins`) (no change total shown — work it out) or drag the customer's card into the card machine and key the amount, then drag the printed receipt (`loginInfo.receipt`, the real `Paper` look) to the customer), in `features/auth/`, best score per device; Esc closes it. It only paints over the page. Core, not a plugin (user: a pure easter egg); a game on the lock screen shows as "Playing …" on Who's on now.
- **Demo lock:** the Demo Room asks for the hourly code of its own install ID (support PIN app); Ctrl+Shift+D or five
  taps on its left-edge Demo tab open the cheat menu.
- **Kiosk Konami** → `POST /api/v1/kiosk/exit`, for admin and system only. The server writes the relaunch loop's sentinel and kills the `--kiosk` browser.
- **Auto-lock** after `lockTimeoutMinutes` of idle time. Unlock works for the same user or any admin.
- **Kiosk lockdown** (`web/src/lib/lockdown.ts`): F1–F12 never reach the browser (except on `/second-screen`, the customer screen: F11 = full-screen); F1 on a counter tab goes back to Sell; on the till / account / lock pages browser Ctrl combos, Alt+←/→ and right-click (outside text boxes) are off. **The system user is exempt** (support needs DevTools) — suite-only.
- **Till semantics:** F1 / "⟲ Menu" clears the **search only**. Only New Sale clears the cart.
- **No browser memory on PIN entry** (shared counter): `autocomplete="off"`, non-standard field names, and PIN inputs are `type="text"` with `-webkit-text-security: disc` — never `type="password"`, or a password manager will offer to save it.

## Gotchas

- `vite build` empties `internal/spa/dist` (including `.gitkeep`). `make web` restores it, so always build through make.
- `migrations/00001_baseline.sql` re-randomises `settings.install_id`. Never hard-code one in a migration, or every shop shares a support PIN.
- `go run` children can survive `pkill` and leave a stale server. Restart cleanly.
- The login limiter (burst 10, +1 per 2s) is keyed on the socket IP. The e2e specs import `test` from `e2e/fixtures.ts`, which waits out a 429. Import from there, not `@playwright/test`, or a full run fails on sign-in.
- Playwright's `webServer` (`reuseExistingServer: true`) happily reuses whatever is already listening on 3100 and serves stale code with no warning: keep dev servers off 3100–3102 (they belong on 3000).
- A Go test that reads `DATABASE_URL` gets its package's own copy of a seeded database only through `make test` /
  `make test-all` (`go test -exec bin/testdb`). A bare `go test` points it at `suite_db`, your dev data.
- No process-wide state for anything a request reads: the battle tests run several servers in one process (the account
  check was a global and signed other shops' cashiers out; `JWTAuthWith` now takes the server's own).
- `gremlins` copies the whole repo per run: `make mutate` points its temp at `~/.cache/karots-gremlins` (it filled /tmp once).
  Mutants compile into their own Go cache (`~/.cache/karots-go-build-mutants`; the shared one once reached 42 GB):
  `make mutate-clean` after mutation work.
- Test databases left on the server on purpose: `test_tpl` (rebuilt each `make test`) and `ledger_tpl_<hash>` (per set of migrations).
- A CSS `background` shorthand silently drops the **whole declaration** if a colour lands on a non-final layer — which happens the moment a palette's `--bg-art` becomes a 2+ layer gradient (Night does; Studio's `none` doesn't). Set `background-color` / `background-image` / `background-attachment` as longhand instead of folding a token into the shorthand.
- **File mode never uses a plain `C` locale:** pg_trgm then treats every Sinhala / Tamil letter as punctuation and search finds nothing. Never let embedded-postgres see a data folder it can't use either — it **wipes and re-inits** one whose `PG_VERSION` doesn't match (`filedb.checkDataDir` refuses first).
- **Windows file mode carries the VC++ runtime** (`internal/filedb/vcrt/`: msvcp140, vcruntime140, vcruntime140_1 — zonky's PostgreSQL needs them and a fresh Windows lacks them → initdb `0xc0000135`). They are written to `data\vcrt\` and put first on PATH. Keep them; update them only from a Microsoft vc_redist x64 copy and record the new SHA-256 in `embed_windows.go`.
