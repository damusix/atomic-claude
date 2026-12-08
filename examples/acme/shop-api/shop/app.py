"""HTTP routes. This is the only module that imports Flask."""

from flask import Flask, jsonify, request

from . import db, orders, refunds

app = Flask(__name__)
conn = db.connect()


@app.get("/cart")
def get_cart():
    items = orders.cart_items(int(request.args["customer_id"]))
    return jsonify({"items": items, "total": orders.cart_total(items)})


@app.post("/checkout")
def checkout():
    body = request.get_json()
    items = orders.cart_items(body["customer_id"])
    order_id = orders.place_order(conn, body["customer_id"], items, body["card_token"])
    return jsonify({"order_id": order_id}), 201


@app.post("/refunds")
def create_refund():
    body = request.get_json()
    result = refunds.refund_order(
        conn, body["order_id"], body["amount_cents"], body["reason"], body["card_token"]
    )
    return jsonify(result), 201
