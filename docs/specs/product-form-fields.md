# Fields to show + defaults on the product form (design, user-approved 2026-11-30)

**Why.** Product pictures and variants are about to land on the product form. Without a way to hide what a shop
never uses, every new field makes the form longer for every shop. Done first, before those fields arrive.

**Approaches.** (a) Per device, like Onboard's `shown_fields.dart` (browser storage, no server): rejected once defaults
came in — defaults must be shop-wide or two PCs make products differently, and two places to explain is worse.
(b) Per person (server, follows the person): more plumbing for no shop asking. **(c) Whole shop — picked (user).**
One setting, the admin sets it; a filled field always shows on edit, so hiding never loses anything from view.

**Decided (user).**
- `settings.product_form` JSONB `{ hidden: [keys], defaults: {...} }` (migration 00047). Admin changes it (a
  "Fields to show" button on the product form); a manager sees the form as set.
- Switchable: Local name, Wholesale, Tax %, Preferred supplier, Reorder level, Other barcodes, Packs, Serial +
  warranty, Not for sale, each plugin section (by its key; the slot gains a `label` and a `useFilled` hook). Later:
  picture, variants.
- Defaults: Tax %, Preferred supplier, Reorder (Auto or a level), Track serials, Warranty months, Not for sale
  (the New product form gains Not for sale). A new product starts at the defaults, shown or hidden.
- Edit: a hidden field shows when this product's value is neither empty nor the shop default. "N fields hidden"
  at the foot of the form (opens the switches for an admin).
- Always shown: name, category, unit, cost / markup / selling, barcode.

**My calls.** Defaults fill only the Suite's product form (prefill, sent as normal values): sheet import, till quick
add, intake's New item, Onboard keep their own values; the server needs no default logic, only `notForSale` on
create. Duplicate / loose version start from their source, not the defaults (a copy's filled fields show). A default
supplier that's gone is dropped quietly. A service ignores Not for sale and the stock-only defaults. Unknown keys
(a later build's) are kept on read, never an error.

**Not doing.** Per-person settings, defaults on intake or import.
