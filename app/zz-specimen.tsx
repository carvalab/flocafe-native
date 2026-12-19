// Specimen entry for app/zz-gallery-specimen.test.tsx: one kit part of
// app/ui/ in one state, on the page colour, in a window the test sizes to the
// crop plus SPECIMEN_MARGIN on each side (app/specimen.ts). The margin keeps
// the window's corner and edge outside the crop. The specimen test saves
// <os>/<scheme>/specimen-<part>-<state>.png from it.
import { host, mount, platform, setColorScheme, signal, Text, View } from "nsgo";
import { SPECIMEN_MARGIN } from "./specimen";
import { Button } from "./ui/Button";
import { Chip } from "./ui/Chip";
import { Field } from "./ui/Field";
import { ListRow } from "./ui/ListRow";
import { NumPad } from "./ui/NumPad";
import { PageHeader } from "./ui/PageHeader";
import { Sheet } from "./ui/Sheet";
import { look } from "./ui/look";

// The OS and look the app itself runs as: the test file's own platform is
// the headless host (ios), also under -target (same as zz-gallery.tsx).
host.post("env", { platform: platform.os, look: look.os });

const initial = (host.params || {}) as any;
const part = signal(String(initial.part || ""));
const state = signal(String(initial.state || "rest"));
const rev = signal(0);

host.on("spec", (data: any) => {
  if (data && typeof data === "object") {
    if (data.scheme) setColorScheme(data.scheme === "dark" ? "dark" : "light");
    part.set(String(data.part || ""));
    state.set(String(data.state || "rest"));
    rev.set(Number(data.rev || 0));
  }
});

const noop = () => {};

// Reports that the specimen control took the keyboard focus, so the
// specimen test can prove its focus shot is really focused before it saves it.
const reportFocus = () => host.post("focus", { rev: rev(), part: part(), on: true });

function Specimen(props: { name: string; state: string }) {
  const n = props.name;
  const s = props.state;
  return (
    <View testID="specimen-root" class={"relative flex-1 items-center justify-center " + look.page} style={{ padding: SPECIMEN_MARGIN }}>
      <If when={n === "button-primary"}>
        <Button variant="primary" testID="spec-control" accessibilityLabel="Specimen" disabled={s === "disabled"} onPress={noop} onFocus={reportFocus}>
          Save
        </Button>
      </If>
      <If when={n === "button-secondary"}>
        <Button variant="secondary" testID="spec-control" accessibilityLabel="Specimen" disabled={s === "disabled"} onPress={noop} onFocus={reportFocus}>
          Cancel
        </Button>
      </If>
      <If when={n === "button-plain"}>
        <Button variant="plain" testID="spec-control" accessibilityLabel="Specimen" disabled={s === "disabled"} onPress={noop} onFocus={reportFocus}>
          More
        </Button>
      </If>
      <If when={n === "chip-on"}>
        <Chip testID="spec-control" accessibilityLabel="Specimen" selected={true} disabled={s === "disabled"} onPress={noop} onFocus={reportFocus}>
          All
        </Chip>
      </If>
      <If when={n === "chip-off"}>
        <Chip testID="spec-control" accessibilityLabel="Specimen" selected={false} disabled={s === "disabled"} onPress={noop} onFocus={reportFocus}>
          All
        </Chip>
      </If>
      <If when={n === "field-empty"}>
        <Field label="Name" testID="spec-control" placeholder="Your name" value="" onChange={noop} onFocus={reportFocus} />
      </If>
      <If when={n === "field-filled"}>
        <Field label="Name" testID="spec-control" value="Ada" disabled={s === "disabled"} onChange={noop} onFocus={reportFocus} />
      </If>
      <If when={n === "row"}>
        <View class="w-full">
          <ListRow testID="spec-control" accessibilityLabel="Specimen" selected={s === "selected"} disabled={s === "disabled"} onPress={noop} onFocus={reportFocus}>
            <Text class={"text-base " + look.text.primary}>Item one</Text>
          </ListRow>
        </View>
      </If>
      <If when={n === "page-header"}>
        <View testID="spec-control">
          <PageHeader>Settings</PageHeader>
        </View>
      </If>
      <If when={n === "sheet"}>
        <View testID="spec-control" style={{ position: "absolute", top: 0, left: 0, width: "100%", height: "100%" }}>
          <Sheet open={true} onClose={noop} title="Discount" testID="spec-sheet" closeTestID="spec-sheet-close">
            <Field label="Reason" value="" onChange={noop} />
          </Sheet>
        </View>
      </If>
      <If when={n === "numpad-key"}>
        {/* One NumPad key at the top-left of the pad (the "7" key), clipped by
            its own box; the window is the crop. */}
        <View class="overflow-hidden" style={{ width: 96, height: 80 }}>
          <View class="absolute" style={{ left: 0, top: 0, width: 340 }}>
            <NumPad onKey={noop} quick={[]} exactLabel="Exact" exactAmount="₹500.00" />
          </View>
        </View>
      </If>
      {/* A tiny pointer target away from the part, so the test clears hover. */}
      <View testID="spec-pad" class="absolute" style={{ right: 0, bottom: 0, width: 1, height: 1 }} />
    </View>
  );
}

function SpecimenApp() {
  const key = () => part() + "|" + state() + "|" + rev();
  return (
    <Each of={[key()]} key={(k: string) => k}>
      {(k: any) => <Specimen name={part()} state={state()} />}
    </Each>
  );
}

mount(SpecimenApp);
