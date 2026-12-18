# Tax packs for golden tests

Copied unchanged from FloCafe `main/tax-packs/` at commit c71c7e10:

- `generic.json`
- `community-japan.json`
- `community-united-states.json`
- `community-ghana.json`
- `community-france.json`

The golden script `app/scripts/golden-from-flocafe.ts` reads DB products and
these packs, runs FloCafe's original tax and charge TS, and writes
`app/testdata/golden.json`. The Go tests in `app/money` read the same packs.
