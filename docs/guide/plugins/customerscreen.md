# Customer screen

A screen facing the customer at the counter: the sale as it's rung up, the change after Pay, and the shop's own
pictures and videos when nobody is buying.

![Customer screen](../../images/plugins/customerscreen.jpg)

- **Nobody buying:** the shop's name, address and phone, the time and date, who is serving, and a slideshow of
  the shop's own pictures and videos (videos play muted). With no pictures yet, the shop's logo (or initials)
  and name fill their place. The **moving adverts** run along the bottom in every design.
- **Offers:** the shop's [Combos](combos.md) deals and [Clearance](clearance.md) markdowns (whichever of them the
  shop has) take turns with the pictures — old price struck through, new price, what it saves — and run in the
  moving line on Clock & ticker. While selling, a cart holding part of a combo is told what to add and what it
  saves. Each kind can be switched off on **Apps → Customer screen → Offers**.
- **Selling:** every item with its price, what the customer saves (a Combos deal, a discount), the item just
  added marked, and the total — the till's own figures. At Pay, the money the cashier types shows as it's typed:
  **Given** and **Your change** (or **Still to pay**), so the customer can check it before the sale is done.
- **After Pay:** a thank-you line of the shop's own, the total, what was given and the change; then back to the
  slideshow.

## Four designs

Karots picks one for the shop on Appearance. The shop then makes it its own with **its colours, its lines and its
pictures**, so no two shops look alike.

| Poster | Split |
|---|---|
| ![Poster](../../images/plugins/customerscreen-poster.jpg) | ![Split](../../images/plugins/customerscreen-split.jpg) |
| **Clock & ticker** | **Tiles** |
| ![Clock & ticker](../../images/plugins/customerscreen-clock.jpg) | ![Tiles](../../images/plugins/customerscreen-tiles.jpg) |

## Setting it up

1. **A second monitor on the till PC:** in Setup (on that PC) tick **Customer screen on the second monitor**. It
   opens full-screen on the second monitor whenever the PC starts. It needs Chrome or Edge. Any other screen (or
   to open one by hand): the **Screen address** on the till's Customer screen and on Apps → Customer screen —
   **Open** gives it its own window to drag onto the customer's monitor.
2. The screen shows a **6-digit code**. On the till, tap **Customer screen** (beside Held and Deposit) and type
   it. The screen now follows that till — even after the PC restarts. Each till PC has its own screen; with
   several cashiers, each screen shows only its own till's sale and who is serving there.
3. **Apps → Customer screen** (`/admin/x/customerscreen`, admin or manager): the lines (screen saver and After
   Pay, big and small), the moving adverts, every colour, the slideshow (pictures show for their own seconds,
   videos play to their end), and which screens are linked (Unlink one to link it again).

Pictures (PNG, JPEG, WebP) and videos (MP4, WebM, 50 MB each) can fill **500 MB**. They are kept next to the
program and **are not backed up** — keep your own copies. A file that's missing (after moving to a new PC) says
"File missing — upload it again".

A dead or unplugged customer screen never stops a sale. A shop has this plugin only if it was built with it
([Install & Shop Builder](../install.md)).
