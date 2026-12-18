import { signal } from "nsgo";

// The sidebar's current screen. App and the Tables screen share it so a table
// can open straight in the POS.
export const routeSignal = signal("pos");

// A table the Tables screen asked the POS to open, with its active order.
export const posOpenTable = signal<any>(null);

export function openTableInPOS(table: any, order?: any) {
  posOpenTable.set({ table, order: order || table?.activeOrder || null });
  routeSignal.set("pos");
}

export function clearPOSOpen() {
  posOpenTable.set(null);
}
