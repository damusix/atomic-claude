---
type: Domain
description: charge_card, refund_order and the refund email.
tags: [payments, refunds]
---

# payments

## What it does

Moves money. `charge_card` is the single function that talks to the card gateway, and it is called from exactly two places: `place_order` to charge, and `refund_order` to credit. A negative amount means credit, which is why a refund goes through the same function as a charge.

`refund_order` checks that the order was paid and that the refund fits inside what is left on it, credits the card, records the refund, and returns the email text for the customer.

## How it works

```mermaid
flowchart TD
    PLACE["place_order (shop/orders.py)"] -->|"+amount"| CHARGE["charge_card"]
    REFUND["refund_order"] -->|"-amount"| CHARGE
    REFUND --> CHECK{"amount fits what is left?"}
    CHECK -->|no| ERR["RefundError"]
    CHECK -->|yes| CHARGE
    CHARGE --> ROW["insert_refund"]
    ROW --> MAIL["refund_email_text"]
```

The email is built by `refund_email_text` from the customer and the order, then returned to the caller; nothing is sent from this repo.

## Where it lives

| Path | Responsibility |
|------|----------------|
| [`shop/payments.py`](../../shop/payments.py) | `charge_card`, `PaymentDeclined` |
| [`shop/refunds.py`](../../shop/refunds.py) | `refund_order`, `refund_email_text`, `RefundError` |
| [`shop/money.py`](../../shop/money.py) | `format_money`, the one place cents become text |
| [`tests/test_refunds.py`](../../tests/test_refunds.py) | A full refund and an over-refund |

## Constraints

- **`charge_card` has two callers.** `place_order` and `refund_order`. A new caller is a new way to move money and needs its own tests.
- **The gateway is a stub.** A token must start with `tok_`; `tok_declined` always declines.
- **Refunds cannot exceed the order.** The check subtracts what earlier refunds already took, using `refunded_cents` in [`shop/db.py`](../../shop/db.py).

## Coupling

**checkout.** `place_order` is the other caller of `charge_card`; see [checkout](checkout.md).

**data-model.** `refund_order` reads `orders` and `payments` and writes `refunds`; see [data-model](data-model.md).
