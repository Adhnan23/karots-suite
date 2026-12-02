# Where we are (handoff between sessions)

Read this first in a fresh session, together with `AGENTS.md`. Update it at the end of every milestone and keep it
short: history lives in git (`git log -p -- docs/status.md` has every older handoff, finished plan and area-by-area
battle report). The catalogue and the Onboard / Shelf apps keep their own details in their READMEs.

## Now (2026-12-02)

**DONE 2026-12-02 — product variants / families (not released).** Spec and plan deleted (git history keeps them), rules `docs/rules/variants.md` (VAR-1–23, new area). **Built and proven:** schema (00049) and
**the database keeps every variant following its family** (00050 triggers: names, shared fields both ways, a price /
picture written on a variant = its own — never add per-writer guards); `internal/features/families`; admin API + screens
(New family with any levels and per-parent own values, edit live, Make a family with a preview, the variant's form
locked + own price / picture + Leave, Products folds a family via `DataList` `group`); till (family card + picker one
level at a time, search folds unless narrowed to ≤3, family barcode — only with `families=1` on search / barcode, so
other screens get plain variants); buying lines (quantity grid, "whole family or only this one" → `purchase_items.price_for`);
products sheet (family + options columns, round trip); backup round trip; Demo Room phone shop's silicone back cover is a
family; guide section; e2e `variants-admin.spec.ts`; battle cases + `TestBattleFamilies` (3,000 steps clean) + power cuts
with a family worker (VAR-23). Pre-existing fix on the way: warranty cover on month ends (31 May + 6 months = 30 Nov).
**After the user's hand test (2026-12-01, "everything works so far"):** a value carries its own price / wholesale / cost
(00051–52; last priced level wins, own price beats it; cost only pre-fills); values are rows (cost, price, wholesale —
wholesale follows Fields to show), empty boxes show in grey what they follow ("as Size", the parent's, the family's);
a parent's own values ADD to the shared ones and ticks leave shared ones out (00053 `family_value_skips`, VAR-2).
User hand-tested steps 1–5 (making, editing, own price, Make a family); 6–10 (till, buying, sheet, Fields to show,
360px) not reported yet. Dev `suite_db` has test families Atlas whiteboard marker (user's), Phone case and Tape (mine).
Full `make test-all` on 3b265a11: Go + check-core green; 2 Vitest + 8 Playwright failed **under load** (a typecheck ran
beside it) and all pass rerun (whole spec files — combos' till test needs the one before it). **Done 2026-12-01 later:** families fold on Stock, Batches, count sheet, Inventory, Top products, Reorder / Low stock
(+ its print) and print as one block on PO / GRN (`families.Of`, `TestVAR20_FamilyOfProducts`). Counter find (write-off, labels): a family opens
to its variants; the family barcode is found by every search that knows families (VAR-9). Pocket sells
families as the till does, online and off (its own `families` part, PKT-17). Labels print a whole family's barcode.
Onboard / Shelf make and change families too (VAR-24 opens the family routes to Shelf; Flutter repo `ef28510`,
`40921cc`: New / Edit family, folded list, locked variant page, Quick add family barcode, live test). Needs a Suite
Release for Shelf to reach them (an older Suite: the apps simply show no families).
**Mutants (2026-12-01):** families 220 → 175 caught, 36 don't build, 9 equivalent (positions, the key's
separator, a stable sort, the price-column bound, `touch`'s second statement); new `edges_db_test.go` closed 33 gaps
(limits, 500 variants, barcode conflict, reprice stock, remove-level / skips refusals, preview changes, tiles).
Family shots taken (`make docs-shots`, families test), coverage map updated from the COVER run of 1 Dec (core 81.6%,
all 83.8%, families 84.6%). Clean plain `make test-all` on eb8af522 (2 Dec, 678 s, all green): can be Released when the user says.
Onboard / Shelf families done too (Flutter repo; new APKs in its dist/, built 1 Dec 17:56). Shelf families need a Suite Release (VAR-24).
**Next:** Food stage 2 — design written (`docs/specs/food-stage2.md`, 2 Dec); two yes/no questions for the user in it, then plan + build in a fresh session, rules before code.

## Before (2026-11-30)

**DONE 2026-11-30 — Fields to show on the product form (not released).** Rules FORM-1–5 (`docs/rules/stock.md`):
the shop's admin hides optional fields (core + plugin sections by slot key; the slot gained `label` + `useFilled`) and
sets new-product defaults (tax, supplier, reorder, serials, warranty, not for sale — `ProductRequest.notForSale` on
create); `settings.product_form` (00047); a hidden field holding a non-default value shows on edit. Defaults fill
only the Suite's product form (import, quick item, intake, apps unchanged). Guide: `docs/guide/stock.md` Products.
Tests: battle `TestFORM1/2`, Vitest `formFields.test.ts`, e2e `product-form-fields.spec.ts`.
**DONE 2026-11-30 — a product's picture (not released).** Rules PIC-1–5: chosen on the product form (services /
dishes too), shrunk to 600 px into `uploads/products` (core `uploads.ScalePicture`, the Customer screen uses it now),
the product keeps the address (`products.picture_url`, 00048; nil in a save = keep, so the apps never clear it); the
box starts hidden in Fields to show; till cards show it per Appearance → Sell page layout **Pictures** (On top /
Beside the name / Off; old layouts = beside); a file that won't load falls back quietly; **picture missing** on the
Products list and form; never printed. Pocket shows the emoji / letter offline.
**DONE 2026-11-30 — local backups carry product pictures (not released).** Rules BAK-13–15, CPY-7, SET-13: each
backups folder has `pictures/` (files named by SHA-256, each once; the archive's `pictures` list, read from the
file's head for pruning); pictures saved before the backup is named; restore (Data page, Setup `-restore`) puts back
what's missing, else "picture missing"; the copy folder copies / fetches them; Setup's Uninstall keeps the
automatic backups' `pictures/`; the program finds `uploads/` beside itself for Setup's CLI. Cloud and the Data
page's Download: data only (user). Pruning skips pictures under an hour old (a backup may still be writing).
Noticed: `TestBattlePowerCutBackups` can fail with every plugin compiled in (Repairs adds its config row at start, so
a cut before the restore reads as "half") — passes core-only and alone. **Next session: (4) variants** (design talk first). User's input (2026-11-30): options can nest and aren't
always a full grid — phone cases: models × colours, usually the same colours for every model, but some models (iPhone)
have their own colour set. Design for shared values with per-parent exceptions; every leaf a real product. Decided: **2 levels at most**; the
till picks **one level at a time**; each variant is its own product named family + values ("Atlas whiteboard marker
Blue", "Phone case S22 Black"). Careful with the products sheet import / export and stock-take / count sheets (user):
each variant a row, with a family column so a sheet round-trips. Renaming the family renames every variant. A variant
needn't have a barcode (only one made by hand); when a maker prints one barcode for every variant, the shop gives
that code to the **family**, and scanning it at the till opens the picker.

**DONE 2026-11-30 — Food plugin, stage 1 (not released yet).** Rules `docs/rules/plugins/food.md` (FOOD-1–16), guide
`docs/guide/plugins/food.md`. **Simple first**: kitchen items (core **Not for sale**, SALE-57) bought with **Kitchen
buy** (Market = paid in full, or any supplier on credit; straight to the kitchen, no Sell / Expires boxes), the Food
page = spent / food sales / **food cost %** / profit + trend + the usual (4 weeks before); optional **Count what's
left** (periodic inventory, Finance's line "Kitchen costs"); dishes = name + price; **Detailed kitchen** switch = recipes
(Menu in kitchen units), the recipe check (trusted only when every dish sold has a recipe), suggestions, closing weeks,
Swap. Core on the way: blind close, delivery straight out (STK-25), plain services count up (SALE-56), not for sale
(SALE-57), StockForm `outOnArrival` / `prepare` / `payInFull`. The cost box starts empty on purpose (market prices move
daily; a stale price would be paid from the drawer). **Demo Room:** Kottu Corner, the sixth shop (`gen/plugin_food.go`).
**Proven:** full run green on 164796e6; Food's random kitchen machine (`TestBattleFood`, the first plugin machine:
20,000 steps clean, a fresh shop per run in `make battle`, which now runs `./plugins/...` too); `make mutate` on Food:
223 mutants, 195 caught, 8 equivalent, 20 not code; coverage 90.4% (core 81.7%, all 83.9%), coverage map updated.
A plugin is one per process: never build two shops in one test binary at once (a plugin test's own trap, not a shop's).
**Before a Release:** a plain `make test-all` on the latest commit (the coverage run's 3 failures were load: passed alone).
**Dev server** (`make dev`): `suite_db` = fake **Kottu Corner** (Admin 0771234567/1234, Cashier 0771111111/1111),
plugins on with `make plugins P=all` (run `make core-only` before committing). Iman's reset shop is in
`/mnt/nvme_512GB/karots/db-dumps/suite_db-before-food-20261130-1248.dump`.
**Next session(s) (user, 2026-11-30): core changes, not Food stage 2 — (1) Fields to show on the product form (done), (2) the product picture field, (3) local backups carry pictures, (4) variants (likely a session or two of their own), then Onboard and Karots Shelf in the same session if time is left, (5) then Food stage 2 on the same till picker.** **Pictures (user, decided):** the cashier menu stays as it is; the picture is a **product field** (the tile shows product picture → menu emoji → first letter), and the product form gets **Fields to show** like Onboard's (switch optional fields — picture, local name, packs, wholesale, plugin sections… — hidden fields keep their values; per device unless decided otherwise). Picture files go in `uploads/` like the others (user); **local backups include them, the cloud backup doesn't, and only new / changed pictures are added** (one picture store beside the backups, each picture once, each backup lists what it needs; rules + power-cut tests); a missing file → the till tile falls back quietly, admin shows "picture missing". Then **pictures in core** (user's idea: pictures on the till's
cashier menu tiles, read by the Customer screen, Food's dish photos, Dining's menus, Pocket); open: backups (uploads/
isn't backed up today), thumbnails, Pocket offline, sources (product page, Shelf camera, Catalogue). Then the till flow (user): tapping a dish opens a picker
like Which price? — sizes, add-ons, quick notes, custom price; only dishes with options open it, the usual size is
one tap. Open: who sets a custom price, a generic core picker or Food's, add-ons as lines or inside the dish. Also **product variants in core** (user: cloth / shoe sizes,
tape colours — each now a separate product; each variant needs its own qty): proposed as a family of real products
(stock and money rules unchanged), a create grid, one till tile → size / colour picker, a receive grid, reports rolled
up. Proposed order: product pictures → variants + the till picker → Food stage 2 on the same picker. Onboard and Karots
Shelf need the create grid and a family view too (Suite first; old endpoints unchanged, so the apps keep working). In every
list a family is one expandable row (built once in `DataList`, 360px too); a search or scan opens it at the variant. **Agreed ideas, in `docs/specs/food-dining.md`:** stage 2 in Food — sizes, add-ons, notes, custom
price on a dish line (recipe scaled by price), takeaway price, available today, dish photos, a **Dishes** view (what
sells, slow dishes; with recipes the menu-engineering matrix), and **dishes in Combos** (CMB-1 change). Dining =
tables, waiters, bill at the table, service charge, QR, **menu screens** (uploaded designs + built-in smart designs
filled from the Menu; no editor).

**The suite is feature-complete for a shop's day, battle-tested end to end, and measured on low-spec PCs.** First
shop: Iman Pharmacy Kalpitiya (`iman-pharmacy-kalpitiya`, install id FC1A79F7, support PIN `make support-pin
ID=FC1A79F7`): onboarding almost done, **no real sales yet**. Latest Release to Iman: **2026.11.30.0957** (weight labels,
Weigh & print, Setup → Printing, overdue credit, bills dated when goods came, Shop Rules 1.9; everything below that was
waiting since 2026-11-29; notes by hand; no Customer screen in Iman's build). Iman updates from Setup → Data → Updates.

**2026-11-30 hand-test round on the Customer screen (released with the above):** the screen's address + Open on the
till's Customer screen and the admin page; F11 on /second-screen; the cash given and change shown live at Pay (CSC-13);
the moving adverts in every design and the shop's card in place of missing pictures (CSC-14); **offers** — a generic
core offers hook (`plugin.OfferSource`), Combos (CMB-11) and Clearance (CLR-10) offer theirs, the screen rotates them
with the pictures and nudges a cart that's nearly a combo (CSC-15/16), a switch per source; Clock & ticker gets a
picture panel; Poster's overlaps fixed. Shop Rules 1.9: the Customer screen is in Karots Suite, Rs. 1,000 only on Core.
The website (suite.karots.lk) has the Customer screen page. **Next: the Food plugin's design** for a barotta / kottu
shop that may buy (memory `food-plugins-idea`: night review, blind counts, open bills, kitchen slips; Dining later).

**Released 2026-11-30 (was waiting since 2026-11-29):** a phone's reload past the float flagged **float short** on What came
in (RCH-12); on a phone, Pharmacy's patient name and Print & Copy's total get their own row; Returns lists a sale's
recharge lines in order (RCH-6 — was the flaky `TestRCH6_AmountBack`). **Weight labels** (LBL-1–6, SALE-54/55): a
second core label kind whose 20-digit Code 128 (`98` + product + batch + weight) the till and Pocket (offline too) sell
at that batch's price with no "Which price?"; shop name / packed / expiry as label texts; **Weigh & print** (`/weigh`,
its own sign-in, never a device); a heavy bag sells whole, found at till; Write-off reads a sticker (LBL-7, LBL-8).
**Setup → Printing** (receipt, logo, printers, labels, cashier PCs' printers + the receipt preview) is its own page;
Settings is two columns. **Karots Shelf** has a Weigh & print button that opens `/weigh` in the browser (no tick
split — user, 2026-11-29); its APK needs a new build handed out. **Overdue credit** (CUST-18/19, RPT-20): a customer's
debt is aged by the bills still unpaid in it (payments pay the oldest first — Customer dues used to read the first
credit sale ever, paid or not), and is **overdue** past the shop's days (Settings → Customers, 30; 0 = never) or the
customer's own: on Customer dues (KPI, tag, Overdue only, Oldest first, buckets by bill age), the dashboard's attention
list and the customer's page. **A bill is dated the day its goods came in** (PUR-15, `purchases.received_at`), not the
day it was ordered. **Demo Room:** a year of orders (most deliveries against a Saturday order, some short, some with no
order), open orders today, goods sent back; customer requests that get decided like a real owner's. Demo data still
empty (2026-11-29 survey, to fill when the user says): the pharmacy's controlled-drugs register, recharge float
top-ups and close-of-day device counts, documents worker payouts, sales flagged for review, catalogue-made products
and catalogue reviews, a loss recovery waiting for its bill, nobody overdue in Karots Super Store (Customer dues shot shows none). **Demo
data problems (older than today):** ~20 old lots with 1 unit left past their date (dashboard "24 expired"; the till
asks "sell it anyway?" on Anchor milk powder, so `make docs-shots`' till / send-to-cashier shots fail — till images
kept from before) and ~3 in 4 products at or under their reorder level (the till opens on low stock).

**Customer screen plugin (`customerscreen`, built 2026-11-29, CSC rules, Rs. 1,000):** a screen facing the customer —
idle (shop, clock, cashier, the admin's pictures and muted videos), selling (the till's own lines, savings, Combos
groups, total), After Pay (the shop's big / small lines, given, change). Four designs (Poster, Split, Clock & ticker,
Tiles) picked by the system user on Appearance; the shop's admin owns every colour, the lines, ticker and slideshow
(Apps → Customer screen). Live through the server (core's generic `tillWatchers` → in-memory hub → SSE); a screen is
linked to a **till PC by its address** with a 6-digit code (a kiosk's browser id changes every start), one till PC
many screens, many cashiers each on their own. Files in `uploads/` next to the program (core `internal/uploads`),
never backed up. Setup: **Customer screen on the second monitor** tick per PC (SET-12; Chrome / Edge). Not yet tried:
two real monitors (xrandr / Windows Forms placement), a portrait screen (text small), the Demo Room has no data for
it. Later (user): tablets and Karots Shelf as the screen, touch, Pocket phones, a look per till. **Next session:
`make test-all` first** (the last run failed only on the Demo Room not listing the plugin; fixed, demo tests green).

- **Iman's catalogue is ready for a fresh start** (user: reset Iman's database, then import):
  `/mnt/nvme_512GB/Downloads/Karots/iman-reset/` (`suppliers.csv`, `products.csv` 1,723, `cashier-menu.csv`,
  `README.md` with the steps), built by the catalogue repo's `shops/iman_reset.py` from an Onboard backup. After the
  reset Onboard must re-pull Iman's products.
- **The dev database (`suite_db`) is Iman's reset shop** (1,723 products, all frozen, 31 suppliers). Dumps in
  `/mnt/nvme_512GB/karots/db-dumps/`.
- **Selling terms (2026-11-24):** four plans (Core, Karots Suite, Easy Pay, Complete Shop), bugs always free, the
  service plan, one licence per PC — on suite.karots.lk and in the legal pack (Shop Rules 1.7, `LICENSE`, DRAFT for
  the lawyer). **PC:** minimum Core 2 Duo / 2 GB, recommended i3 2nd gen / 4 GB (`docs/guide/install.md`; bench
  results in `/mnt/nvme_512GB/karots/bench/results.jsonl`).

**Last full run (2026-11-29, on 73dd0880):** all green — Go, Vitest (1305), Playwright (278), check-core (621 s);
recorded for Release.

## Next — the user's call

1. **Iman's visit** (the user has the reset files in `iman-reset/`): reset the database, import suppliers, products
   and cashier menu, then **the Alternatives sheet** (`alternatives.csv`: 243 groups, 971 products; same generic,
   strength and form; imported on the dev shop 2026-11-23; the user's re-import on 2026-11-26 matched it row for row, so it's proven), then the stock-take and the first
   real sale. (Iman's 550 products with no supplier get one from their first order / delivery.)
2. Ideas, built only when the user says:
   - **Payment tracking in the Builder** (memory `payment-reminder-idea`) — needed before many Easy Pay shops; a fresh
     session with a design talk first (user, 2026-11-26).
   - Recharge through modems (memory `recharge-modems-idea`) — parked until the user has the hardware.
   - Dropped (user, 2026-11-26): a ready category tree per shop kind (each shop has its own; Iman's was tidied with AI).
3. Later: the whole-system check, Pocket Cashier at a shop.

## The family

- **Karots Suite** (this repo; pushes to GitHub `origin` and GitLab `gitlab`).
- **Karots Suite Onboard + Karots Shelf** (`~/Projects/flutter/karots_suite_onboard`, one Flutter repo, both apps on
  Android, Linux and Windows). `make` builds both APKs + both Linux apps into its `dist/`; Windows = GitHub Actions on
  push. Onboard = the user's own setup app (install ID 3EE0E57C); Shelf = shop staff's app, free, in Iman's build.
- **Karots Suite Catalogue** (`~/Projects/karots-suite-catalogue`, private; its Catalogue app + Publish online since 2026-11-24): Onboard gets it as an **update file**
  built from the user's **latest** Onboard backup (never wipe and re-import). Catalogue work paused until a shop
  needs it. Karots files in the user's Downloads: `/mnt/nvme_512GB/Downloads/Karots/`.
- **Karots Suite site** (`~/Projects/karots-suite-site`, GitHub `karots-suite-site`; the old POS site on its
  `archive/karots-pos` branch): suite.karots.lk, a Cloudflare Worker (`bunx wrangler deploy`). Guides, plugin pages
  and screenshots come from this repo (`bun run sync`; tour frames: `make tour-shots`). Prices live in its
  `src/data/pricing.ts` (the four plans; the legal pack's Shop Rules §15 says the same).
- **Web Demo Room**: demo.karots.lk, a container on the OVH VPS behind nginx-proxy-manager (`deploy/demo-room/`,
  `make demo-room-deploy` after `make demo`); still asks for the hourly code. The site offers it only when it answers.
- Karots PIN Vault is the user's own app for all their projects: never tie it to Karots Suite.
- **Karots secrets** (`~/Projects/karots-secrets`, private GitHub `karots-secrets`, 2026-11-26): every key and `.env`
  of the family and the user's other projects (`files.txt`) in one gpg-encrypted file; `./secrets.sh save` after any
  key or `.env` change, then push. The password lives only with the user (paper + PIN Vault).

## Not yet tried for real

- The XP-365B label printer (nothing printed on it yet): its roll test decides whether Classic labels stay.
- Pocket Cashier at a shop. Known small gaps left on purpose: an offline repair, on-account sales not lowering the
  balance on the phone, a return's cash not compared with the PC's, no session after an offline sign-in following a
  cut, a refused sale's note without items or total.
- A sales person's flow on a real counter; a Search only Sell page layout on a real counter.
- A cash drawer (Iman has none for now).
- Recovering a shop already down from an update cut, through Setup → Update (needs the user at the VM).

## Waiting on the user, in no hurry

- Iman's charges; the business registration number (don't sign shops before it); the lawyer meeting with
  `docs/legal/karots-suite-lawyer-review.pdf`.
- Test backups in the old `aiman-pharmacy-kalpitiya` cloud folder age out by about Dec 4 (30-day lock; the user
  deletes them in Cloudflare, not me). Keep `karots-main` / `karots-cashier` VMs off or on the isolated `bench`-style
  net: `karots-main` still holds an old install with cloud on.

## Decisions and notes to keep

**Iman's setup:** new PC (i3 4th gen, 8 GB, 120 GB SSD, 20" 1600x900) = admin + main PC, file mode, cloud backup on;
the owner's Linux laptop = cashier PC with the XP-80T (receipts) through the print helper; XP-365B (labels) on the main
PC; one wired 2D scanner. Plugins: aicatalog, alternatives, combos (the user's gift, not charged), pharmacy,
pocketcashier (the user won't mention it to him), productplus. `dist/aiman-pharmacy-kalpitiya/` is old: never install
it. Al Raj, Mum Digital and MUM Motors stay on Karots POS.

**Releases:** only when the user says. Notes are cut from feat/fix commit titles; for anything but a tiny release,
write them by hand and publish through the Builder's release API (`POST /api/shops/<key>/release` with `{"Notes"}`).
Before one: `make test-all` (Release refuses code it hasn't passed, BLD-6).

**Receipts:** pictures in the shop's style; the hidden plain text stays for a failed picture and slips with no
template. Product local names don't print; only the shop's own local name does. Check slips on the till, not only in
Appearance, and with real data. More receipt styles only when a shop asks.

**Send to cashier:** a Users choice **Sales person** (`users.sends_to_cashier`): same Sell screen, no money; the
server's allow-list is `internal/api/sales_person.go`, money routes carry `middleware.RequireHandlesMoney`. A ticket is
a held sale with `to_cashier`; unopened after 2 minutes it moves on; closing a till deals with its tickets first.
Sales people stay off Pocket Cashier for good.

**How expiry really works (the pharmacist, 2026-11-01):** the supplier's notice days are a warning, never a block;
the claim is what's left when the rep takes it; made good as the same product, money or credit, or nothing. A
different product: settle as Credited us, enter what they bring as a delivery, the credit pays that bill. Damaged on
arrival = a supplier return from that delivery's lot.

**Direction:** each shop gets its own cashier page and receipt (what customers see), not fixed themes. Idea, not
built: a practice mode (sales and printing that don't count).

**Dropped (user):** prices per customer / customer group; promo videos. **Parked:** open-price items (memory
`open-price-items`), staff commission, delivery orders, advance orders. **Future plugins, not now:** loyalty points,
gift vouchers / credit notes, several shops.

**Left on purpose (only if a shop runs into it):** a same-product Replaced it lot doesn't remember that supplier; a
bounced cheque that paid old debt moves the linked balance, not the old-debt part; a partial supplier-cheque bounce
reopens bills before the payment's advance part; RET-14 (mixed tax rates, a line's refund share) needs line tax
stored; two phone edits at the very same moment can still pair a phone with two customers (the auditor flags it).

**Power cuts (Iman has generators, no UPS):** confirmed sales survive, in-flight ones vanish whole, up in 7–9 s;
receipt numbers jump ~30 after a cut. Backups, updates and the program swap are cut-safe (battle-tested 2026-11-22).

## Working here

- **Tests:** `make test-all` (~9½ min, side by side; Go and Vitest at `nice 15`), `make battle` (~29 min). Details in
  AGENTS.md → Dev workflow and **Rules and battle tests**. Long runs: detached, logs on disk, NVMe, mutant shards in
  a memory cap (`/tmp` is RAM here — check `df -h /tmp` before and after).
- **Type-check the build the way it runs:** `cd web && bunx tsc -b`.
- **Power cuts happen here.** After one: `git fsck`, `make check-core` (a cut during a build leaves the plugin lists
  on: `make core-only`, then `git checkout -- internal/spa/dist/.gitkeep`). Stage named files, never `git add -A`
  after a build (it once committed the dist `.gitkeep` away).
- **Dev server:** `make plugins P=all && make migrate && make dev`; dev logins Admin 0771234567 / 1234, Cashier
  0771111111 / 1111, system user 0000000001 / 2273. `make core-only` before committing.
- **VMs** (`virsh -c qemu:///system`): `karots-main` (Xubuntu, snapshot `before-powercut`), `karots-cashier`, `win10`
  (SSH with this PC's key; printer passthrough: `virsh … attach-device win10
  /mnt/nvme_512GB/vmhd/win10-printer-hostdev.xml --config`). Only one VM can hold the XP-80T. Shop `windows-test` in
  `shops.json` is for Windows tests (never Released). Printer queues here: `XP80T`, `POS80` (default; `cancel -a
  POS80` before plugging an old one in), `XP365`.
- **The user tests with real sales and scans of real paper** (phone scans in `/mnt/nvme_512GB/Downloads/`,
  screenshots in `~/Pictures/Screenshots/`). Don't print on the real printer until a picture looks right.

## Done

M0–M6 core (till, counter tabs, stock, purchasing, money, reports, people) · M7 plugins (clearance, requests,
productplus, combos, alternatives, documents, barcodes + merge, lots, AI Assistant, loose versions, packs, pharmacy,
repairs, recharge) · M8a file mode · M8b Shop Builder + karots-setup · M8c self-update + Release · M8c2 backup copies
+ cloud · live users · till left open · smart reorder levels · print as image + receipt styles · palettes · labels as
pictures + label styles · M8d Demo Room · docs + screenshots + legal pack · cheques · M8e Pocket Cashier release 1 and
2 · pharmacy expiry work · Send to cashier · print helper + cashier PCs' printers · AI Assistant jobs · default unit ·
Karots Shelf · import by ref · receipt line rules + text size · stock freeze · keyboard-only Sell page · Sell page
layouts · Alternatives sheet · cashier menu sheet (MENU rules) · products sheet preview (IMP rules) · **battle tests: 7 core
areas, every plugin, installing and running a shop (2026-11-18 → 22)** · Release needs a green test-all (BLD-6) ·
low-spec bench + RPT-38 year reports 35 s → 1 s · the new terms, four plans, system requirements, site redesign
(2026-11-24) · **Supplier by field** (Product Plus: one Brand / Company field gives products with no supplier of their
own a supplier, until their first order or delivery; core hook `plugin.RuleSupplier`, SUP-11/12, PPF-10…13; test-all
green on 0e56c4a, 2026-11-24) · **online catalogue** (2026-11-25: the Catalogue app + Publish to R2, the
Catalogue plugin `plugins/catalogue` CTL rules, Shelf's From catalogue, Onboard ☁ / ⇄ sync, the site's Catalogue page;
all hand-tested; catalogue **version 3** online 2026-11-26 with 8 of Iman's generics fixed) · terms defaults confirmed
(2026-11-24) · Pocket's port read after `.env` (PKT-16, 2026-11-26; in the next release) · the site review's guide one-liners (live 2026-11-26) · the sales list and its totals 3–14× faster (RPT-38, 2026-11-26: a page 0.51 → 0.04 s, Sales (year) 0.98 → 0.39 s)
· a note on Hold (SALE-53, 2026-11-26) · Setup's launcher and print helper: the 84 mutation survivors read
(2026-11-26; SET-10 this PC's choices, SET-11 the print helper; 45 killed, the 39 left are the process entry points
— start / launch / worker / headless, the helper's endless loop — and timers) · the sign-in page's
"Last closed" pill (DRAW-20, 2026-11-26; the receipt card and Counter pill dropped: the page is public) · Onboard /
Shelf on Windows (2026-11-26: the catalogue secret on GitHub, Windows build green; the apps' fixed key =
`~/.config/karots/karots-apps.keystore`, this PC's old debug key, so phones update without a reinstall).

## How we work

1. **Rule first:** a change in behaviour starts in `docs/rules/` (AGENTS.md hard rule), then a failing test, then code.
2. **Plan, then execute.** A milestone gets a spec (brainstormed with the user) and one plan in `docs/plans/`; delete
   both when it's done.
3. **UI gates:** screenshots in the palette × mode combinations, reviewed yourself; stop only for product decisions.
4. **Review** the whole milestone at the end; fix what's found test-first.
5. **No Claude or AI attribution** in any commit or PR, ever. **Work on `main`, local**; the user pushes.

What the user rejects: plain or default-looking UI — every screen must look like the approved mockups.

## Design references

- `docs/design/theme.md` is the source of truth for tokens, palettes, login, the dock and the till layout; mockups in
  `docs/design/mockups/`.
- **Shell, login and palettes mockup:** https://claude.ai/artifact/MANYgogqsxC4evmSADNkia
- **Till and dashboard mockup (look only):** https://claude.ai/artifact/GkJjnypEes4GmHiHMDzFT5

## Open items

None. (The till top bar's counter name was dropped, user 2026-11-26: the suite has no counter names.)
