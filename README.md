<p align="center">
  <img src="docs/images/logo.jpg" alt="Karots" width="120">
</p>

<h1 align="center">Karots Suite</h1>

<p align="center">
  <b>The till, stock, purchasing, money and reports for a small Sri Lankan shop, in one program.</b><br>
  It runs on the shop's own PC, works without the internet, and a phone is enough to watch it.
</p>

<p align="center">
  <img alt="Go" src="https://img.shields.io/badge/Go-1.26-00ADD8?logo=go&logoColor=white">
  <img alt="React" src="https://img.shields.io/badge/React-19-149ECA?logo=react&logoColor=white">
  <img alt="TypeScript" src="https://img.shields.io/badge/TypeScript-strict-3178C6?logo=typescript&logoColor=white">
  <img alt="PostgreSQL" src="https://img.shields.io/badge/PostgreSQL-17-4169E1?logo=postgresql&logoColor=white">
  <img alt="Platforms" src="https://img.shields.io/badge/runs%20on-Windows%20·%20Linux-555">
  <img alt="Plugins" src="https://img.shields.io/badge/plugins-13-F28C28">
  <img alt="License" src="https://img.shields.io/badge/license-proprietary-critical">
</p>

<p align="center">
  <img src="docs/images/till/sell-light.jpg" alt="The till: products on the left, the sale on the right" width="900">
</p>

---

## What it does

| | |
|---|---|
| **Sell fast at the counter.** A sales person can prepare the bill and send it to the cashier. Scan, search or tap a product; discounts, split payments, credit, holds, returns. Every key has an F-key, each screen size gets its own layout (card size, text size, which part goes where), and the till never blocks a sale. <br><br> [Selling at the till →](docs/guide/till.md) | <img src="docs/images/till/sell-dark.jpg" width="420" alt="Till in dark mode"> |
| **Know your stock.** Batches and expiry, packs (a card of 10 sold whole or loose), stock-take, intake by scan, weight stickers for goods you bag in the shop (weighed and printed from a phone at the bench, scanned at the till with nothing to type), and reorder levels the suite learns on its own. <br><br> [Stock →](docs/guide/stock.md) | <img src="docs/images/purchasing/reorder.jpg" width="420" alt="Reorder list"> |
| **Buy from suppliers.** Purchase orders, receiving with a GRN, supplier credit and returns, and a reorder list that turns into orders. <br><br> [Purchasing →](docs/guide/purchasing.md) | <img src="docs/images/purchasing/suppliers.jpg" width="420" alt="Suppliers"> |
| **Follow every rupee.** Till sessions with counted cash, lockers (safe, bank, card machine), cheques (taken, written, cleared or bounced), expenses and a cash flow page that adds it all up. <br><br> [Money →](docs/guide/money.md) | <img src="docs/images/money/cashflow.jpg" width="420" alt="Cash flow"> |
| **See how the shop is doing.** A live dashboard and 19 reports, all on a phone too, all exportable to Excel. <br><br> [Reports →](docs/guide/reports.md) | <img src="docs/images/reports/sales.jpg" width="420" alt="Sales report"> |
| **Make it yours.** 22 colour palettes in light and dark, your own palettes, ten receipt styles and label styles. <br><br> [Appearance →](docs/guide/appearance.md) | <img src="docs/images/appearance/palette-bazaar-dark.jpg" width="420" alt="The Bazaar palette"> |

<p align="center">
  <img src="docs/images/phone/dashboard.jpg" width="200" alt="Dashboard on a phone">
  <img src="docs/images/phone/cashflow.jpg" width="200" alt="Cash flow on a phone">
  <img src="docs/images/phone/products.jpg" width="200" alt="Products on a phone">
  <img src="docs/images/phone/sales.jpg" width="200" alt="Sales on a phone"><br>
  <sub>Every admin page and report works on a 360 px phone.</sub>
</p>

## Plugins

A shop gets only the plugins it needs. Each one is compiled into that shop's program, and the
core never depends on any of them.

| Plugin | For |
|---|---|
| [Reload & Bills](docs/guide/plugins/recharge.md) | Mobile reloads, packages, bill payments and wallet cash in / out, with float and commission |
| [Pharmacy](docs/guide/plugins/pharmacy.md) | Patients, prescriptions (1-0-1), dispensing from the sale, refills, controlled-drug register |
| [Repairs](docs/guide/plugins/repairs.md) | Repair jobs from drop-off to pickup, deposits, tickets, warranty |
| [Print & Copy](docs/guide/plugins/documents.md) | Photocopy, print, laminate and bind, priced by size × type, with extras |
| [Alternatives](docs/guide/plugins/alternatives.md) | Interchangeable products and an in-stock swap at the till |
| [Clearance](docs/guide/plugins/clearance.md) | Margin-safe markdowns for slow and expiring stock |
| [AI Assistant](docs/guide/plugins/aicatalog.md) | Identify and organise every product with any free chatbot, no API key; searchable hints at the till |
| [Product Plus](docs/guide/plugins/productplus.md) | Extra product fields (brand, generic name, guarantee…) |
| [Combos](docs/guide/plugins/combos.md) | Bundles and buy-3-get-1 deals the till spots by itself |
| [Customer requests](docs/guide/plugins/requests.md) | Items customers asked for, and whom to call once they're in |
| [Customer screen](docs/guide/plugins/customerscreen.md) | A screen facing the customer: the sale, the change, the shop's own pictures and videos |
| [Food](docs/guide/plugins/food.md) | For a food shop: what went to the kitchen against what was sold, the real profit from home, recipes that learn |
| [Catalogue](docs/guide/plugins/catalogue.md) | Tens of thousands of real products on the PC: pick one and its name, unit and your fields fill in; later fixes wait for your yes |

## Apps

<img align="right" width="200" alt="Pocket Cashier on a phone" src="docs/images/plugins/pocketcashier.jpg">

| App | For |
|---|---|
| [Pocket Cashier app](docs/guide/plugins/pocketcashier.md) | A phone is a till on the shop wifi; when the PC or power is down it keeps selling from its own copy, and the PC rings those sales up later, flagging anything odd |

<br clear="right">

## How a shop gets it

```mermaid
flowchart LR
  A[Shop Builder<br/>pick plugins, PC role, database] -->|Release| B[dist/&lt;shop&gt;/<br/>karots-setup + install.conf + program]
  B -->|USB / download| C[Shop PC<br/>double-click karots-setup]
  C --> D[Running till<br/>backups · updates from Data page]
```

One shop, one build: the program is a single file with the web app inside. A shop keeps its
database in a folder next to the program on its main PC ("file mode"), with cashier PCs and phones
connecting over the shop's network, or uses a PostgreSQL server. Updates are signed and installed from **Setup → Data → Updates**.
[Install & Shop Builder →](docs/guide/install.md)

Want to see it first? The **Demo Room** is one double-click program with five ready-made shops,
each with a year of trade. [Demo Room →](docs/guide/demo-room.md)

## Guides

- **Shop owners and staff:** [Till](docs/guide/till.md) · [Stock](docs/guide/stock.md) ·
  [Purchasing](docs/guide/purchasing.md) · [Money](docs/guide/money.md) · [Reports](docs/guide/reports.md) ·
  [People & users](docs/guide/people.md) · [Printing](docs/guide/printing.md) · [Appearance](docs/guide/appearance.md) ·
  [Plugins](docs/guide/plugins/README.md)
- **Resellers and technicians:** [Install & Shop Builder](docs/guide/install.md) ·
  [Updates & backups](docs/guide/updates-backups.md) · [Demo Room](docs/guide/demo-room.md)
- **Developers:** [Architecture](docs/guide/architecture.md) · [Developer guide](docs/guide/developer.md)

All guides: [docs/guide](docs/guide/README.md).

## For developers

```bash
cp .env.example .env
make db-up          # PostgreSQL on :5433
make migrate
make dev            # Go (air) on :3000 + Vite on :5173, proxying /api
```

Open <http://localhost:5173>. Seed a starter shop with `go run ./cmd/server -seed`
(admin `0771234567` / `1234`).

```bash
make test           # Go
make test-web       # Vitest
make e2e-seed && (cd web && bunx playwright test)
make build && make verify-portable   # one static binary
```

Read [`AGENTS.md`](AGENTS.md) before changing anything: the layout, the rules (the core never knows a
plugin, money moves only through `cashflow`) and the hidden behaviours that must keep working. Then see the
[developer guide](docs/guide/developer.md).

## Licence

Karots Suite is proprietary software. © 2026 Karots Korp (Karots Dev). All rights reserved. See
[LICENSE](LICENSE) (licence and service terms) and the per-shop [Order Details](docs/legal/karots-suite-agreement.pdf);
[docs/legal](docs/legal/README.md) explains how they follow Sri Lankan law. Open-source components and their licences
are listed in [THIRD_PARTY_NOTICES.md](THIRD_PARTY_NOTICES.md).

Licensing and support: **adhnanmsa@gmail.com** · **0769626396**
