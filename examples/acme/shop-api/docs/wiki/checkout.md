---
type: Domain
description: Carts, cart totals and place_order, reached from the HTTP routes and the command line.
tags: [orders, cart, http]
---

# checkout

## What it does

Turns what a customer wants into a paid order. A cart is a set of SKUs and quantities held in memory per customer; pricing comes from [`shop/catalog.py`](../../shop/catalog.py) and availability from [`data/stock.csv`](../../data/stock.csv). `place_order` prices the cart, writes the order and its lines, charges the card, records the payment, and marks the order paid.

Totals are integer cents everywhere. `GET /cart` returns `total` in cents and the storefront divides by 100 to display it.

## How it works

```mermaid
flowchart TD
    GET["GET /cart"] --> ITEMS["cart_items"]
    ITEMS --> TOTAL["cart_total"]
    POST["POST /checkout"] --> ITEMS
    CLI["main in shop/cli.py"] --> ADD["add_to_cart"]
    ADD --> STOCK["check_available"]
    CLI --> PLACE["place_order"]
    POST --> PLACE
    PLACE --> TOTAL
    PLACE --> ORDER["insert_order + insert_item"]
    PLACE --> CHARGE["charge_card"]
    CHARGE --> PAID["insert_payment, status = paid"]
```

`place_order` inserts the order before it charges the card, so a declined card raises `PaymentDeclined` after the order row exists in `pending` status. The cart is cleared only after the payment is recorded.

## Where it lives

| Path | Responsibility |
|------|----------------|
| [`shop/orders.py`](../../shop/orders.py) | `add_to_cart`, `cart_items`, `cart_total`, `place_order`, and the in-memory `CARTS` store |
| [`shop/app.py`](../../shop/app.py) | Flask routes `GET /cart`, `POST /checkout`, `POST /refunds`; the only file that imports Flask |
| [`shop/cli.py`](../../shop/cli.py) | `main`, which places one order from the terminal |
| [`shop/catalog.py`](../../shop/catalog.py) | Unit prices in cents, keyed by SKU |
| [`shop/stock.py`](../../shop/stock.py) | Reads [`data/stock.csv`](../../data/stock.csv); raises `OutOfStock` |
| [`tests/test_orders.py`](../../tests/test_orders.py) | Totals, `place_order`, and a declined card |

## Constraints

- **Cents only.** A float price or total breaks the equality checks in `refund_order` and the storefront's `total / 100`.
- **[`shop/app.py`](../../shop/app.py) is the only Flask import.** The tests import `shop.orders` and `shop.db`, never `shop.app`, so they need nothing installed.
- **Carts are in memory.** A restart empties them; there is no cart table.
- **No discounts.** `cart_total` is the plain sum of `qty * unit_cents`; nothing adjusts it.

## Coupling

**payments.** `place_order` is one of the two callers of `charge_card`; see [payments](payments.md). Changing the receipt that `charge_card` returns changes what `place_order` stores as `provider_ref`.

**data-model.** `place_order` writes `orders`, `order_items` and `payments` through [`shop/db.py`](../../shop/db.py); see [data-model](data-model.md).

**shop-web.** The storefront's `src/api.ts` calls `GET /cart` and `POST /checkout`. A change to either response shape changes that repo too.
