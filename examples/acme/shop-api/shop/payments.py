"""The card gateway. It is a stub until the provider decision is made."""


class PaymentDeclined(Exception):
    pass


def charge_card(card_token, amount_cents):
    """Charge the card. A negative amount credits it back (a refund)."""
    if amount_cents == 0:
        raise ValueError("amount must not be zero")
    if not card_token.startswith("tok_"):
        raise PaymentDeclined("not a card token")
    if card_token == "tok_declined":
        raise PaymentDeclined("card declined")
    kind = "ch" if amount_cents > 0 else "re"
    return {"ref": f"{kind}_{card_token[4:]}_{abs(amount_cents)}", "amount_cents": amount_cents}
