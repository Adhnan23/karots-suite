# Customer screen (CSC)

Code: `plugins/customerscreen` (store.go, hub.go = the live views in memory, api_live.go = the till's pushes, pairing
and the screens' stream, api_admin.go + media.go = settings, slideshow files and the design),
`web/src/plugins/customerscreen` (push.ts = the till side, screen/ = the page facing the customer, admin/ = its admin
page, DesignPicker = Appearance). Core seams: React `tillWatchers`, `appearanceSections`, `Surface.secondScreen` +
`/second-screen`; Go `internal/uploads` (the files folder next to the binary). Tables: `cs_settings` (one row),
`cs_media` (the slideshow list: a file's url, kind, order, seconds), `cs_screens` (a screen, its key and the till
device it follows).

A product-data-free plugin: it never changes a sale, a payment, stock or a balance (PLG-1). It only shows what the
till already decided.

## The words the rules use

- **Till view** — what the customer should see now: the cart's lines (name, qty, price, discount, net, group label),
  item count, the last line added, the customer's name, You save, the total, and at Pay the money given so far with
  the change (or what is still to pay). Made by core from the till's own state.
- **Phase** (on the screen, never stored): **idle** (no lines / no view) → **selling** (lines) → **paid** (after Pay,
  `paid_seconds`) → idle.
- **Screen** — a page showing one till's view (second monitor, later a tablet); **pairing code** — 6 digits a screen
  shows until a till links it.
- **Look** — the design (system user's), colours, lines, ticker, slideshow and switches (admin's).

## The grid

Columns: **Do** · **Screen** (what a following screen shows) · **Till** (core's sale, unchanged) · **Backup** ·
**Faults**.

| Feature | Do | Screen | Till | Backup | Faults |
|---|---|---|---|---|---|
| Pair a screen | CSC-1 | CSC-2 | — a | CSC-10 | CSC-1, PLG-5,6 |
| Push the view (every cart change) | CSC-3, 12 | CSC-2,3,12 | CSC-4 | CSC-5 | CSC-4 |
| Paid (after a sale) | CSC-3 | CSC-2 | CSC-4 | CSC-5 | CSC-4 |
| Sign out / lock / hold / New Sale | CSC-11 | CSC-2 | — a | — b | CSC-4 |
| Stream to a screen | CSC-9 | CSC-2 | — a | — b | CSC-9 |
| Settings (colours, lines, ticker, switches) | CSC-7 | CSC-7 | — a | CSC-10 | PLG-5 |
| Slideshow files | CSC-8 | CSC-8,10 | — a | CSC-10 | CSC-8, PLG-5 |
| Design (Appearance) | CSC-6 | CSC-6 | — a | CSC-10 | CSC-6 |
| Unlink (admin) / re-pair | CSC-9 | CSC-9 | — a | CSC-10 | PLG-5 |
| Money typed at Pay | CSC-13 | CSC-13 | CSC-4 | CSC-5 | CSC-4 |
| Ticker / no pictures | CSC-14 | CSC-14 | — a | — b | CSC-8 |
| Offers (combos, markdowns) | CSC-15 | CSC-15 | — a | CSC-10 | CSC-15 |
| Nearly a combo (nudge) | CSC-16 | CSC-16 | CSC-4 | — b | — b |

a — not touched. b — nothing stored.

## Rules

```
CSC-1  A pairing code is 6 digits, shown by a screen that follows no till, valid 10 minutes and used once;
       typing it on a till links that screen to that till PC — its address on the shop's network (the main PC's
       own till is "this PC"), the way a cashier PC's printers are found, since a kiosk's browser forgets
       itself at every start. One screen follows one till PC; a till PC may have several screens. A wrong, used
       or expired code is refused and links nothing.
       Checked by: example, ledgercheck (no two live codes alike; a linked screen names its till PC).

CSC-2  A screen shows idle while its till's view has no lines (or it has none yet), selling while it has
       lines, and paid for paid_seconds after a sale, then idle. A new line during paid shows selling at
       once (the next customer); an empty view during paid waits for paid to end.
       Checked by: example (the screen's phase machine), battle.

CSC-3  The figures a screen shows are the till's own, never worked out again on the screen: total =
       the till's sale total, You save = the lines' discounts + the bill discount (a payout line counts in
       the total, never in You save), change and given = the sale's changeGiven and paidAmount.
       Checked by: example (core's tillView against the till's totals), battle.

CSC-4  A push that fails, is slow, or meets no linked screen never delays, blocks or warns the till: the sale
       completes and nothing at the counter shows it. A till with no linked screen sends nothing.
       Checked by: example (a throwing watcher, a failing route), battle.

CSC-5  No till view is stored: it lives in the server's memory only; a restart forgets every view and the
       screens show idle until their till's next change.
       Checked by: example (no plugin column holds a line after pushes; a new hub has no views).

CSC-6  The design (poster, split, clock, tiles; split at first) is set only by the system user; anyone else
       gets 404, an unknown design 422.
       Checked by: example, refusals.

CSC-7  Colours, the idle and paid big / small lines, the ticker, the ads-while-selling switch and paid seconds
       (2–30) are set by admin or manager; an empty line isn't shown and empty ticker lines aren't kept.
       Checked by: example, refusals.

CSC-8  Slideshow files are files in uploads/customerscreen/ next to the program, never in the database:
       pictures (PNG, JPEG, WebP; scaled to 1920 px at most) and videos (MP4, WebM; 50 MB at most), 500 MB
       in all. Anything else is refused and leaves no file and no row; deleting one removes its row, then its
       file.
       Checked by: example, refusals, ledgercheck (sizes and total within limits, every url under
       /uploads/customerscreen/).

CSC-9  A screen's key reads only its own till's view and the shop's look; without a valid key (a one-time
       ticket for the stream) nothing. Unlinking (admin) or pairing it to another till cuts the old stream
       at once.
       Checked by: example.

CSC-10 Settings, the slideshow list and the screens are in the plugin's data group, so backups carry them and a
       restored shop's screens reconnect; the files themselves are never backed up. A listed file that is
       missing is skipped by the screen (the slideshow goes on) and shown on the admin page as "File missing —
       upload it again".
       Checked by: example (PLG-7; a missing file).

CSC-11 Signing out, locking, holding the sale and New Sale send an empty view: the screen goes idle.
       Checked by: example.

CSC-12 A shop has many cashiers: each till PC's screens show only that PC's sale, never another till's, and
       name the cashier who made its last change (several cashiers taking turns on one PC each show as they
       serve).
       Checked by: example, battle (two tills, two screens, both selling at once).

CSC-13 While the cashier types the money given at Pay, the screen shows it live: Given = the Pay panel's money
       so far (the payments added and the amount being typed), and Your change = the change it will give (after
       what the shop keeps), or Still to pay while Given is short — the Pay panel's own figures (CSC-3), never
       worked out on the screen. Nothing typed yet shows neither. After Pay the paid sale's figures replace them.
       Checked by: example (core's tillView against the Pay panel's figures).

CSC-14 The moving adverts run along the bottom of every design whenever the shop has written any (none = no
       strip). With no picture or video to show (none uploaded, or every one missing), the slideshow's place
       shows the shop itself — its logo or initials, name, address and phone — never an empty block.
       Checked by: example.

CSC-15 The screen shows the shop's offers from whichever plugins in the build offer them (the generic offers
       hook: Combos, Clearance; a plugin not built in adds nothing, and the screen never names one). The admin
       switches each source off or on (on at first). Offers take turns with the pictures — when nobody is buying,
       and while selling in the adverts' place (with ads while selling on). Clock & ticker shows its pictures and
       offers in a framed panel beside the clock (and beside the cart while selling), and with none of either
       shows the clock alone. A source that fails is left out; the others still show. Screens get fresh offers when the look
       changes and every few minutes.
       Checked by: example (a source switched off, a failing source, no sources).

CSC-16 While selling, a combo the cart holds part of — some of a set's products, none of them already rung as
       that combo — is shown first: what to add for one set and what that set saves (the offer's own figures).
       A cart with nothing towards a combo shows no nudge. It only shows: the till is never changed or asked.
       Checked by: example.
```
