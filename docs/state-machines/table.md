# table flow

Generated from `app/flows` by `go test ./flows -run TestWriteDiagrams`.
FloCafe oracle: `docs/state-machines/flocafe-transitions.md`.

Guards: `set_*` needs an active table, refuses a target other than `occupied` while an active order exists, and refuses a target other than `held` while a held order exists; `archive` refuses active or held orders; `hold` refuses an inactive table or an active order.

```mermaid
stateDiagram-v2
    [*] --> available
    available --> available: archive
    available --> held: hold
    available --> occupied: occupy
    available --> held: release
    available --> available: release
    available --> available: set_available
    available --> cleaning: set_cleaning
    available --> held: set_held
    available --> occupied: set_occupied
    available --> reserved: set_reserved
    cleaning --> available: archive
    cleaning --> held: hold
    cleaning --> occupied: occupy
    cleaning --> held: release
    cleaning --> available: release
    cleaning --> available: set_available
    cleaning --> cleaning: set_cleaning
    cleaning --> held: set_held
    cleaning --> occupied: set_occupied
    cleaning --> reserved: set_reserved
    held --> available: archive
    held --> available: clear_hold
    held --> held: hold
    held --> occupied: occupy
    held --> held: release
    held --> available: release
    held --> available: set_available
    held --> cleaning: set_cleaning
    held --> held: set_held
    held --> occupied: set_occupied
    held --> reserved: set_reserved
    occupied --> available: archive
    occupied --> held: hold
    occupied --> occupied: occupy
    occupied --> held: release
    occupied --> available: release
    occupied --> available: set_available
    occupied --> cleaning: set_cleaning
    occupied --> held: set_held
    occupied --> occupied: set_occupied
    occupied --> reserved: set_reserved
    reserved --> available: archive
    reserved --> available: clear_reservation
    reserved --> held: hold
    reserved --> occupied: occupy
    reserved --> held: release
    reserved --> available: release
    reserved --> available: set_available
    reserved --> cleaning: set_cleaning
    reserved --> held: set_held
    reserved --> occupied: set_occupied
    reserved --> reserved: set_reserved
```

## Odd edges

None.
