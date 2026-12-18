# Draft: FloCafe PR text

Status: draft, not sent. Use it only after a maintainer approves the direction in the Discussion (`flocafe-discussion.md`), as `CONTRIBUTING.md` lines 28-48 ask. Fill the gaps marked `<...>` then. The sections follow `.github/pull_request_template.md`.

---

**Title:** Native Go build of FloCafe (draft, per Discussion <#N>)

## Related work

Discussion: <#N>, approved by <maintainer> on <date>.

## Summary

This PR adds a native build of FloCafe: Go for the logic, a TSX UI on NSGo, one binary per OS with no cgo. It opens the same `flo.db` that FloCafe opens today, with no schema change. The Electron app stays as it is until the switch day agreed in the Discussion.

## Scope

In: every screen and settings tab with 25% or more use (list in `docs/intent/usage-25.md`), and the kitchen and waiter apps on the LAN.
Out: AI and MCP, the `/whatsapp/` inbox (13.5%), channel orders (23.3%), the about tab (24.5%), the floor plan editor, WhatsApp campaigns, real cloud calls (they sit behind `app/cloud` with a fake).

## Verification

Commands run, all with `CGO_ENABLED=0`, on a v162 DB that FloCafe's own migrations built:

```
go vet ./... && go test ./... && go tool nsgo check && go tool nsgo test
for s in app/scripts/*-roundtrip.sh app/scripts/orders-dashboard-oracle.sh app/scripts/golden-cash-sessions-1y.sh app/scripts/day-diff.sh app/scripts/lan-e2e.sh; do sh $s; done
```

Results: <paste on the day: Go packages, TSX tests, scripts>.

## Compatibility & data safety

- **Database/data impact:** none. Same tables and columns; columns missing on older schemas are checked before use.
- **Migration:** none.
- **User-visible behavior:** a new app with the same flows; tap counts are equal or lower (`docs/flow-compare.md`).
- **Offline/network impact:** none offline. On the LAN, the POS is the hub over HTTPS with key pinning, as described in `docs/lan.md`.

## Cross-cutting surfaces

| Surface | Status |
|---|---|
| UI | affected: new UI |
| API | affected: Go functions replace the HTTP routes inside the app; the hub keeps a LAN API |
| Persistence | verified: round-trips through FloCafe's routes |
| Upgrade path | not verified on a real store DB |
| CSV | verified for inventory CSV import and export through FloCafe's routes; other CSVs not |
| Thermal print | verified byte-equal; not on a real printer |
| LAN / server app | verified on one machine; not on 2 devices |
| Timezone | verified with the tenant timezone |
| Permissions | verified with FloCafe's permission table |
| RTL, Dark mode, Web print | <check on the day> |

## Contributor checklist

<fill on the day>
