import { Text, View } from "nsgo";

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
      class="w-full rounded-lg border border-red-200 bg-red-50 px-4 py-3 dark:border-red-900 dark:bg-red-950"
    >
      <Text testID={props.testID || "error-banner"} class="text-base text-red-700 dark:text-red-300">
        {props.text}
      </Text>
    </View>
  );
}
