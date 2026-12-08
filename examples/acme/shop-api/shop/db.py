"""SQL strings and the small helpers that run them. Nothing else touches SQL."""

import sqlite3
from pathlib import Path

SCHEMA_SQL = Path(__file__).resolve().parent.parent / "db" / "schema.sql"

INSERT_CUSTOMER = "INSERT INTO customers (email, name) VALUES (?, ?)"
SELECT_CUSTOMER = "SELECT id, email, name FROM customers WHERE id = ?"
INSERT_ORDER = "INSERT INTO orders (customer_id, total_cents) VALUES (?, ?)"
SELECT_ORDER = "SELECT id, customer_id, status, total_cents FROM orders WHERE id = ?"
UPDATE_ORDER_STATUS = "UPDATE orders SET status = ? WHERE id = ?"
INSERT_ITEM = "INSERT INTO order_items (order_id, sku, qty, unit_cents) VALUES (?, ?, ?, ?)"
INSERT_PAYMENT = "INSERT INTO payments (order_id, amount_cents, provider_ref) VALUES (?, ?, ?)"
SELECT_PAYMENT = "SELECT id, order_id, amount_cents, provider_ref FROM payments WHERE order_id = ?"
INSERT_REFUND = "INSERT INTO refunds (payment_id, order_id, amount_cents, reason) VALUES (?, ?, ?, ?)"
SUM_REFUNDS = "SELECT COALESCE(SUM(amount_cents), 0) FROM refunds WHERE order_id = ?"


def connect(path=":memory:"):
    conn = sqlite3.connect(path)
    conn.row_factory = sqlite3.Row
    conn.execute("PRAGMA foreign_keys = ON")
    if path == ":memory:":
        conn.executescript(SCHEMA_SQL.read_text())
    return conn


def insert_customer(conn, email, name):
    return conn.execute(INSERT_CUSTOMER, (email, name)).lastrowid


def get_customer(conn, customer_id):
    return conn.execute(SELECT_CUSTOMER, (customer_id,)).fetchone()


def insert_order(conn, customer_id, total_cents):
    return conn.execute(INSERT_ORDER, (customer_id, total_cents)).lastrowid


def get_order(conn, order_id):
    return conn.execute(SELECT_ORDER, (order_id,)).fetchone()


def set_order_status(conn, order_id, status):
    conn.execute(UPDATE_ORDER_STATUS, (status, order_id))


def insert_item(conn, order_id, sku, qty, unit_cents):
    conn.execute(INSERT_ITEM, (order_id, sku, qty, unit_cents))


def insert_payment(conn, order_id, amount_cents, provider_ref):
    return conn.execute(INSERT_PAYMENT, (order_id, amount_cents, provider_ref)).lastrowid


def get_payment(conn, order_id):
    return conn.execute(SELECT_PAYMENT, (order_id,)).fetchone()


def insert_refund(conn, payment_id, order_id, amount_cents, reason):
    return conn.execute(INSERT_REFUND, (payment_id, order_id, amount_cents, reason)).lastrowid


def refunded_cents(conn, order_id):
    return conn.execute(SUM_REFUNDS, (order_id,)).fetchone()[0]
