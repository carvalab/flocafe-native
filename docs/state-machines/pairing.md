# pairing flow

Generated from `app/flows` by `go test ./flows -run TestWriteDiagrams`.
FloCafe oracle: `docs/state-machines/flocafe-transitions.md`.

Design only, from docs/intent/migration.md and docs/lan.md H6. It has no FloCafe oracle.

```mermaid
stateDiagram-v2
    [*] --> unpaired
    paired --> paired: reconnect
    paired --> revoked: revoke
    paired --> paired: rotate_pin
    pairing --> paired: pair
    pairing --> pairing: rotate_pin
    revoked --> pairing: show_pairing
    unpaired --> pairing: show_pairing
```

## Odd edges

None.
