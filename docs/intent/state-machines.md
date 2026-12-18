# Intent: explicit state machines in the Go core

Confirmed by the owner in the interview on 2026-12-16 (`interview-me`).

## Statement of intent

- **Outcome:** every flow with a life cycle runs as an explicit state machine in the
  Go core, in the XState v6 style: a pure transition, effects as data, typed refusals
  through `Check`. Flows: order, item, bill and payment, refund, cash session, KOT,
  LAN pairing.
- **Used by all:** Go refuses illegal moves. TSX enables actions from `Check(event)`
  and holds no flags of its own. LAN devices send events and get snapshots over SSE.
  The pitch shows one diagram per flow, from a JSON export.
- **Source of truth:** Go code as data. Base: `looplab/fsm` v1.0.4 behind a thin
  house package `app/machine` that adds the v6 shape (owner choice; survey in
  `docs/state-machine-libs.md`). Pure Go, `CGO_ENABLED=0`, dependency rule holds.
- **Constraint (hard rule, enforced):** only the machine runner writes status
  columns. A test fails if other Go code writes one.
- **Oracle:** FloCafe stays the golden oracle. The machine allows what FloCafe allows.
  Each move that looks wrong is a finding in the pitch, and it gets tightened only
  after upstream agrees.
- **Data:** the state lives in FloCafe's existing columns. No new table, so the
  switch day stays safe. Audit rows go where FloCafe writes them.
- **Success, first night run:** all flows refactored; every FloCafe round-trip and
  golden still green; the enforce check passes; a research doc and diagrams in
  `docs/REPORT.md`.
- **Out of scope:** the XState JS library itself; an event log table; tightening
  FloCafe's odd moves; new features.

## Source facts (checked 2026-12-16)

- npm `xstate` dist-tags: `latest` 5.33.5, `beta` 6.0.0-beta.13, `alpha` 6.0.0-alpha.73.
- v6 changelog (`statelyai/xstate`, `packages/core/CHANGELOG.md`): pure
  `transition(...)` returns the snapshot and effects; side effects go through `enq`
  (`enq.raise`, `enq.spawn`, `enq.reply`, `enq.ask`); `schemas` for events, context,
  replies and rejections (Standard Schema); `reject([...])`, `snapshot.check(event)`
  and the `xstate.rejection` event; `actor.ask(event)`; versioned snapshots
  (`machineVersions`); `xstate test` generates event payloads from JSON Schemas.
- Today neither FloCafe nor the MVP has a state machine. Status values sit in SQL
  across many Go packages: `pending`, `served`, `ready`, `completed`, `cancelled`,
  `voided`, `paid`, `partial`, `unpaid`, `refunded`, `active`.
