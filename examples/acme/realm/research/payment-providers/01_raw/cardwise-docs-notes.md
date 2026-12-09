---
title: Cardwise documentation notes
type: Source
description: Fees, payouts, refund terms and the Python SDK, from cardwise.example/docs, saved 15 October 2026.
tags: [cardwise, pricing, sdk]
---

# Cardwise documentation notes

Source: `cardwise.example/docs` (pricing and API reference), saved 15 October 2026.

- Card charges: 2.5% + 25 cents per successful charge.
- Platform fee: 25 dollars per month, billed even in a month with no sales.
- Payouts: every 2 business days from the first charge, no hold.
- Refunds: the percentage part of the fee (2.5%) is returned; the 25 cents is kept.
- Disputes: 20 dollars per chargeback, not refunded.
- Official SDKs for Python, JavaScript and Ruby. The Python SDK has no dependencies beyond `requests`.
- Idempotency keys are supported on charges and refunds.
- Sandbox: yes. A refund can be tested against a sandbox charge.
- A card token is created in the browser; the server never sees the card number.
