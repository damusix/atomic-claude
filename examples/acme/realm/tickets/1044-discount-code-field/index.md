---
title: "1044: No place to enter a discount code at checkout"
type: Ticket
description: A customer saw the code SPRING10 in the newsletter and found no field for it at checkout, order 5521.
tags: [checkout, discount, feature]
status: open
---

# 1044: No place to enter a discount code at checkout

Reported by [Priya](../../people/priya-nair.md), 28 October 2026.

## Report

"Your newsletter says SPRING10 takes 10% off. I went to pay and there is nowhere to type it. I paid full price in the end. Can I have the 10% back?"

## Details

- Order 5521: 2 x Ethiopia Guji 250 g and 1 x paper filters. Total $44.00, paid in full. See [order-5521.json](order-5521.json).
- What the customer saw: [screenshot.png](screenshot.png), the checkout page with no code field.
- Expected: 10% off the order, which would be $39.60.
- `shop-api` has no discount code at all: `cart_total` is the plain sum of line totals, and `place_order` charges that amount.
- The newsletter went out before the feature existed.

## Outcome

Open. The 10% ($4.40) was refunded to Priya by hand as a goodwill refund. The feature itself, a discount code at checkout, is the follow-up: see `discount-codes`.
