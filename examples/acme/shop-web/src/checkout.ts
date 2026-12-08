import { postCheckout } from "./api";

export async function checkout(customerId: number, cardToken: string, el: HTMLElement): Promise<void> {
  try {
    const orderId = await postCheckout(customerId, cardToken);
    el.textContent = `Thank you! Your order number is ${orderId}.`;
  } catch {
    el.textContent = "We could not take your payment. Please try another card.";
  }
}
