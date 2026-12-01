# Stock

Everything about what's on the shelf lives under **Inventory**: products, stock levels, batches,
stock-take, intake and conversions. Admins and managers can use it on a phone too.

## Products

![Products](../images/stock/products.jpg)

- **New product:** name (in English and in Sinhala or Tamil if you like), barcode (one or more),
  category, unit, cost, price, wholesale price and reorder level.
  Packs (a card of 10) and extra barcodes can be added while creating it, or later.
- **Picture:** choose one on the product form (a phone's browser offers the camera), when making the product
  or later; **Replace** or **Remove** it any time. It's shrunk to a small copy, shows on the till's product cards
  (Appearance decides on top, beside the name or off) and is never printed. The box starts hidden: switch
  **Picture** on in Fields to show. A product whose picture file is gone (a new PC, say) says **picture missing**
  on the Products list and its form — choose it again.
- **Fields to show** (admin, at the foot of the product form): switch off what your shop never uses
  (local name, wholesale, tax, supplier, reorder level, other barcodes, packs, serials and warranty, not for
  sale, a plugin's section) and set what a new product starts with: tax, preferred supplier, reorder level,
  serials, warranty months, not for sale. It's for the whole shop. A hidden field keeps what it has, and shows
  anyway on a product that has it filled in, so a wholesale price is never out of sight; the form says how
  many fields are hidden. Name, category, unit, prices and barcode always show.
- **Packs:** a product can sell whole or loose, such as a card of 10 tablets, a ream of 500
  sheets or a 25 kg sack. The till asks "loose or pack?" and stock is kept in the smallest unit.
  A pack holds a whole number of them.
- **Items to review:** quick items sold at the till, barcodes and pack sizes a cashier set, and anything
  else that needs a look. A barcode a cashier linked works straight away; **Looks fine** keeps it, and
  **Remove** makes the code unknown again. Removing doesn't move stock already received against it, so
  check the count on both products if the screen warns you. A cashier's new product that turns out to
  exist already can be merged with **Same as an existing one**.

  ![A barcode a cashier linked, on Items to review](../images/stock/review-barcode.jpg)

- **Sheets:** export the product list to Excel / CSV / ODS, change it and import it back. A
  price-only sheet changes prices only. To tidy the whole list (names, categories, Product Plus
  fields), tick **Include ref** before exporting: each row then carries its product's ref, and the
  import updates that same product even after a rename or with no barcode. Sales, stock and
  batches stay with it. A ref from another shop's sheet is refused.
  **Import shows what will change first:** choosing the sheet previews it (nothing changes yet) —
  how many products update, which are new, which lines are skipped and why (a barcode another product already has,
for one: that line is skipped whole and the rest still go in), and for each product
  only the fields that change, old → new (Product Plus fields too), with a search box. **Import**
  then applies exactly that, all at once: if the power goes or a line fails, nothing half-done is
  left behind. A blank cell leaves that field as it is — unless you tick **Empty cells clear the field**, which
  clears custom fields (Generic Name…), the local name and the supplier where the sheet's cell is empty (names,
  categories, units, prices and barcodes are never cleared by a sheet).
- **Merge:** two products that are really one become one, and their sales, stock and plugin
  records move with them.

**Categories → Delete empty…** lists every category with no products and no sub-categories, all ticked: untick
the ones to keep (say Plasters & Bandages, made for products you'll add later) and delete the rest in one go. A
parent left empty appears the next time.

Categories, units, the cashier menu (the groups on the till) and services & recipes (a tea made
from milk powder and sugar takes its ingredients off stock) are each a tab of their own.
One unit is the shop's **default** (marked on the Units tab; open a unit and tick Default unit to
change it): new products, quick items and services start with it.
A unit counted in **whole** pieces (not ticked for decimals) never takes part of one: counts, intake,
write-offs and conversions want whole numbers; only a recipe may use part of one (a packet of tea used by
the cup). A product can't move to a whole unit while it holds part of one, nor to a decimal unit while it
has packs — count it whole, or remove its packs, first; the same goes for changing a unit's decimals.

![Categories](../images/stock/categories.jpg)

## Families: sizes, colours, models

One item sold in many sizes, colours or models — a shoe in 40–44, tape in six colours, a phone case for
each model — is a **family**. Each **variant** is still a product of its own (its own stock, batches,
barcode, reorder level and sales), named the family + its values: *Phone case S22 Black*. Families are
optional; a product that isn't one stays as it was (medicines, say, stay separate products).

- **New family** (Products): its name, category, unit, price and the rest, then its **levels** — one to
  start, **+ Add level** for more (Model, then Colour, then Size…). Each value is a row; the blank row at the end adds
  the next one. A value can carry its **own price** (S = 120, M = 150, L = 180 for every colour); the rest sell at the
  family price, and the list under the levels shows what each variant will sell at. With **Change what … has**, one parent can
  leave shared values out (untick them: the iPhone 14 has no Red) and have extra values of its own (size S also comes
  in Green and Pink). The screen counts the variants before you save.
- **Make a family from them** (on New family): products you already have as separate items join a family.
  They keep their stock, barcodes and sales; their values are guessed from the end of their names; a
  product at another price keeps it as its own. **Check what changes** shows every rename and setting
  first; a product counted in another unit, or with other expiry / serial settings and some history, can't join.
- **Edit family**: a change to the name, category, tax, supplier, serials, warranty or picture reaches every
  variant. Changing the **family price** moves every variant on it; a variant with its **own price** keeps
  it (switch Own price on its form). A value added makes its variants, a value renamed renames them, a value
  removed takes its variants out of the family (they stay products, with their stock and history).
- A variant's own form shows its family; its shared fields are the family's. **Leave the family** makes it a
  normal product again.
- **Products** shows a family as one row; open it for its variants (a search opens it).
- **At the till** a family is one card and one search result: tapping it asks one level at a time (*Which
  model? Which colour?*), with what's left of each; a sold-out choice is greyed but still sells. Typing
  enough to narrow it down (*case s22 black*) shows the variant itself, and a variant's barcode adds it at
  once. A maker's one barcode for every variant can be the **family barcode**: scanning it asks which one.
- **Buying**: picking a family on a purchase order or delivery opens a grid — how many of each — and every
  number becomes its own line. A new selling price on a variant asks **the whole family** or **only this
  one**.
- **Products sheet**: each variant is a row with its **family** and **options** (*Model: S22 | Colour:
  Black*); importing such rows into a shop makes the family again.

![A family's levels and variants](../images/stock/family.jpg)
![Which model? at the till](../images/till/variant-pick.jpg)
![How many of each, on a purchase order](../images/purchasing/variant-grid.jpg)

## Stock levels

![Stock](../images/stock/stock.jpg)

**On hand** shows each product's stock, reorder level and value at cost. Tap a product to see its
batches or **Adjust** a count. **Movements** lists every change with who made it and why.
**Record write-off** takes damaged or expired stock out.

**Stock never goes below zero.** When the till sells more than the count shows, the cashier is asked
*Sell more than the count shows?*; if the customer is holding it, the count is corrected up first and the line says
**found at till**, so the sale goes through and on hand ends at 0. The same happens when two tills sell the last unit
at the same moment: both sales stand, and the second one corrects the count. The correction shows in **Movements**;
do a quick count of that product when you can. Write-offs and other removals are different: two at once can't both
take the last units.

## Freezing stock while a shop starts

A shop that is starting out can't close for a stock take: what's **out for sale** sells all day, so
any count of it is wrong by the time it's finished. So count only what's **in storage** (closed boxes
and sacks, sealed medicine boxes) and **freeze** the stock. A frozen product sells at the till
without asking about stock and without taking it out. Deliveries, stock-takes, conversions and
write-offs still work as usual.

![Frozen products](../images/stock/frozen.jpg)

An example. 20 boxes of 10 pencils are in storage: 200, frozen. Pencils sell all morning and stock
stays 200. A box is opened for selling: **Adjust → Put out for sale**, 10, and stock is 190. Those
10 sell without touching it. Later 3 are left out for sale and another box is opened, so 13 are out:
**Unfreeze**, "13 out for sale", and stock is 190 + 13 = 203. From then on every sale takes stock out.

- **Freeze a product** with **Freeze** on its row under **Stock → On hand**. **Stock → Frozen** lists
  what's still frozen (how far you've got), with **Freeze the shop**: every product is frozen, and new
  ones start frozen until the shop is unfrozen. **Unfreeze the shop** first shows the products still
  frozen, since their stock stays at what was counted in storage.
- **Unfreeze** asks one thing: how many are out for sale now (0 is fine). A cashier or a sales person
  can do it from the till's **Frozen** tab, or from the cart in the middle of a sale (the sale stays
  as it is).
- **Adjusting a frozen product** asks what happened. **Put out for sale** opens a box: if the box and
  the single item are two products joined by a [conversion](#products), the conversion runs;
  otherwise type how many, or pick a pack. **Damaged** goes on the damaged list. **Count changed** is
  a recount of what's in storage.
- **Opening a box into a frozen product** with the till's Convert tab, when the box itself isn't
  frozen, asks where the pieces went: **out for sale** (not counted while frozen) or **into storage**
  (added to stock). When both are frozen it doesn't ask: the pieces go out for sale. Conversions → Run
  history marks those runs "out for sale (not counted)".
- **Damage while frozen** asks **was it out for sale or in storage?** Out for sale: the item is added
  as an extra and then written off, so stock stays as counted; the loss is on the damaged list with
  its cost and comes off profit like any other loss. In storage: it comes out of stock as usual. A damaged return is always "out for sale".
- A frozen product never shows as running low. Its sales use its cost price for profit, and the stock
  value report says how many products are frozen (it counts only what's in storage). Returns of a
  frozen product don't go back into stock (they're back out for sale, uncounted).
- A product with several batches still asks **which price?** at the till, and its batches keep the
  counted quantities. The batch only sets the price; selling more than it holds is fine.

## Batches and expiry

![Batches](../images/stock/batches.jpg)

Stock received with an expiry date is kept as a batch. The till sells the oldest batch first, and
asks before selling an expired one: sell anyway, write it off, or go back. When no batch is picked
(a sale from a phone that was offline, a write-off with no batch named), good batches go first;
an expired or recalled one only when nothing else is left. A recalled batch can't be merged with
others: give it back, or undo the recall, first. The page shows what has
expired, what is close to expiry and the value of live stock.

**How early a batch warns** is up to you. Set a number of days in **Settings → Stock**, and give a
supplier its own number on their form when they need telling sooner. A batch uses the number of the
supplier who delivered it, or its product's preferred supplier if it didn't come on a delivery;
anything else uses the shop's number. Each batch shows its supplier, so you can see who to call,
and [Give back](purchasing.md#giving-a-batch-back) hands it to them.

## Stock intake

![Stock intake](../images/stock/intake.jpg)

Scan or type to receive stock without a purchase order. An existing product is restocked (how
many came, cost, selling price, expiry, which batch). An unknown barcode asks first whether it's a product you already have, since a new batch often carries a
new barcode: **Same as an existing one** adds the code to that product, or choose **It's a new product**. You
can print the labels as you save (an expiry date on them is the batch just received). A supplier who isn't listed yet can be added on the spot with **New**, and a
product with no supplier can be given one as you restock it.

## Stock-take

![Stock-take](../images/stock/stock-take.jpg)

Type what's really on the shelf. Blank rows stay as they are. Print a **count sheet** by category
or supplier to count on paper, or **import** a count from a spreadsheet. The differences are
saved as adjustments. Type the counts in **before selling again**: a count replaces stock as it is
when it's saved, so anything sold between counting and saving would be counted twice.

## Smart reorder levels

Each product's reorder level is **Auto** by default. Every night at 03:00 the suite learns it
from recent sales, how often the supplier comes, last year's same weeks and a few safety days.
It ignores one-off big bills. The Reorder page and the till's Low stock tab show the reason
behind each level. Set a number yourself to turn Auto off for that product.

See [Purchasing → Reorder](purchasing.md#reorder) for turning low stock into orders.
