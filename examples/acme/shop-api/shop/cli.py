"""Command line entry point: place an order from the terminal."""

import argparse

from . import db
from .orders import add_to_cart, cart_items, cart_total, place_order


def main(argv=None):
    parser = argparse.ArgumentParser(prog="shop")
    parser.add_argument("sku")
    parser.add_argument("qty", type=int)
    parser.add_argument("--token", default="tok_visa")
    args = parser.parse_args(argv)

    conn = db.connect()
    customer_id = db.insert_customer(conn, "sam@acme.example", "Sam Rivera")
    add_to_cart(customer_id, args.sku, args.qty)
    items = cart_items(customer_id)
    order_id = place_order(conn, customer_id, items, args.token)
    print(f"order #{order_id} paid: {cart_total(items)} cents")
    return order_id
