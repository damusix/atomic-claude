"""Carts and orders. Totals are integer cents."""

from . import catalog, db, stock
from .payments import charge_card

CARTS = {}


def add_to_cart(customer_id, sku, qty):
    stock.check_available(stock.load_stock(), sku, qty)
    cart = CARTS.setdefault(customer_id, {})
    cart[sku] = cart.get(sku, 0) + qty


def cart_items(customer_id):
    cart = CARTS.get(customer_id, {})
    return [
        {"sku": sku, "qty": qty, "unit_cents": catalog.unit_cents(sku)}
        for sku, qty in cart.items()
    ]


def cart_total(items):
    return sum(item["qty"] * item["unit_cents"] for item in items)


def place_order(conn, customer_id, items, card_token):
    total = cart_total(items)
    order_id = db.insert_order(conn, customer_id, total)
    for item in items:
        db.insert_item(conn, order_id, item["sku"], item["qty"], item["unit_cents"])
    receipt = charge_card(card_token, total)
    db.insert_payment(conn, order_id, total, receipt["ref"])
    db.set_order_status(conn, order_id, "paid")
    CARTS.pop(customer_id, None)
    return order_id
