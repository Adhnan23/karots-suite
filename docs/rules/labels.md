# Labels: what a label carries

Code: `web/src/features/print/labels/` (kinds, styles, `weightCode.ts`), `web/src/features/counter/labels/` (the label
pages' choices), `web/src/features/weigh/` (Weigh & print), `internal/api/counter_labels.go` (Classic TSPL),
`internal/api/weigh.go` (the Weigh & print session).

A label holds no money and moves no stock. What it must never do is **carry a wrong code, a price that will go stale on
a weight sticker, or a date the shop didn't mean**. How a label *looks* (its styles) is look-and-feel, not a rule.
Selling a weight sticker is in [sales.md](sales.md) (SALE-54, SALE-55).

## The words the rules use

- **Price label** — the product's own barcode, two texts (name, price, fields, …).
- **Weight label / sticker** — a bag weighed in the shop: a Code 128 of 20 digits, `98` + product + batch + quantity in thousandths (6 digits each), and two
  texts, one always the weight.
- **Weigh & print** — the `/weigh` bench page, signed in on its own (`App = "weigh"`).

## The grid

Columns: **Print** (what the label carries) · **Till scan** (the PC till) · **Phone scan** (Pocket Cashier, online and
offline) · **Later sale** (the batch or product changed after printing).

| Feature | Print | Till scan | Phone scan | Later sale |
|---|---|---|---|---|
| Price label | LBL-3,4 | — a | — a | — a |
| Weight label | LBL-1,2,3,4,6,7 | SALE-54 | SALE-54 | SALE-54,55 |
| Weigh & print | LBL-5,6,7 | — b | — b | SALE-54,55 |

a — a price label carries the product's own barcode; scanning it is any barcode scan (nothing new). b — Weigh & print
only prints; its stickers are scanned like any weight label.

## Rules

- **LBL-1** A weight sticker's code is 20 digits: `98`, the product id, the batch id and the quantity in thousandths,
  6 digits each (`98001234005678001250`; batch `000000` = no batch; quantity 0.001–999.999). Encoding then decoding gives
  back the same product, batch and quantity; anything else is not a weight code (it stays a barcode or a search). It
  scans off a 50 mm sticker (145 modules at 2 dots, quiet zones included). *User, 2026-11-29: digits, not
  `KW…L…X…` — that was too wide for 50 mm.*
- **LBL-2** A weight label never shows a price; one of its two texts is always the weight with the unit (`1.250 kg`).
  *User, 2026-11-29: prices change; the till charges today's.*
- **LBL-3** Expiry on a label: offered only for a product that tracks expiry; one batch date in stock → used; several
  → the person picks the batch (default the one sold first); none → the line prints empty and the page says so first.
  On a weight label it is the chosen batch's date.
- **LBL-4** Packed date is the day the label is printed.
- **LBL-5** A Weigh & print session reaches only its routes (find products and their lots, label previews and
  printing, the till config) — any other route answers "sign in again", so a till whose browser signed in at
  /weigh asks for a sign-in instead of getting stuck; it is never a device under one person, one device (signing in there never takes the
  person off their PC till); a deactivated person can't sign in.
- **LBL-6** Only a product whose unit allows decimals, active and not a service, gets a weight label.
- **LBL-7** A weight above what the chosen batch has left (or above the stock, with no batch) is warned about on the
  page, never refused: the scale is right and the count may not be; the till sells the bag whole (SALE-54).
  *User, 2026-11-29.*
- **LBL-8** Scanning a weight sticker on the Write-off tab picks its item with the bag's weight and its batch (when
  that batch still has stock; else oldest first). It only fills the form: the person still chooses the reason and
  saves. *User, 2026-11-29.*
