---
type: Domain
description: The five tables, the SQL strings in shop/db.py, and the stock file.
tags: [database, schema]
---

# data-model

## What it does

Holds the shape of the data. [`db/schema.sql`](../../db/schema.sql) creates five tables; [`shop/db.py`](../../shop/db.py) is the only module that contains SQL, as named string constants with one small function around each. [`data/stock.csv`](../../data/stock.csv) is not in the database: it lists SKUs and quantities on hand.

## How it works

```mermaid
erDiagram
    customers ||--o{ orders : places
    orders ||--|{ order_items : contains
    orders ||--o| payments : "paid by"
    payments ||--o{ refunds : "refunded by"
    orders ||--o{ refunds : "refunded on"
```

`connect()` opens SQLite with foreign keys on, and loads the schema when the database is in memory. Every amount column ends in `_cents` and holds an integer.

## Where it lives

| Path | Responsibility |
|------|----------------|
| [`db/schema.sql`](../../db/schema.sql) | `customers`, `orders`, `order_items`, `payments`, `refunds` and their foreign keys |
| [`shop/db.py`](../../shop/db.py) | SQL string constants and the helper that runs each one |
| [`data/stock.csv`](../../data/stock.csv) | Columns `sku`, `name`, `qty`; read by [`shop/stock.py`](../../shop/stock.py) |

## Constraints

- **SQL stays in [`shop/db.py`](../../shop/db.py).** Callers pass values, never strings of SQL.
- **Foreign keys are enforced.** `connect()` turns `PRAGMA foreign_keys` on; an order for a missing customer fails at insert.
- **`refunds.amount_cents` is positive.** A `CHECK` rejects zero and negative rows; the direction of the money is in the table, not the sign.

## Coupling

**checkout.** `place_order` writes `orders`, `order_items` and `payments`; see [checkout](checkout.md).

**payments.** `refund_order` writes `refunds`; see [payments](payments.md).
