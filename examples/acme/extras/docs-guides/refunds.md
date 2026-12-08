---
title: Issue a refund
description: How refund_order credits the card, records the refund and builds the email the customer gets.
tags: [payments, refunds]
---

# Issue a refund

`refund_order` in `shop/refunds.py` does three things, in this order:

1. Calls `charge_card` with a negative amount, which credits the card.
2. Inserts one row into `refunds`.
3. Builds the email text with `refund_email_text`.

A refund can be for part of an order. Pass the amount in cents.
