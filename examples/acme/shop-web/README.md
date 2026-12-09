# shop-web

The Acme Coffee storefront. It shows the cart and sends the customer to checkout. It has no logic of its own for money: `shop-api` returns integer cents and `src/cart.ts` shows `total / 100`.

## Layout

```
src/
  api.ts       calls shop-api: GET /cart and POST /checkout
  cart.ts      formats and renders the cart
  checkout.ts  pays, then shows the order number or an error
  main.ts      wires the page together
```

## Build

```
npm install
npm run build
```

Point `API` in `src/api.ts` at a running `shop-api` (`http://localhost:5000` by default).
