# Dependency licenses (before a public upload)

Source: `go tool nsgo licenses -o /tmp/licenses.txt .` in `app/` on 2026-12-18 (74 modules, the Go runtime included), and the `LICENSE` file of each flagged module in the Go module cache. This is a list of facts, not legal advice.

| License | Modules |
|---|---:|
| MIT | 25 |
| BSD-3-Clause | 13 |
| Apache-2.0 | 8 |
| BSD-2-Clause | 2 |
| ISC (`coder/websocket`) | 1 |
| MPL-2.0 (`go.mau.fi/whatsmeow`, `go.mau.fi/util`) | 2 |
| GPL-3.0 (`go.mau.fi/libsignal` v0.2.3) | 1 |
| FreeType License or GPL-2.0+, your choice (`golang/freetype`) | 1 |
| MIT (`yeqown/reedsolomon`, pinned to `c5f4bc9af094`, the commit that adds its LICENSE) | 1 |

## The 3 that were flagged

1. **`go.mau.fi/libsignal` (GPL-3.0).** It comes in only through WhatsApp: `app/whatsapp` → `whatsmeow` → `libsignal/ecc`. A binary that links it is a GPL-3.0 work as a whole, so the source of the whole app must be offered under GPL-3.0 terms when the binary is shared.
   - FloCafe has the same situation today: `@whiskeysockets/baileys` 7.0.1 (MIT) depends on `libsignal` 6.0.0, which is GPL-3.0 (`FLOCAFE_DIR/node_modules/libsignal/package.json`). FloCafe ships it in its Electron app under an MIT repo.
   - Options: (a) do as FloCafe does and say so in the notices; (b) build WhatsApp as a separate optional binary or plugin, so the main app stays MIT; (c) ask the FloCafe maintainers which way they want it, in the Discussion.
2. **`yeqown/reedsolomon`: solved.** Tag v1.0.0 has no license file. The author added an MIT `LICENSE` on 2026-03-08 in commit `c5f4bc9af094`, the only commit after the tag, with no code change. `app/go.mod` now pins that commit, so the module ships with its license.
3. **`golang/freetype`:** take the FreeType License (BSD-like, with a credit clause). The notices file must carry the credit; `nsgo licenses` already writes the text.

## MPL-2.0

`whatsmeow` and `go.mau.fi/util` are MPL-2.0: file-level copyleft. Using them unchanged is fine in an MIT app; changes to their own files must stay MPL-2.0.

## To ship

Ship `nsgo licenses` output with every binary (`THIRD_PARTY_NOTICES.txt`).
