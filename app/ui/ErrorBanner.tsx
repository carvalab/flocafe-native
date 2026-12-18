import { Text, View } from "nsgo";
import { look } from "./look";

// One error style for every screen: the Go refusal message, never a raw code.
export function errorText(e: any): string {
  const raw = String((e && e.message) || e || "").trim();
  if (raw === "") return "Something went wrong. Try again.";
  if (/^(machine:\s*)?[a-z][a-z0-9]*(_[a-z0-9]+)+$/.test(raw) || raw.startsWith("machine:")) {
    return "That action is not allowed right now.";
  }
  return raw;
}

export function ErrorBanner(props: { text: string; testID?: string }) {
  return (
    <View
      role="alert"
      class={"w-full rounded-lg border px-4 py-3 " + look.danger.soft + " " + look.danger.border}
    >
      <Text testID={props.testID || "error-banner"} class={"text-base " + look.text.danger}>
        {props.text}
      </Text>
    </View>
  );
}
