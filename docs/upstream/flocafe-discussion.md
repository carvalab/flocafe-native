# Draft: FloCafe GitHub Discussion (Architecture)

Status: draft, not sent. Send only after the owner says so.
Where: https://github.com/FreeOpenSourcePOS/FloCafe/discussions, category for architecture proposals.
Why a Discussion and not a PR: `CONTRIBUTING.md` lines 28-48 ask for maintainer approval before architectural changes, and say large PRs opened before that may be closed. The PR text in `flocafe-pr.md` waits for that approval.

---

**Title:** Proposal: a native Go build of FloCafe (one 80 MB binary), with a working prototype and numbers

Hi, I'd like to propose moving FloCafe off Electron and Next.js to a native Go app with a TSX UI, built on NSGo (https://github.com/nsgo-dev/nsgo-tsx). Before anyone spends time on review, I built a prototype to find out what it would cost and whether it is worth it. I'm opening this to ask whether you want this direction at all. If you don't, the prototype stays a fork experiment and that's fine.

**What the prototype does today**

It reads and writes FloCafe's own `flo.db`, unchanged, on your newest schema (v162). It has a first version of every screen and settings tab that 25% or more of active installs used in the last 60 days of PostHog data (1,031 installs). That includes POS, orders, split checks, products, customers, staff, inventory, expenses, cash sessions, dashboard, tables, tax, WhatsApp, data and backup, updates, loyalty, QR menu, the server app, and the kitchen and waiter apps on the LAN. Many of those screens are still thinner than yours. A full-day comparison against your code found bugs in split payments, the shift close, cancel, discount limits and receipts. Those are fixed, and the same day now matches yours row for row and receipt byte for byte. What is still missing is listed in the audit.

FloCafe's TypeScript is the oracle. Totals, tax, split, void, discount, loyalty and stock are checked against FloCafe's own code to the cent, and receipts and kitchen tickets are byte-equal with what FloCafe prints. 14 scripts write through the prototype and read back through FloCafe's own routes (and the other way round). A backup made in one app restores in the other.

**What it gains, measured on the same Linux machine**

| | Electron | Prototype |
|---|---:|---:|
| Cold start | 1,765 ms | 376 ms |
| Memory at ready (PSS) | 487 MB | 189 MB |
| Memory after a 30-min sales soak on a 1-year DB | 1,034 MB | 276 MB |
| Processes / idle CPU | 6 / 4.2% | 1 / 0% |
| Ship size | 468 MB folder | 79.5 MB single binary |

The start and memory numbers come from an early build. The binary has grown since then, and I'd rerun the bench before anything is decided.

It also builds without cgo for Windows, Linux and macOS, USB printing included, and the kitchen screen runs in a browser too (10.9 MB).

**What it would cost**

My estimate for the full kept scope (about 295k lines, without the AI/MCP code) is 80 to 400 agent-hours, most likely about 200, plus review time. It rests on real hours from the prototype, but it is still a guess for the parts that have no oracle.

**What is not proven**

Nothing ran on Windows or macOS, on a real receipt printer, on touch screens, on a real store's database, on two real devices over a LAN, with a real WhatsApp link, or against the real cloud services (those go through one interface with a fake). Windows USB printing compiles but never ran. Those are the first things I'd want to check with you.

**What I'm asking**

1. Is a native rewrite something you'd consider, with a single switch day where FloCafe's DB stays as is?
2. If yes, which proof do you want first? My suggestion: one Windows PC with a USB printer, and a copy of one real store DB through the round-trip scripts.

The full report, with sources for every number, is here: <link to REPORT.md when the repo is public>.
