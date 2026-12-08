---
title: Payment providers
type: Research
description: Which card payment provider Acme Coffee should use for shop-api, out of Northpay, Cardwise and Paymint.
tags: [payments, fees, decision]
status: done
---

# Payment providers

`shop-api` charges cards through a stub gateway (`charge_card` in `shop/payments.py`). Before the stub is replaced with a real integration, Acme needs to pick a provider.

**Question.** Which of Northpay, Cardwise and Paymint costs least at Acme's volume, pays out fast enough, and is simplest for `shop-api` to integrate?

**Decision owners.** Sam (backend) and Maria (storefront).

**Outcome.** Cardwise. See the [recommendation](03_presentation/recommendation.md).

## Stages

- [01_raw](01_raw/index.md): four saved sources
- [02_synthesis](02_synthesis/index.md): the comparison and the cost model
- [03_presentation](03_presentation/index.md): the one-page recommendation
