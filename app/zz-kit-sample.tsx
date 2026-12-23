// Sample screen built only from the app/ui kit (docs/spec/ux-polish.md
// C0). Its gates prove a new screen built from the kit passes with no extra
// code: app/ui_kit_contract_test.go and app/ui-kit.test.tsx.
import { mount, signal, Text, View } from "nsgo";
import { look } from "./ui/look";
import { Button } from "./ui/Button";
import { Chip } from "./ui/Chip";
import { Field } from "./ui/Field";
import { ListRow } from "./ui/ListRow";
import { Sheet } from "./ui/Sheet";
import { PageHeader } from "./ui/PageHeader";
import { Section } from "./ui/Section";
import { NavRow } from "./ui/NavRow";
import { Switch } from "./ui/Switch";

function Sample() {
  const name = signal("");
  const category = signal("all");
  const count = signal(0);
  const sheetOpen = signal(false);
  const blocked = signal(0);
  const notify = signal(false);
  return (
    <View testID="kit-sample-screen" class={"flex-1 gap-3 p-6 " + look.page}>
      <PageHeader testID="sample-title">Kitchen sample</PageHeader>
      <View class="flex-row gap-2">
        <Chip testID="sample-chip-all" selected={category() === "all"} onPress={() => category.set("all")}>
          All
        </Chip>
        <Chip testID="sample-chip-dosa" selected={category() === "dosa"} onPress={() => category.set("dosa")}>
          Dosa
        </Chip>
        <View testID="sample-nav" class="flex-row items-center gap-2">
          <View class="w-48">
            <NavRow
              testID="sample-nav-selected"
              icon="settings"
              label="Nav selected"
              selected={true}
              onPress={() => count.set(count() + 1000)}
            />
          </View>
          <NavRow
            testID="sample-nav-compact"
            icon="package"
            label="Nav compact"
            compact={true}
            onPress={() => count.set(count() + 100)}
          />
        </View>
      </View>
      <Text testID="sample-category" class={"text-base " + look.text.secondary}>
        {"Category " + category()}
      </Text>
      <Field
        label="Name"
        testID="sample-name"
        value={name()}
        placeholder="Your name"
        onChange={({ value }: any) => name.set(value)}
      />
      <View class={"gap-2 " + look.card}>
        <ListRow testID="sample-row-1" accessibilityLabel="Open Item one" onPress={() => count.set(count() + 1)}>
          <Text class={"text-base " + look.text.primary}>Item one</Text>
        </ListRow>
        <ListRow testID="sample-row-2" onPress={() => count.set(count() + 1)}>
          <Text class={"text-base " + look.text.primary}>Item two</Text>
        </ListRow>
      </View>
      <View class="flex-row flex-wrap gap-2">
        <Button variant="primary" testID="sample-primary" accessibilityLabel="Save sample" onPress={() => count.set(count() + 1)}>
          Save
        </Button>
        <Button variant="destructive" testID="sample-destructive" accessibilityLabel="Delete sample" onPress={() => count.set(0)}>
          Delete
        </Button>
        <Button variant="secondary" testID="sample-secondary" accessibilityLabel="Cancel sample" onPress={() => name.set("")}>
          Cancel
        </Button>
        <Button variant="plain" testID="sample-plain" accessibilityLabel="More options" onPress={() => count.set(count() + 1)}>
          More
        </Button>
        <Button variant="link" testID="sample-link" accessibilityLabel="Help" onPress={() => count.set(count() + 1)}>
          Help
        </Button>
      </View>
      <View class="flex-row items-center gap-2">
        <Button
          variant="destructive"
          testID="sample-disabled-button"
          accessibilityLabel="Disabled delete"
          disabled={true}
          onPress={() => blocked.set(blocked() + 1)}
        >
          Delete disabled
        </Button>
        <Chip testID="sample-disabled-chip" accessibilityLabel="Disabled filter" disabled={true} onPress={() => blocked.set(blocked() + 10)}>
          Off
        </Chip>
        <ListRow testID="sample-disabled-row" accessibilityLabel="Disabled row" disabled={true} onPress={() => blocked.set(blocked() + 100)}>
          <Text class={"text-base " + look.text.primary}>Disabled row</Text>
        </ListRow>
      </View>
      <Text testID="sample-blocked" class={"text-base " + look.text.secondary}>
        {"Blocked " + blocked()}
      </Text>
      <View class="flex-row items-center gap-3">
        <Button
          variant="secondary"
          testID="sample-sheet-open"
          expanded={sheetOpen()}
          accessibilityLabel="Open sample sheet"
          onPress={() => sheetOpen.set(!sheetOpen())}
        >
          Open sheet
        </Button>
        <View class="flex-1">
          <Switch
            testID="sample-switch"
            stateTestID="sample-switch-state"
            label="Kitchen display"
            checked={notify()}
            onChange={(on: boolean) => notify.set(on)}
          />
        </View>
      </View>
      <Section testID="sample-section" title="Count" detail="Every press counts." status={count() === 0 ? "" : "Counted"} statusTestID="sample-section-status">
        <Text testID="sample-count">{"Pressed " + count()}</Text>
      </Section>
      <Sheet
        open={sheetOpen()}
        onClose={() => sheetOpen.set(false)}
        title="Sample sheet"
        testID="sample-sheet"
        closeTestID="sample-sheet-close"
      >
        <Field label="Note" testID="sample-note" value={name()} onChange={({ value }: any) => name.set(value)} />
        <Button variant="primary" testID="sample-sheet-done" onPress={() => sheetOpen.set(false)}>
          Done
        </Button>
      </Sheet>
    </View>
  );
}

mount(Sample);
