import { createMotion, Easing, View } from "nsgo";

// FloCafe's dialogs fade in and zoom from 95% over 200 ms
// (frontend/src/components/ui/dialog.tsx:58). NSGo lands a motion at once when
// the system asks for reduced motion (core/motion.go, Motion.Play), so a sheet
// that mounts its panel inside <If when={open}> gets the fade on every open
// and none with reduce motion on.
export function DialogIn(props: { testID?: string; class?: string; children?: any }) {
  // No initial: the enter keyframes start at 0 and 0.95, and a Set after
  // createMotion would stop the run it already started.
  const enter = createMotion({
    enter: { keyframes: { opacity: [0, 1], scale: [0.95, 1] } },
    duration: 200,
    easing: Easing.out(Easing.cubic),
  });
  return (
    <View testID={props.testID} class={props.class} style={enter.style}>
      {props.children}
    </View>
  );
}
