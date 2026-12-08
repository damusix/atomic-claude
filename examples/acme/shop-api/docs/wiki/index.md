---
type: Index
description: Repo-local project wiki for shop-api, the Acme Coffee backend, with the domain map that routes to per-domain detail.
---

<wiki-type>repo</wiki-type>
<scan-sha>b7ad651729c6ec304b17497e7de6d9f75f072fbc</scan-sha>
<wiki-schema>1</wiki-schema>

# Project signals

## What this repo is

The Acme Coffee backend. It prices a customer's cart, turns it into an order, charges the card, and issues refunds. Every amount is an integer number of cents; only [`shop/money.py`](../../shop/money.py) turns cents into text.

A request takes one of two doors. [`shop/app.py`](../../shop/app.py) serves the HTTP routes the storefront calls. [`shop/cli.py`](../../shop/cli.py) places an order from the terminal. Both end at the same two functions that move money: `place_order` charges the card, `refund_order` credits it.

```mermaid
flowchart LR
    WEB["shop-web storefront"] -->|"GET /cart, POST /checkout, POST /refunds"| APP["shop/app.py"]
    CLI["shop/cli.py main"] --> ORD["place_order"]
    APP --> ORD
    APP --> REF["refund_order"]
    ORD --> PAY["charge_card"]
    REF --> PAY
    ORD --> DB[("db/schema.sql")]
    REF --> DB
```

There is no discount or coupon code yet.

## Domains

Domains are vertical slices by feature concern, not horizontal layers by file type. Read a domain file when a task reaches for that feature; each names its own cross-domain coupling in a `## Coupling` section and lists the full path set this table only points at.

| Domain | Start here | What it does | Detail |
|--------|-----------|--------------|--------|
| checkout | [`shop/orders.py`](../../shop/orders.py) | Carts, cart totals, and turning a cart into a paid order; the HTTP routes and the command line. | [`docs/wiki/checkout.md`](checkout.md) |
| payments | [`shop/payments.py`](../../shop/payments.py) | Charging and crediting a card, refunds, and the refund email. | [`docs/wiki/payments.md`](payments.md) |
| data-model | [`db/schema.sql`](../../db/schema.sql) | The five tables, every SQL string, and the stock file. | [`docs/wiki/data-model.md`](data-model.md) |

## Framework & runtime

- **Python 3.10 or newer**, one package, [`shop`](../../shop), declared in [`pyproject.toml`](../../pyproject.toml).
- **Flask** serves the routes, and only [`shop/app.py`](../../shop/app.py) imports it. Everything else is plain Python, so the tests run on the standard library alone.
- **SQLite** through the standard library `sqlite3` module. The schema is [`db/schema.sql`](../../db/schema.sql); the SQL strings live in [`shop/db.py`](../../shop/db.py).
- The card gateway in [`shop/payments.py`](../../shop/payments.py) is a stub. No network call leaves the process.

## Build / test / lint

| Purpose | Command | Source |
|---------|---------|--------|
| Run tests | `python3 -m unittest` | [`tests/`](../../tests) |
| Run the server | `FLASK_APP=shop.app flask run` | [`README.md`](../../README.md) |
| Place an order from the terminal | `python3 -c "from shop.cli import main; main(['ETH-250', '2'])"` | [`shop/cli.py`](../../shop/cli.py) |

There is no linter or formatter configured.

## DevOps & CI

None. The repo has no CI workflow, container file, or deploy script.
