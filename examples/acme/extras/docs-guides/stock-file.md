---
description: How data/stock.csv feeds the stock check that runs before an order is placed.
---

`data/stock.csv` has one row per product: its SKU, name and the number in stock. `place_order` reads it before charging the card and rejects an order for more units than the file lists.
