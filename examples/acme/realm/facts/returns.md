---
title: Returns and refunds
type: Fact
description: What can be returned, the time limits, and how refunds are paid and communicated.
tags: [returns, refunds, policy]
---

# Returns and refunds

- **Beans.** Opened bags are not returnable. A bag that arrives damaged, stale or wrong is refunded in full or replaced, the customer's choice. Photos are asked for but not required.
- **Gear.** Unopened gear can be returned within 30 days of delivery. The customer pays the return postage. Gear that arrives broken is refunded in full and postage is repaid.
- **Partial refunds.** If one item in an order is damaged, only that item's price is refunded.
- **How refunds are paid.** Always to the original card, within 5 business days. The refund email names the amount refunded and the order number.
- **Who decides.** Support can approve a refund up to $60.00. Above that, Sam approves it.
- **In the system.** A refund is made with `refund_order` in `shop-api` (see the [payments domain](../shop-api/docs/wiki/payments.md)). The refund cannot be more than what is left on the order.

Known issue: the refund email shows the wrong amount on partial refunds, see [ticket 1043](../tickets/1043-refund-email.md).
