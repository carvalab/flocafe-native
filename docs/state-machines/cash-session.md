# cash_session flow

Generated from `app/flows` by `go test ./flows -run TestWriteDiagrams`.
FloCafe oracle: `docs/state-machines/flocafe-transitions.md`.

```mermaid
stateDiagram-v2
    [*] --> open
    open --> closed: auto_close
    open --> closed: close
```

## Odd edges

None.
