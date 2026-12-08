# shop-api

The Acme Coffee backend. It prices carts, takes orders, charges cards and issues refunds. Money is always integer cents.

## Layout

```
shop/
  app.py        Flask routes: GET /cart, POST /checkout, POST /refunds (the only file that imports Flask)
  cli.py        main(): place an order from the terminal
  orders.py     carts, cart totals, place_order
  payments.py   charge_card (a stub gateway; a negative amount credits the card)
  refunds.py    refund_order and the refund email
  db.py         every SQL string, and the helpers that run them
  catalog.py    unit prices in cents
  stock.py      quantities on hand, read from data/stock.csv
  money.py      format_money(cents)
db/schema.sql   customers, orders, order_items, payments, refunds
data/stock.csv  sku, name, qty
tests/          unittest suites, no Flask needed
```

## Run the tests

```
python3 -m unittest
```

## Run the server

```
pip install flask
FLASK_APP=shop.app flask run
```

## Call chain

```
main (shop/cli.py)            -> place_order  (shop/orders.py)  -> charge_card (shop/payments.py)
refund_order (shop/refunds.py)                                  -> charge_card (shop/payments.py)
```

Only `place_order` and `refund_order` charge a card.
