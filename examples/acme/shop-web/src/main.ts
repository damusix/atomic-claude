import { renderCart } from "./cart";
import { checkout } from "./checkout";

const CUSTOMER_ID = 1;

async function start(): Promise<void> {
  const cartEl = document.getElementById("cart")!;
  const statusEl = document.getElementById("status")!;
  await renderCart(CUSTOMER_ID, cartEl);
  document.getElementById("pay")!.addEventListener("click", async () => {
    await checkout(CUSTOMER_ID, "tok_visa", statusEl);
    await renderCart(CUSTOMER_ID, cartEl);
  });
}

start();
