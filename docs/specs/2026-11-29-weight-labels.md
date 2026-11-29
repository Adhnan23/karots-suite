# Weight labels (Code 128 with the batch), expiry / packed date / shop name on labels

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
2. **Its barcode carries the product, the batch and the weight.** Scanning it at the till (and on Pocket Cashier,
   online or offline) adds that product from that batch, at that batch's price, with that quantity — no pop-up.
3. **New text choices on every label (Price and Weight):** Shop name, Expiry date, Packed date.
4. **Weigh & print** — a phone / tablet page for the weighing bench, which may be far from the PC (user, 2026-11-29:
   mostly a sales person bags the goods).

## Non-goals / anti-goals

- **No price on a weight label**, ever (user: prices change; the till charges today's). Price isn't offered as a text on
  this kind.
- No price-in-barcode codes, no EAN-13 scale codes, no reading a third-party label-printing scale's own layout (only
  when a shop asks). Price labels keep the product's own barcode, unchanged.
- No scale hardware connection: the weight is typed from the shop's own scale.
- Weighing a bag moves no stock; stock goes out when it's sold.
- No new label styles for Price; no change to existing Price labels except the three new text choices.
- Anti-goal: a weight scan must never stop a sale or pick the wrong product or batch. An unsellable sticker adds nothing
  and says why; a batch that's gone falls back to the normal "which price?" flow — never a guessed product.

## The code (decided)

**Code 128, digits only** (user, 2026-11-29 — an EAN-13 has no room for the batch; a batch's index would shift as
batches sell out. The first choice, `KW<product>L<batch>X<qty>`, mixed letters and digits: ~200 modules, too wide to
scan on a 50 mm sticker at 2 dots a module with its quiet zones. Changed the same day to 20 digits, which Code 128
packs two to a character: 145 modules, 330 dots, fits 50 mm):

```
98 PPPPPP BBBBBB QQQQQQ        e.g. 98001234005678001250 = product 1234, batch 5678, 1.250
```

- `98`, then the product id, the batch id and the quantity in thousandths of the product's unit, each 6 digits with
  leading zeros (product 1–999999, batch 0–999999, quantity 1–999999 = 0.001–999.999). Batch `000000` = no batch (the
  product had no stock in a batch when printed). Exactly 20 digits, nothing else.
- Weight labels need a sticker at least 50 mm wide (38 mm is too narrow for the code).
- **Read in `parseEntry`** as a new entry kind (`{ kind: 'weight', productId, batchId, qty }`), before a plain barcode.
  A product barcode never has 20 digits (GS1 codes stop at 14), so it can't clash. The till then fetches
  `/till/products/:id` and the product's lots (the same price options the till
  already holds), and adds:
  - **the label's batch still in stock and not warned** (not expired, not recalled — `lotWarned`): that batch, its price,
    the label's quantity; **no "which price?" pop-up**;
  - **the batch gone, warned, or `L0`:** the till's normal add flow with the label's quantity — the "which price?" pop-up
    shows when it would for any scan (`lotsFor`, `cart/lines.ts`; Pocket's `addFlow.ts`). A sale is never stopped.
- The product must exist, be active and not a service, and its unit must allow decimals; otherwise: "This weight sticker
  is for an item that can't be sold by weight now" — nothing added, never a guessed product.
- Quantity over the batch's remaining stock: the till's existing split onto the next lot (`cart/lines.ts` ~l.123) applies.
- Two bags of the same product and batch: follow what the till does for a repeat scan (same product + batch → one line,
  quantities add) — builder's call if separate lines read better.
- Pocket Cashier: the same till code over `phoneTillApi`; offline it answers `/till/products/:id` and the price options
  from its copy. Anything needed for the phone goes in `pocketcashier` (AGENTS hard rule).

## The weight label

- Two text lines like the Price label. **One is always Weight** (top or bottom — the user picks which); the other is any of:
  Name, a "print on label" field (ProductPlus, only when compiled in), Shop name, Expiry date, Packed date, — none —.
  Price is not offered.
- Weight is printed with the unit: `1.250 kg` (unit abbreviation).
- **Printing flow:** on the Labels page, pick a product → choose **Weight label** (only offered when its unit allows
  decimals) → **batch** (only asked when the product has more than one batch in stock; shows price, expiry and quantity
  left; default the one FEFO sells first; one batch: used without asking; none: `L0`) → type the weight → copies
  (default **1**) → **Print**. The batch stays chosen for the next bag. After printing, the weight box clears and keeps focus,
  so bagging is weigh → type → print → next. Sticker size: the same size choices as Price labels.
- **Classic mode:** the server's existing TSPL label (`internal/api/counter_labels.go`, `LabelRequest`) with the weight
  code as a CODE128 and the two texts — no new Go printing path needed beyond what the request carries.
- **Image mode:** a new kind in `web/src/features/print/labels/registry.ts`; its styles: **Classic** (required first),
  **Bold weight** (the weight large), **Minimal**. Appearance → label styles lists it by itself (it lists every kind);
  the chosen style is stored in `settings.label_styles` under `"weight"` (JSONB, no migration).
- Sample for Appearance: "Red Rice (Kekulu)", 1.250 kg.

## Weigh & print (the bench page)

- One screen, phone-first (works from 360 px up, every palette, light and dark): product search (name or scan with a
  USB / Bluetooth scanner into the box) → batch (as above) → weight (big numeric box) → copies → **Print**; the weight
  box clears and keeps focus. The second text choice and sticker size stick per device like the label pages'.
  A list of the last few stickers printed this session (product, weight, time) so the packer can see a bag was done.
- **Who:** admins, managers, cashiers and sales people (sales people may already print labels: `sales_person.go`).
- **Its own sign-in, like Karots Shelf's:** the session is marked in its JWT (`App` = `"weigh"`, as `shelfApp` is in
  `internal/api/shelf.go`) and held to a short route list — find products, their lots, print / preview labels, the
  label settings it needs. So a phone at the bench is **not a device** under one person, one device: signing in there
  never takes the person off their PC till, and it can't sell, move money or change stock. Its own address (my call:
  `/weigh`, a public sign-in page of its own like a plugin surface), so the shop can bookmark it on the bench phone.
- Prints through the PC to the shop's label printer (network or USB), in the shop's print mode (Classic / Image). PC
  unreachable → it says so; nothing is queued (a sticker that prints later is worse than none).
- **Not on Pocket Cashier:** a cashier uses Weigh & print too; no Labels page on the phone till (dropped, 2026-11-29).
- Later, separate design: the same screen in **Karots Shelf**, with Shelf's Users tick split into *Set up products* /
  *Weigh & print*. **Karots Suite Onboard is not touched** (same Flutter repo; user, 2026-11-29).

## New text choices on every label

Added to `slotOptions` (`web/src/features/counter/labels/slots.ts`) for Price and Weight labels, on both label pages and
stock intake's label printing:

- **Shop name** — the shop's name from settings.
- **Packed date** — the day the label is printed, filled in at print time (format: the shop's usual date, e.g. 29 Nov 2026,
  prefixed "Packed").
- **Expiry date** — prefixed "Exp". Offered only when the product tracks expiry (`products.has_expiry`); otherwise shown
  disabled ("Not tracked"). On a weight label it is the chosen batch's date. On a price label, when printing: the product's batches in stock (`stock_batches`, `qty_remaining > 0`) with
  distinct expiry dates → **one date**: used without asking; **more than one**: the page asks which batch (date + quantity
  left), defaulting to the soonest (FEFO); **none in stock** (or no date on any): prints nothing for that line and says so
  before printing. Intake's labels use the batch just received.

## Rules and tests (AGENTS: behaviour starts in the rule book)

- Weigh & print sessions: a rule (with the Shelf / device rules, `docs/rules/sales.md` or wherever one person, one
  device lives today) — its routes only, never a device, never takes a person off their till; refused for a deactivated
  user like any sign-in.
- `docs/rules/sales.md`: a weight sticker adds its product × quantity from its batch at that batch's price, no pop-up;
  a gone / warned / no batch → the normal flow with its quantity; an unsellable one adds nothing (SALE-54…). Also on
  Pocket (online and offline).
- Labels have no rule area yet. My call: a small `docs/rules/labels.md` (`LBL-`) for what a label *carries*: the weight
  code round-trips (encode → decode = product + batch + quantity), no price on a weight label, expiry picks the batch as above,
  packed date = print day. Look of the styles is look-and-feel (no rules).
- Tests: Go for generate-barcode range; Vitest for the code encode/decode (every edge: batch 0, quantity 0 / 1 / 999999 / over,
  wrong length or prefix, a plain number still a barcode), slot options (expiry disabled / batch choice); Playwright: print a weight label
  (Image and Classic request) from the till's Labels tab and from Weigh & print at 360 px as a sales person (who
  stays signed in on the PC till), Weigh & print refused on a sale / money route, scan its code at the till → line with that batch, quantity and price, no pop-up; a gone batch → pop-up; the phone offline.

## Docs and screenshots

`docs/guide/printing.md` (Labels: weight labels, new text choices, Weigh & print with a phone shot), `docs/guide/till.md` (scanning a weight sticker),
`docs/guide/stock.md` if intake mentions label texts; a new shot of a weight label (Appearance label styles shot retaken),
`make docs-shots`. README feature grid line if it lists label features.

## Left to the builder

Exact component split; whether the expiry batch picker is a dialog or an inline select; the Bold weight / Minimal
layouts within the theme rules and existing label kit; whether same-product weight lines merge (see above).
