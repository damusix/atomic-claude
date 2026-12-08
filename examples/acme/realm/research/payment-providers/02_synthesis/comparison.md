---
title: Payment provider comparison
type: Synthesis
description: Northpay, Cardwise and Paymint compared on fees, payouts, refunds and integration, with a monthly cost model at Acme's volume.
tags: [payments, comparison, fees]
status: done
---

# Payment provider comparison

Sources: [Northpay](../01_raw/northpay-pricing-page.md), [Cardwise](../01_raw/cardwise-docs-notes.md), [Paymint](../01_raw/paymint-support-call.md), [order volume](../01_raw/order-volume-q3.md).

## Terms side by side

| | Northpay | Cardwise | Paymint |
|---|---|---|---|
| Fee per charge | 2.9% + 30¢ | 2.5% + 25¢ | 2.7% + 20¢ |
| Monthly fee | none | $25 | none |
| Payout | next business day after a 2-day hold (60 days) | every 2 business days | weekly for 90 days, 10% reserve |
| Fee on refund | not returned | percentage returned, 25¢ kept | fully returned within 30 days |
| Chargeback | $15, returned if won | $20, kept | $10, returned if won |
| Python SDK | community only | official | none |
| Sandbox refund test | yes | yes | charges only |

## Monthly cost at Acme's volume

Assumptions from the [order volume](../01_raw/order-volume-q3.md): 1,200 orders a month, $38.00 average order, 3% of orders refunded (36 a month).

| | Fees on 1,200 charges | Fees returned on 36 refunds | Net per month |
|---|---|---|---|
| Northpay | $1,682.40 | $0.00 | $1,682.40 |
| Cardwise | $1,465.00 | $34.20 | $1,430.80 |
| Paymint | $1,471.20 | $44.14 | $1,427.06 |

Paymint and Cardwise differ by under $4 a month. Northpay costs about $250 more.

## Where the sources agree and conflict

- All three offer a sandbox and signed webhooks. None charges a setup fee.
- Cost: Cardwise and Paymint are within $4 a month; Northpay is the outlier.
- Cash flow: Paymint holds 10% of sales for 90 days and pays weekly, so the first quarter's money arrives late. The other two pay within two business days.
- Integration: only Cardwise has an official Python SDK. Paymint has none, and `shop-api` is Python.
- Refunds: 71 of 108 refunds last quarter were partial. Paymint's sandbox cannot simulate a partial refund, so that path could not be tested before going live.

## Open questions

- Does Cardwise's $25 platform fee change if volume doubles? The docs do not say.
- Would Paymint drop the reserve at Acme's volume? They said "maybe" above 2,000 orders a month; Acme is at 1,200.
- Do any of the three return a refund receipt that `shop-api` can store next to `payments.provider_ref`?
