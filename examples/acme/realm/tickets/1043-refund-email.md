---
title: "1043: Refund email shows the order total, not the amount refunded"
type: Ticket
description: A partial refund of one damaged bag produced an email that says the whole order was refunded.
tags: [refunds, email, bug]
status: open
---

# 1043: Refund email shows the order total, not the amount refunded

Reported by [Priya](../people/priya-nair.md), 21 October 2026.

## Report

"One of my bags arrived damaged and you refunded it, thank you. But the email says you refunded $60.50. My statement shows $18.50. Which is right?"

## Details

- Order 5498: 1 x Sumatra Mandheling 1 kg ($42.00) and 1 x Ethiopia Guji 250 g ($18.50). Total $60.50.
- Refunded: the Ethiopia bag, $18.50 (a partial refund).
- Expected email: "We refunded $18.50 for order #5498."
- Actual email: "We refunded $60.50 for order #5498."
- The money moved correctly; only the text is wrong. Refund policy is in [returns](../facts/returns.md).
- Suspect: `refund_email_text` in [`shop/refunds.py`](../shop-api/shop/refunds.py).

## Outcome

Open.
