---
title: Paymint sales call
type: Source
description: Notes from a phone call with Paymint sales on 17 October 2026, covering fees, the 90-day reserve, and the lack of a Python SDK.
tags: [paymint, call-notes]
---

# Paymint sales call

Source: phone call with Paymint sales, 17 October 2026, 20 minutes. Notes written during the call.

- Card charges: 2.7% + 20 cents.
- No monthly fee.
- Payouts: weekly, on Fridays, for the first 90 days while a 10% rolling reserve is held. After 90 days: every 2 business days and no reserve.
- Refunds within 30 days return the whole fee. After 30 days the fee is kept.
- Disputes: 10 dollars per chargeback, refunded if Acme wins.
- No Python SDK. REST API only; they pointed to a code sample using `requests`.
- Sandbox exists but cannot simulate a partial refund. They said it was "on the list".
- Support by phone, 9 to 5 on weekdays. Email replies take about two days.
- Asked whether the reserve is negotiable: "maybe, if volume is above 2,000 orders a month".
