import { Overlay, Text, View } from "nsgo";
import { look } from "./look";
import { Button } from "./Button";

type Props = {
  open: boolean;
  onClose: () => void;
  title: string;
  testID?: string;
  closeTestID?: string;
  children?: any;
};

// A bottom sheet over a dimmed backdrop. The panel is a named dialog; the
// close button owns the 44 px target and focus ring; Escape closes it.
// The backdrop is not pressable: a full-window pressable overlaps every
// control inside the sheet (docs/ux/layout-probe.md, G8).
export function Sheet(props: Props) {
  return (
    <If when={props.open}>
      <Overlay
        style={{ position: "absolute", top: 0, left: 0, width: "100%", height: "100%" }}
        onCancel={props.onClose}
      >
        <View style={{ position: "absolute", top: 0, left: 0, width: "100%", height: "100%" }} class={look.backdrop} />
        <View style={{ width: "100%", height: "100%", justifyContent: "flex-end" }}>
          <View
            testID={props.testID}
            role="dialog"
            accessibilityLabel={props.title}
            class={"w-full gap-3 p-4 " + look.sheet}
            style={{ maxWidth: 640, alignSelf: "center" }}
          >
            <View class="flex-row items-center justify-between gap-3">
              <Text class={"text-2xl font-semibold " + look.text.primary}>{props.title}</Text>
              <Button
                variant="plain"
                testID={props.closeTestID || (props.testID ? props.testID + "-close" : undefined)}
                accessibilityLabel={"Close " + props.title}
                onPress={props.onClose}
              >
                ×
              </Button>
            </View>
            {props.children}
          </View>
        </View>
      </Overlay>
    </If>
  );
}
