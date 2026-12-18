import { mount, signal, Text, View, Pressable } from "nsgo";
import { greet } from "app/native";

const out = signal("starting");

async function probe() {
  const lines: string[] = [];
  try { lines.push("greet=" + greet("web")); } catch (e) { lines.push("greet=ERR:" + e); }
  try {
    const r = await fetch("data:text/plain,hello");
    lines.push("fetch=" + (await r.text()));
  } catch (e) { lines.push("fetch=ERR:" + (e && (e as any).message ? (e as any).message : e)); }
  lines.push("WebSocket=" + typeof (globalThis as any).WebSocket);
  lines.push("EventSource=" + typeof (globalThis as any).EventSource);
  try {
    const es = new (globalThis as any).EventSource("data:text/event-stream,data:%20hi%0A%0A");
    lines.push("EventSource-ctor=ok");
    es.close();
  } catch (e) { lines.push("EventSource-ctor=ERR:" + (e && (e as any).message ? (e as any).message : e)); }
  try {
    const ws = new (globalThis as any).WebSocket("wss://127.0.0.1:1/");
    lines.push("WebSocket-ctor=ok");
    ws.close();
  } catch (e) { lines.push("WebSocket-ctor=ERR:" + (e && (e as any).message ? (e as any).message : e)); }
  out.set(lines.join("\n"));
}

function App() {
  probe();
  return (
    <View class="p-4 gap-2">
      <Text testID="title">PROBE</Text>
      <Text testID="out">{out()}</Text>
    </View>
  );
}

mount(App);
