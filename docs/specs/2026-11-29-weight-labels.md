# Weight labels and scale codes, expiry / packed date / shop name on labels

Status: design, agreed with the user 2026-11-29. Deleted with its plan when done.

## Why

Grocery-type shops sell loose goods (rice, sugar, dhal, vegetables, meat) bagged in the back. Today the cashier has to
find the item and type its weight at the counter. The user wants the shop to weigh each bag once, print a sticker from
the Suite, and have the till put the right item with that weight in the cart on a scan — nothing typed. Every shop kind,
not just groceries (any product whose unit allows decimals: kg, litre, metre).

While in labels: the user wants more to choose from on any label — expiry date, packed date and shop name.

## Goals

1. **A weight label** — a second core label kind next to Price (`kind: "weight"`), printed from Setup → Barcode labels
   and the till's Labels tab, in both print modes (Classic and Image).
2. **Its barcode carries the product and the weight.** Scanning it at the till (and on Pocket Cashier, online or
   offline) adds that product with that quantity. The till charges **today's price** × weight.
3. **New text choices on every label (Price and Weight):** Shop name, Expiry date, Packed date.
4. Generated barcodes never land in the weight-code range.

## Non-goals / anti-goals

- **No price on a weight label**, ever (user: prices change; the till charges today's). Price isn't offered as a text on
  this kind.
- No price-in-barcode codes, no reading a third-party label-printing scale's own layout (only when a shop asks).
- No scale hardware connection: the weight is typed from the shop's own scale.
- Weighing a bag moves no stock; stock goes out when it's sold.
- No new label styles for Price; no change to existing Price labels except the three new text choices.
- Anti-goal: a weight scan must never stop a sale or pick the wrong product. An unreadable / unknown weight code falls back
  to today's unknown-code path, never a guessed product.

## The code (decided)

EAN-13, prefix **28** or **29** (GS1 in-store range), all digits:

```
2 8 P P P P P Q Q Q Q Q C      28 + product id (00001–99999)            + quantity in thousandths (00001–99999) + check
2 9 P P P P P Q Q Q Q Q C      29 + (product id − 100000) (100000–199999) + quantity in thousandths             + check
```

- Quantity in thousandths of the product's unit: `01250` = 1.250 kg. Max 99.999.
- A product id above 199,999 can't have a weight label (the page says so). Builder's call: fine for years of any shop.
- **The till tries an exact barcode match first** (an old generated code may start 28/29); only when nothing matches and
  the code is 13 digits, starts 28/29 and its check digit is right, is it read as a weight code.
- The product must exist, be active and not a service, and its unit must allow decimals; otherwise it's an unknown code
  (today's path: "No item with barcode … — add it manually" / link it).
- Quantity added = the label's quantity, as a new line (two bags of the same rice = two lines; builder's call whether
  same-product lines merge — follow what the till does today for a scan of an item already in the cart, but never add
  weights onto a quantity that came from a different bag in a way that hides it: separate lines preferred).
- **Generate barcode** (products/service_barcode.go `randomEAN13("2")`) stops producing codes starting 28 or 29.
- **No 13-digit code starting 28/29 is saved as a product's barcode** from now on — typed on the product form, linked at
  the till (unknown-code dialog, `TillBarcodeAdd`), `AssignBarcode`, pack barcodes, the products sheet import: refused
  with "28… / 29… codes are weight-label codes". Otherwise a sticker that failed to read could be linked to another
  product and later sell as it. Real supplier barcodes never use 28/29 (GS1 in-store range). Codes already saved keep
  working and aren't flagged (my call, 2026-11-29).
- **Lots at different prices, or a warned lot:** a weight scan goes through the till's normal add flow, so the
  **"which price?" pop-up still shows** exactly as for any scan (`lotsFor`, `cart/lines.ts`; Pocket's `addFlow.ts`), with the
  label's quantity carried through (user, 2026-11-29). "Today's price" = whatever that flow picks; nothing typed.

Where it's read (my call, builder may move it): in the till's entry path (`web/src/features/till/catalog/useEntry.ts`),
after the exact `/till/products/barcode/:code` lookup returns not-found: parse the code (a pure function next to
`cart/entry.ts`, Vitest), then `/till/products/:id` and add with the quantity. Pocket Cashier's offline copy already
answers `/till/products/:id`, so the phone works offline with no plugin change beyond checking it (Pocket rule: if
anything is needed it goes in `pocketcashier`).

## The weight label

- Two text lines like the Price label. **One is always Weight** (top or bottom — the user picks which); the other is any of:
  Name, a "print on label" field (ProductPlus, only when compiled in), Shop name, Expiry date, Packed date, — none —.
  Price is not offered.
- Weight is printed with the unit: `1.250 kg` (unit abbreviation).
- **Printing flow:** on the Labels page, pick a product → choose **Weight label** (only offered when its unit allows
  decimals) → type the weight → copies (default **1**) → **Print**. After printing, the weight box clears and keeps focus,
  so bagging is weigh → type → print → next. Sticker size: the same size choices as Price labels.
- **Classic mode:** the server's existing TSPL label (`internal/api/counter_labels.go`, `LabelRequest`) with the weight
  code as an EAN13 and the two texts — no new Go printing path needed beyond what the request carries.
- **Image mode:** a new kind in `web/src/features/print/labels/registry.ts`; its styles: **Classic** (required first),
  **Bold weight** (the weight large), **Minimal**. Appearance → label styles lists it by itself (it lists every kind);
  the chosen style is stored in `settings.label_styles` under `"weight"` (JSONB, no migration).
- Sample for Appearance: "Red Rice (Kekulu)", 1.250 kg.

## New text choices on every label

Added to `slotOptions` (`web/src/features/counter/labels/slots.ts`) for Price and Weight labels, on both label pages and
stock intake's label printing:

- **Shop name** — the shop's name from settings.
- **Packed date** — the day the label is printed, filled in at print time (format: the shop's usual date, e.g. 29 Nov 2026,
  prefixed "Packed").
- **Expiry date** — prefixed "Exp". Offered only when the product tracks expiry (`products.has_expiry`); otherwise shown
  disabled ("Not tracked"). When printing: the product's batches in stock (`stock_batches`, `qty_remaining > 0`) with
  distinct expiry dates → **one date**: used without asking; **more than one**: the page asks which batch (date + quantity
  left), defaulting to the soonest (FEFO); **none in stock** (or no date on any): prints nothing for that line and says so
  before printing. Intake's labels use the batch just received.

## Rules and tests (AGENTS: behaviour starts in the rule book)

- `docs/rules/sales.md`: a weight code adds its product × quantity at today's price; exact barcode first; a code that
  isn't a valid / sellable weight code is an unknown code (SALE-54…). Also on Pocket (online and offline).
- Generated barcodes never start 28/29 (with the rule for generated codes, wherever it lives today; else `sales.md`).
- Labels have no rule area yet. My call: a small `docs/rules/labels.md` (`LBL-`) for what a label *carries*: the weight
  code round-trips (encode → decode = product + quantity), no price on a weight label, expiry picks the batch as above,
  packed date = print day. Look of the styles is look-and-feel (no rules).
- Tests: Go for generate-barcode range; Vitest for the code encode/decode (every edge: 28/29 split at 100000, 0 and 99.999
  quantity, bad check digit, 12/14 digits), slot options (expiry disabled / batch choice); Playwright: print a weight label
  (Image and Classic request), scan its code at the till → line with that quantity and today's price; the phone offline.

## Docs and screenshots

`docs/guide/printing.md` (Labels: weight labels, new text choices), `docs/guide/till.md` (scanning a weight sticker),
`docs/guide/stock.md` if intake mentions label texts; a new shot of a weight label (Appearance label styles shot retaken),
`make docs-shots`. README feature grid line if it lists label features.

## Left to the builder

Exact component split; whether the expiry batch picker is a dialog or an inline select; the Bold weight / Minimal
layouts within the theme rules and existing label kit; whether same-product weight lines merge (see above).
