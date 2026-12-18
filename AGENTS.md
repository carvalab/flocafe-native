# Agent rules for this repo

Follow `CONTRIBUTING.md`. It is the one source of rules for people and agents.

The rule agents break most: every UI change uses the shared NSGo TSX components in `app/ui/`
(Go UI only in extreme cases TSX cannot do).
The per-platform look lives in the component, never at the place it is used. Never
hand-make `<View role="button">` or a raw input in a screen; add a component with its
test instead.
