// The only file that talks to shop-api. Amounts are integer cents.

const API = "http://localhost:5000";

export interface CartItem {
  sku: string;
  qty: number;
  unit_cents: number;
}

export interface Cart {
  items: CartItem[];
  total: number;
}

export async function getCart(customerId: number): Promise<Cart> {
  const res = await fetch(`${API}/cart?customer_id=${customerId}`);
  if (!res.ok) throw new Error(`GET /cart failed: ${res.status}`);
  return res.json();
}

export async function postCheckout(customerId: number, cardToken: string): Promise<number> {
  const res = await fetch(`${API}/checkout`, {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ customer_id: customerId, card_token: cardToken }),
  });
  if (!res.ok) throw new Error(`POST /checkout failed: ${res.status}`);
  const body = await res.json();
  return body.order_id;
}
