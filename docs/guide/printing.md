# Printing

Receipts and labels print straight from the shop's server to thermal printers (80 mm or 58 mm
receipts and barcode label printers), so no print dialog pops up at the till. Invoices, POs,
GRNs, statements, Z reports and count sheets are A4 pages you print or save as PDF from the
browser.

## Receipt settings

![Printing](../images/admin/printing.jpg)

**Setup → Printing** holds everything about printing, with the receipt as it prints beside it. The shop's name,
address, phone and currency head every receipt; they stay on **Setup → Settings → Shop**.

- **Receipt:** the footer, the **thank-you line** under it (empty = each style's own "Thank you"; a pharmacy
  might write "Get well soon!"), paper width (80 or 58 mm), and a logo address. **Logo** uploads one that prints offline.
- **Ask before printing:** shows **Print / New sale** after each sale. With it off, the receipt
  prints straight away. Every slip follows this setting: sales, refunds, cash in / out, credit,
  warranty, reprints and plugin slips.
- **How a receipt prints:** as a picture in the shop's receipt style, so the shop's name in Sinhala or Tamil
  prints exactly as it looks on screen. Product lines use the product's main name. If a picture ever can't be drawn, that one slip prints as plain text, so a
  customer still gets a receipt.
- Each user can have their own receipt printer (Users page).
- **A printer plugged into a cashier PC:** see below.

## Printers we've tested

- **Xprinter XP-80T** (receipts, USB; it shows up as `POS-80`): the first ten receipt
  styles (not yet Compact), on the PC itself and from a cashier PC, on Linux; Windows 10 with the built-in **Generic / Text
  Only** driver prints its test slips.
- **Label printers:** not yet tested on a real printer (the Xprinter XP-365B is next). Other 80 mm and 58 mm ESC/POS
  receipt printers and TSPL label printers are expected to work, but we haven't tried them.

## Printers on a cashier PC

Setup puts a small print helper on every cashier PC. It tells the main PC which printers that PC
has and prints what it is sent, so a USB receipt printer can sit at the counter. On Linux, Setup
also makes a queue for each USB printer plugged in at the time; plug one in later and run
**Setup → Update** on that PC. On Windows, install the printer so it shows in Windows first.

1. In **Printing → Cashier PCs' printers**, the PC shows as **Waiting for your OK**.
2. Pick its receipt and label printers, then press **Approve**. **Test slip** checks it.

![A cashier PC waiting for approval](../images/printing/cashier-pc-printers.jpg)

From then on, slips, labels and the drawer from that PC use its printers, ahead of a person's own
printer on the Users page. A printer left on **The shop's** uses the main one. If the PC is off,
printing there fails the way any printer that is off does; the sale itself still stands.

## Receipt styles

![Receipt styles](../images/printing/receipt-styles.jpg)

A receipt uses one of eleven styles: **Classic, Bold, Minimal, Ticket, Poster, Grid,
Stamp, Elegant, Cards, Sections** and **Compact**. **Compact** is the shortest, to save paper: the logo
sits beside the shop's name, address and phone, each product is one row (name, quantity, single price,
amount) with a small line under it only for a saving, a warranty or a serial, and there's no barcode. The preview shows each kind of slip (sale, refund, cash
in / out, credit, warranty, test, and plugin slips such as repairs) at 80 and 58 mm, exactly as it
prints. The style is set for the whole shop when the suite is set up; ask your Karots technician
to change it. Under the preview, the technician can pick any printer (this PC's, a cashier PC's, or a network
printer by its address) and press **Print this** to see that slip on paper before saving a style. It
only tries that printer, so Settings stays as it is. It prints the sample only: no sale and no drawer.

**Text size** (Normal, Large or Larger) makes everything on the shop's receipts bigger, for staff or
customers who find the print small: the text, lines, logo and barcode grow together and long lines wrap
onto the next line, so nothing is cut off. The preview and **Print this** show it. Larger receipts use
more paper. On 58 mm paper, a line too long for one row puts its amount on the next row.

## Labels

![Barcode labels](../images/printing/labels.jpg)

**Setup → Barcode labels** (and the till's Labels tab) prints labels for a product, or a custom
label with any barcode and text.

- Pick the first and second text: name, price, a product field, the **shop name**, the **packed date** (the day
  it prints) or the **expiry date** (for a product that tracks expiry; when the stock holds batches with different
  dates, you pick which batch's date, the one that sells first by default).
- Set the copies. By default this is the stock you have on hand.
- Pick a sticker size: 50 × 30, 50 × 25, 40 × 30, 38 × 25, 100 × 50 or your own.
- **Sheet ↗** prints the same labels on an A4 sheet instead.

Intake can print labels as it saves new stock (their expiry is the batch just received).

### Weight labels

![A weight label](../images/printing/weight-label.jpg)

For goods you weigh and bag in the shop (rice, sugar, dhal, vegetables, meat), a product whose unit takes decimals
(kg, litre, metre) has a **Weight label** next to **Price label**. Pick the batch once (asked only when there are
several in stock; it shows each one's price, expiry and what's left), then for each bag: weigh it, type the weight,
**Print**. The weight box clears and stays ready for the next bag. A weight above what the batch has left gets a
warning (it still prints: the scale is right, the count may not be). The panel also shows the Weigh & print address.

- The sticker shows the weight with its unit (`1.250 kg`) and one other text (name, shop name, packed or expiry
  date). **Never a price**: prices change, and the till charges today's.
- Its barcode carries the item, the batch and the weight. Scanned at the till, the item goes in at that weight, from
  that batch at its price, with nothing to type (see [the till](till.md)).
- Weight labels need a sticker at least 50 mm wide. Their styles (Image mode) are **Classic, Bold weight** and
  **Minimal**.

### Weigh & print

![Weigh & print on a phone](../images/printing/weigh.jpg)

The weighing bench is often far from the PC. Open **`/weigh`** on the shop's address on a phone or tablet there
(bookmark it) and sign in with your phone number and PIN. Search or scan the item, pick the batch, then type each
bag's weight and print: the stickers come out of the shop's label printer. **Printed just now** lists the last
bags done.

Admins, managers, cashiers and sales people can use it. Signing in there never takes you off your till, and that
sign-in can only print labels: it can't sell, take money or change stock. If the PC can't be reached it says
so and nothing prints later.

![Label styles](../images/printing/label-styles.jpg)

Labels have styles too. Price labels come in **Classic, Price Tag, Inverse, QR Tag, Dual,
Ticket, Minimal** and **Shelf**, and plugins add their own label kinds (Pharmacy's dose label,
Repairs' ticket), and weight labels have theirs. **Print labels as Image / Classic** sets how labels print, and the preview has the same
printer choice and **Print this**, which prints one label.

## Drawer

The cash drawer is plugged into the receipt printer. It opens on cash events (a cash sale, a
deposit or withdrawal) and for no-sale. It stays shut for card-only sales.
