# Customer screen (plugin `customerscreen`) — design

Brainstormed with the user 2026-11-29. Mockups: `.superpowers/brainstorm/43678-1795962317/content/`
(`idle-designs-v3.html`, `selling-v1.html`; not committed).

## Why

A screen facing the customer at the counter. When nobody is buying, it advertises the shop and shows who is
serving; while selling, it shows the cart, the savings and the total as the cashier rings them up; after Pay, it
thanks the customer and shows the change. Customers see it in many shops, so **no two shops should look the same**
(the "shops feel unique" direction): several designs, and the shop makes its chosen one its own.

## Goals

- **Screen saver (idle):** shop name, address, phone, logo, a live clock and date, the cashier on duty, and the
  admin's **slideshow** (their own photos / adverts **and videos**, in their order; a picture shows for its own
  seconds, a video plays **muted** to its end) and an **advert ticker** (lines of text). Videos also play in the
  advert space while selling (user, 2026-11-29).
- **Selling:** every cart line (name, qty × price, line total), its discount, **plugin lines and groups as the till
  shows them** (a Combos deal, another plugin's discount: label + "You save …"), the item just added highlighted,
  item count, the customer's name when the cashier picked one, **You save** for the whole sale, the **total**.
  Optional small advert space while selling (the shop turns it on / off).
- **After Pay:** a few seconds (default 6) of: tick, the shop's **big line** + **small line**, total, given, change
  (card / other tenders: "Paid by card" etc., no change), "You saved …" — then back to idle.
- **Four designs** (all approved by the user): **A Poster** (photo fills the screen, details strip at the bottom; ads
  in a right strip while selling), **B Split** (details + clock + "<cashier> is serving you" panel left, slideshow
  framed right; while selling the left panel holds total + savings, no ads), **C Clock & ticker** (big clock, ticker
  along the bottom; while selling a receipt-like list, ticker stays), **D Tiles** (photo / shop / clock tiles; while
  selling cart tile, total tile, ad tile). Layouts as in the mockups.
- **Who sets what (user's decision):**
  - **The system user (Karots)** picks the design on **Appearance**.
  - **The shop admin** owns everything else on the plugin's admin page: **every colour** of the screen (background,
    text, panels, total, savings, highlight, ad strip — starting from the shop's palette, "Reset to palette" undoes),
    the **screen saver big + small lines**, the **After Pay big + small lines** (e.g. "Thank you!" / "Get well soon ·
    Please check your change"), the slideshow (pictures, order, seconds each), the ticker lines, the ads-while-selling
    switch. A live preview of idle, selling and paid on the same page.
- **Text lines are free text** (Sinhala / Tamil fine); an empty line doesn't show.
- **Second monitor first:** Setup can open the customer screen full-screen on the till PC's second monitor.
- **Tablet later, same page:** the screen is a page that follows one till through the server, so a tablet (or Karots
  Shelf, later) only opens it. Nothing in this milestone is built only for the monitor.

## Later (the user wants these, in a later round — the design must not block any)

- The tablet itself, and Karots Shelf carrying the screen.
- Customers touching the screen (this round it only shows).
- Pocket Cashier phones driving a customer screen.
- A different design / colours / texts per till (this round: one per shop).

Not planned: loyalty, feedback buttons, QR payments (only if the user brings them).

## Anti-goals

- **A customer screen never slows or stops a sale.** Pushing the cart is fire-and-forget; a dead screen, a dead
  push or an unpaired till changes nothing at the counter ([[never-stop-a-sale]]).
- Core never knows this plugin (AGENTS hard rule). Any seam it needs is generic.
- Plain default-looking screens: each design must look like its mockup in every palette, light and dark.
- The cart is never stored (memory only); a server restart just shows idle until the next change.

## Approach (user picked 2)

1. Browser-only for the monitor (window → window in the same browser), server later for tablets: quick, but the live
   link gets built twice and the monitor and tablet work differently.
2. **Through the server from day one (picked):** the till sends a small "what the customer should see" update to the
   server on every change; the server keeps the latest per till **in memory** (like Who's on now) and streams it to
   the screens following that till. A few milliseconds on the shop's network; the tablet later is the same page.

## How (decided)

- **Generic core seam (React):** a new slot, e.g. `tillWatchers`, that core calls with a **till view** whenever it
  changes: the lines as the till shows them (incl. groups, discounts, plugin hint labels the till prints), the totals
  core already computes (`cart/totals.ts`) incl. the sale discount and the savings, the customer's name, the cashier,
  and a **paid** event after a sale commits (total, tenders, given, change). Core computes; the plugin only forwards.
  Named and shaped generically (any plugin may watch the till), never "customer screen".
- **Plugin Go half:** routes to receive a till's view (cashier side, the signed-in till device), an SSE stream for a
  screen (one-time ticket like Pocket's `feed.go`, since EventSource can't send headers), settings + slideshow
  pictures (own tables, own migrations), and pairing.
- **Pairing a screen to a till:** the screen page shows a short code until it is linked; on the till, a menu action
  "Customer screen" takes the code and links that screen to this till device. The screen keeps its own long-lived key.
  Works the same for a second monitor and a tablet.
- **The screen page:** a plugin **surface** (`/x/customerscreen`, own sign-in like `/weigh`, never a till device),
  full-screen, no lockdown keys needed beyond the kiosk's.
- **Pictures and videos (user, 2026-11-29): files, never in the database.** A generic core **uploads folder** next
  to the binary (`uploads/<plugin key>/`); the plugin's table keeps only each file's URL (`/uploads/customerscreen/…`),
  name, kind, order and seconds. Core serves `/uploads/*` as static files (Range for video, browser caching).
  Pictures scaled down on the server (≤ 1920 px); videos MP4 / WebM as they are, played `muted autoplay playsinline`.
  Limits: **50 MB per video, 500 MB in all** (my call, on disk now — the page says how much is used).
- **The files are never backed up** (user, 2026-11-29: adverts aren't that important). Backups carry the media
  *list* (with the rest of the plugin's rows), not the files. A listed file that isn't there (a new PC, a restore, a
  deleted folder) is skipped by the screen and marked **"File missing — upload it again"** on the admin page.
- **Setup:** a "Customer screen on the second monitor" choice opens the screen page full-screen on the second display
  (the kiosk launch in `cmd/setup/browsers.go`, its own browser profile so it never swallows the till window).
- **Rule book first:** a new area file `docs/rules/customerscreen.md` (rule ids `CSC-`), its ledgercheck if anything
  is visible in data (likely only the settings / pairing rows), case tests, then code.

## Left to the builder

- Exact shape of the till view and the slot's name; debounce of pushes (keep ≤ ~150 ms feel).
- Table layout, picture size limits, idle return time default, how the clock / date are formatted.
- How each design reflows on a 4:3 or a portrait screen (must not break; 16:9 is the main case).
- The admin page's layout (built from the admin kit; works at 360px like every admin page).

## Docs and legal (done with the plugin)

README plugin table + badge, `docs/guide/plugins/customerscreen.md`, its row in the plugins README, `shots.spec.ts`
plugin list + shots of the four designs, First Schedule tick box, Shop Rules §15 price row + the "all N plugins"
row, `make agreement`. **Price (user, 2026-11-29): Rs. 1,000 one time**, not complex like the others; its own row in §15.
