// Native kitchen screen (Waiter/Kitchen device): the Go function calls go to
// the POS hub through the role transport.
import { getDisplay, listOrders, updateItemStatus } from "app/kitchen";
import { nextEvent, signOut, status } from "app/role";
import { listStations } from "app/stations";
import { KitchenCore } from "./KitchenCore";

export function Kitchen(props: { onSignOut?: () => void }) {
  const hub: any = {
    userName: () => status().userName || "Kitchen",
    listStations: () => listStations(""),
    display: (stationID: string) => (stationID === "" ? listOrders("") : getDisplay("", stationID)),
    updateItem: (itemID: number, status: string, expected: string) =>
      updateItemStatus("", itemID, status, expected),
    // nextEvent keeps one hub watch. A broken stream asks for the full list
    // again (reconnected), as FloCafe's KDS does after a reconnect.
    events: async (afterSeq: number) => {
      try {
        const ev: any = await nextEvent(afterSeq);
        const seq = ev && typeof ev.seq === "number" && ev.seq > 0 ? ev.seq : afterSeq;
        return { seq, reconnected: false };
      } catch {
        return { seq: afterSeq, reconnected: true };
      }
    },
    signOut: () => {
      try {
        signOut();
      } catch {}
      if (props.onSignOut) props.onSignOut();
    },
  };
  return <KitchenCore hub={hub} />;
}
