import { createMotion, Easing, reduceMotion, View } from "nsgo";
import { look, motion } from "./look";

// The shared enter motion: dialogs and sheets fade in and zoom from 95% over
// the look's 150 ms (docs/spec/native-ui.md Motion). NSGo lands a motion at
// once when the system asks for reduced motion (core/motion.go, Motion.Play),
// so the same panel mounts at 0 ms with reduce motion on.
export function DialogIn(props: { testID?: string; class?: string; style?: any; children?: any }) {
  // No initial: the enter keyframes start at 0 and 0.95, and a Set after
  // createMotion would stop the run it already started.
  const enter = createMotion({
    enter: { keyframes: { opacity: [0, 1], scale: [0.95, 1] } },
    duration: reduceMotion() ? 0 : motion.duration,
    easing: Easing.out(Easing.cubic),
  });
  return (
    <View testID={props.testID} class={props.class} style={[enter.style, props.style]}>
      {props.children}
    </View>
  );
}

// transitionClass is the hover/state transition token; presses use active:
// states directly so they answer in the same frame.
export const transitionClass = look.motion.transition;
