import { mount, signal } from "nsgo";
import { currentRole } from "app/role";
import { RoleGate } from "./screens/Role";

// Device is the entry on first start and in the Waiter and Kitchen roles.
// The POS hub starts the existing App.tsx directly.
function Device() {
  const role = signal<string>(currentRole());
  return <RoleGate initial={role()} />;
}

mount(Device);
