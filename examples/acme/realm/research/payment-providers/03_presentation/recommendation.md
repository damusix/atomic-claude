---
title: Recommendation to use Cardwise
type: Recommendation
description: Choose Cardwise, which is about $250 a month cheaper than Northpay, pays out in two days, and has the only official Python SDK.
tags: [payments, recommendation, decision]
status: done
---

# Recommendation: use Cardwise

**Choose Cardwise.** It costs about $1,431 a month at our volume, $252 less than Northpay, and pays out within two business days.

## Why

- **Cost.** Within $4 a month of Paymint, and $252 below Northpay ([cost model](../02_synthesis/comparison.md)).
- **Cash flow.** Paymint would hold 10% of sales for 90 days and pay weekly. Cardwise pays every two business days from the first charge.
- **Fit.** `shop-api` is Python and Cardwise ships an official Python SDK. Its sandbox can test a partial refund; 71 of last quarter's 108 refunds were partial.

## What it costs to be wrong

The $25 monthly platform fee is Cardwise's only fixed cost. At 1,200 orders a month it is under 2% of fees, but it is charged even in a month with no sales. Moving provider later means changing one function, `charge_card`, so the choice is cheap to reverse.

## Next step

Replace the stub in [`charge_card`](../../../shop-api/shop/payments.py) with the Cardwise SDK, and store the refund receipt beside `provider_ref`. The payments domain is described in the [shop-api wiki](../../../shop-api/docs/wiki/payments.md).
