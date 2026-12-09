import { Cart, getCart } from "./api";

// The API returns cents; the storefront shows dollars.
export function formatTotal(cart: Cart): string {
  return `$${(cart.total / 100).toFixed(2)}`;
}

export async function renderCart(customerId: number, el: HTMLElement): Promise<Cart> {
  const cart = await getCart(customerId);
  const rows = cart.items.map((i) => `<li>${i.qty} × ${i.sku}</li>`).join("");
  el.innerHTML = `<ul>${rows}</ul><p>Total: ${formatTotal(cart)}</p>`;
  return cart;
}
