---
title: "1042: Checkout times out on a slow connection"
type: Ticket
description: The storefront showed an error while the payment was still going through, so the customer paid twice.
tags: [checkout, storefront, bug]
status: closed
---

# 1042: Checkout times out on a slow connection

Reported by [Maria](../people/maria-chen.md), 12 October 2026.

## Report

"On the train, I pressed Pay and after a while the page said we could not take my payment. I pressed Pay again and my card was charged twice."

## Details

- The storefront called `POST /checkout` and gave up after 10 seconds, while `shop-api` was still waiting for the card gateway.
- The second press created a second order for the same cart.
- Affects `src/api.ts` and `src/checkout.ts` in `shop-web`.

## Outcome

Closed. The storefront now waits up to 30 seconds and disables the Pay button while the request is running. The duplicate charge was refunded by hand.
