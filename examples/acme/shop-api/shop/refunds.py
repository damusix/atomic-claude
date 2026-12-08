"""Refunds: credit the card, record the refund, tell the customer."""

from . import db
from .money import format_money
from .payments import charge_card


class RefundError(Exception):
    pass


def refund_email_text(customer, order):
    return (
        f"Hi {customer['name']},\n"
        f"We refunded {format_money(order['total_cents'])} for order #{order['id']}.\n"
        "It can take a few days to show on your statement.\n"
        "Acme Coffee"
    )


def refund_order(conn, order_id, amount_cents, reason, card_token):
    order = db.get_order(conn, order_id)
    payment = db.get_payment(conn, order_id)
    if order is None or payment is None:
        raise RefundError(f"order {order_id} was never paid")
    if amount_cents <= 0 or amount_cents > order["total_cents"] - db.refunded_cents(conn, order_id):
        raise RefundError("refund exceeds what is left on the order")
    charge_card(card_token, -amount_cents)
    refund_id = db.insert_refund(conn, payment["id"], order_id, amount_cents, reason)
    customer = db.get_customer(conn, order["customer_id"])
    return {"refund_id": refund_id, "email": refund_email_text(customer, order)}
