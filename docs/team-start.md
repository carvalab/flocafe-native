# Start here: FloCafe on Go and NSGo TSX

This is for the FloCafe team. The question I'd like us to answer: should FloCafe move from Electron and Next.js to this stack, all of it, part of it, or none?

It is an experiment. Nothing here is released, and no store runs it. Please don't put a store on it.

## 1. Run it (5 minutes)

Follow "Try it" in the [README](../README.md#try-it). You end up at a PIN screen: choose **Demo Owner**, PIN **1234**.

If you don't want to install anything, every screen on macOS, Windows and Linux, light and dark, is at <https://carvalab.github.io/flocafe-native/>.

## 2. Look around (10 minutes)

1. **Sell.** Tap **Table 1**, tap Butter Chicken, then **Pay**, a payment method and **Complete payment**. No printer is needed: the ticket's ESC/POS bytes go to `app/testdata/tickets/`.
2. **Send to the kitchen.** Leave the POS open and start a second copy from another terminal, in the same `app` folder:

   ```sh
   FLO_ROLE=kitchen FLO_DATA_DIR=/tmp/flo-kitchen go tool nsgo dev
   ```

   ```powershell
   $env:FLO_ROLE = "kitchen"; $env:FLO_DATA_DIR = "$env:TEMP\flo-kitchen"
   go tool nsgo dev
   ```

   Pick **Demo Owner** and type the same PIN. In the POS, add a product to a table and tap **Send to kitchen**. The ticket shows up in the kitchen window. `FLO_ROLE=waiter`, with its own `FLO_DATA_DIR`, gives you the waiter app.
3. **Compare.** Open **Orders**, **Dashboard** and **Settings** next to the FloCafe you use today.
4. **Change something.** With `go tool nsgo dev` running, edit the text of a button in `app/screens/Pos.tsx` and save. The window updates without a restart. The kitchen and waiter windows ask you to sign in again after a change.

## 3. Where the code is

| Folder | What it has |
|---|---|
| `app/screens/` | The screens, in TSX. They show data and call Go functions; no business rules. |
| `app/ui/` | The shared buttons, fields, lists and sheets. Each one handles its look on macOS, Windows and Linux. |
| `app/money`, `app/orders`, `app/pos`, ... | One Go package per area of the business, with its tests. |
| `app/flows/` | The state machines for orders, items, bills, cash sessions and tables. Only this package writes a status. |
| `app/hub/` | The LAN server that waiter and kitchen devices talk to. |
| `printer/` | Network and USB printing. |

To follow one feature end to end, read the **Send to kitchen** button in `app/screens/Pos.tsx`, then `SendToKitchenAs` in `app/pos/guard.go`.

## 4. Known limits

- **FloCafe has moved on.** This app opens databases at schema v162 (FloCafe `d38df0e8`, 2026-12-18). FloCafe's `main` is at v167, with cash variance flags, new kitchen station routing, table shapes, menu access limits and a list of kitchen tickets that failed to print. The app refuses a v167 database, and those features are not here yet; the update is in progress.
- **No real hardware yet.** Receipt printers, touch screens and two devices on a real network are untested. CI does run the tests on macOS and Windows. [`hardware-check.md`](hardware-check.md) has five short checks; the most useful one is a USB receipt printer on Windows.
- **Features are missing or thinner than in FloCafe.** The [feature table](../README.md#features) says what works and what is missing in each area.
- **The speed and memory numbers come from Linux**, and the bench ran when this app had one flow. [`REPORT.md`](REPORT.md) says what that means.
- **NSGo and NSGo TSX are young.** We pin commits from their `main` branches, newer than their last releases.
- **There are no signed builds or installers to hand out.** Run it from source.

## 5. What I'd like to know from you

1. After using it, does it feel like something you'd want to work on? What put you off?
2. Are you comfortable with the rules in Go and the screens in TSX, or is Go a blocker for you?
3. Which missing feature would stop you from trying this in a store?
4. Who has a Windows PC with a USB receipt printer, or a Mac with a print queue, and can run the hardware checks?
5. If the answer is "not all of it", which part is worth taking first? [`REPORT.md`](REPORT.md) section 6 has the cost estimate and its weak points.

Open an issue at <https://github.com/carvalab/flocafe-native/issues>. If something breaks, add your OS, what you tapped and what the terminal printed.
