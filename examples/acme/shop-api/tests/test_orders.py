import unittest

from shop import db, orders
from shop.payments import PaymentDeclined, charge_card


class PlaceOrderTest(unittest.TestCase):
    def setUp(self):
        self.conn = db.connect()
        self.customer = db.insert_customer(self.conn, "priya@example.com", "Priya Nair")
        orders.CARTS.clear()

    def test_total_is_sum_of_lines_in_cents(self):
        orders.add_to_cart(self.customer, "ETH-250", 2)
        orders.add_to_cart(self.customer, "V60-02", 1)
        self.assertEqual(orders.cart_total(orders.cart_items(self.customer)), 6100)

    def test_place_order_records_payment_and_marks_paid(self):
        orders.add_to_cart(self.customer, "COL-250", 1)
        items = orders.cart_items(self.customer)
        order_id = orders.place_order(self.conn, self.customer, items, "tok_visa")
        self.assertEqual(db.get_order(self.conn, order_id)["status"], "paid")
        self.assertEqual(db.get_payment(self.conn, order_id)["amount_cents"], 1600)

    def test_charge_card_declines_a_declined_token(self):
        with self.assertRaises(PaymentDeclined):
            charge_card("tok_declined", 500)


if __name__ == "__main__":
    unittest.main()
