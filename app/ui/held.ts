// Held carts use FloCafe's CartItem shape (frontend/src/lib/types.ts:474-485)
// so the stored held_orders row stays valid for FloCafe's route
// (main/routes/held-orders.ts:66-102) and can be loaded back into the POS cart.

export function heldItemsFromCart(cart: any[], products: any[]): any[] {
  return cart.map((c: any) => {
    const product =
      products.find((p: any) => p.id === c.productID) || { id: c.productID, name: c.productID };
    const addons = (c.addons || []).map((a: any) => ({
      id: a.id,
      name: a.name,
      price: a.price,
      quantity: a.quantity,
    }));
    return {
      id: c.key || c.productID,
      product,
      quantity: c.quantity,
      addons,
      special_instructions: "",
      ...(c.variantID
        ? { variant: { id: c.variantID, name: c.variantName || c.variantID, price: Number(product.price || 0) } }
        : {}),
    };
  });
}

export function cartFromHeld(items: any[]): any[] {
  return (items || [])
    .map((it: any) => {
      const productID = String(it?.product?.id ?? "");
      const variantID = it?.variant?.id ? String(it.variant.id) : "";
      const addons = (it?.addons || []).map((a: any) => ({
        id: String(a.id),
        name: a.name || String(a.id),
        price: Number(a.price || 0),
        quantity: Number(a.quantity || 1),
      }));
      const addonKey = addons.map((a: any) => a.id + "x" + a.quantity).join(",");
      const key = productID + (variantID ? "|" + variantID : "") + (addonKey ? "|" + addonKey : "");
      return {
        key,
        productID,
        quantity: Number(it?.quantity || 0),
        variantID: variantID || undefined,
        variantName: it?.variant?.name || undefined,
        addons,
      };
    })
    .filter((c: any) => c.productID !== "" && c.quantity > 0);
}
