import unittest

from shop import db, orders, refunds


class RefundOrderTest(unittest.TestCase):
    def setUp(self):
        self.conn = db.connect()
        self.customer = db.insert_customer(self.conn, "priya@example.com", "Priya Nair")
        orders.CARTS.clear()
        orders.add_to_cart(self.customer, "SUM-1K", 1)
        items = orders.cart_items(self.customer)
        self.order_id = orders.place_order(self.conn, self.customer, items, "tok_visa")

    def test_full_refund_is_recorded_and_emailed(self):
        result = refunds.refund_order(self.conn, self.order_id, 4200, "damaged bag", "tok_visa")
        self.assertEqual(db.refunded_cents(self.conn, self.order_id), 4200)
        self.assertIn("$42.00", result["email"])

    def test_refund_cannot_exceed_the_order(self):
        with self.assertRaises(refunds.RefundError):
            refunds.refund_order(self.conn, self.order_id, 4300, "too much", "tok_visa")


if __name__ == "__main__":
    unittest.main()
