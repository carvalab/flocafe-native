// Entry for TestKitNumPadKeyFocusRing (app/ui_kit_contract_test.go): one
// NumPad on the page colour, so focusing a key shows whether it draws a
// focus ring.
import { mount, View } from "nsgo";
import { NumPad } from "./ui/NumPad";
import { look } from "./ui/look";

mount(() => (
  <View class={"flex-1 p-4 " + look.page}>
    <NumPad onKey={() => {}} quick={[]} exactLabel="Exact" exactAmount="₹500.00" />
  </View>
));
