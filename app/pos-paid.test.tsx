// G10 (docs/ux/audit.md): the paid screen shows a human message, not the raw
// ticket path or a byte count. The ticket-path test hook stays for the flow
// tests but its text is hidden from users and screen readers.
import { expect, open, test } from "nsgo/test";

const ownerID = "f6b9ae83-0e5e-49aa-acf9-d867be72185f";

async function signIn(app: any) {
  await app.press("id:pin-user-" + ownerID);
  for (const d of "1234") await app.press("id:pin-digit-" + d);
  await app.press("id:sign-in");
}

test("paid screen shows a human receipt message, not the ticket path or byte count", async () => {
  const app = await open("App.tsx", { width: 1366, height: 768 });
  await signIn(app);
  await app.press("id:table-1");
  await app.press("id:product-prod-demo-butter-chicken");
  await app.press("id:pay");
  await app.press("id:complete-payment");
  expect(app.shows("Paid")).toBe(true);
  expect(app.shows("Receipt saved")).toBe(true);
  expect(app.shows("text:bytes written")).toBe(false);
  expect(app.shows("text:/tmp/")).toBe(false);
  expect(app.shows("text:.bin")).toBe(false);
  // The flow tests read the ticket path through this hook.
  expect(String(app.value("id:ticket-path")).endsWith(".bin")).toBe(true);
  await app.press("id:new-order");
  await app.press("id:sign-out");
});
