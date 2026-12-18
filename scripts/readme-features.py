#!/usr/bin/env python3
"""Generate the feature table in README.md from the audit docs and the tests.

Sources: docs/e2e/*.md tables (the 2026-12-18 audit) and the test files under
app/ and lan/. Usage:
  python3 scripts/readme-features.py          print the table
  python3 scripts/readme-features.py --write  update README.md between the markers
  python3 scripts/readme-features.py --check  fail if README.md differs
"""
import glob
import os
import re
import sys
from collections import Counter

ROOT = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
START = "<!-- features:start -->"
END = "<!-- features:end -->"
NOT_START = "<!-- not-tested:start -->"
NOT_END = "<!-- not-tested:end -->"

# audit: list of (doc under docs/e2e/, set of Area values or None for all rows)
# tests: glob patterns relative to the repo root
FEATURES = [
    ("Schema and v162 database", [("day-diff.md", {"v80 schema: charge breakdown", "v80 schema: add-on stock"})],
     ["app/store/*_test.go"]),
    ("Money, tax and charges", [("day-diff.md", {"Step 2b tax + charge", "Tax breakdown shape"})],
     ["app/money/*_test.go", "app/settings/taxconfig_test.go"]),
    ("Catalog and products", [("backoffice.md", {"Products"})],
     ["app/catalog/*_test.go"]),
    ("POS checkout, discounts and holds",
     [("daily.md", {"POS"}), ("backoffice.md", {"POS workflow", "Discounts", "Counters"}),
      ("day-diff.md", {"Step 1 dine-in", "Step 2a takeaway", "Step 4b hold/resume"})],
     ["app/pos/*_test.go"]),
    ("Orders and bills", [("daily.md", {"Orders"}), ("day-diff.md", {"Open order bills", "Step 5a void item", "Step 5b cancel order"})],
     ["app/orders/*_test.go"]),
    ("Split checks", [("day-diff.md", {"Step 4a split check", "Step 4a split -> shift close"})],
     ["app/split/*_test.go"]),
    ("Cash sessions and shift close",
     [("daily.md", {"Cash"}), ("day-diff.md", {"Cash session", "Step 6b manual pay-out", "Step 6c close (JSON)", "Step 6c close (payout)"})],
     ["app/cashsessions/*_test.go"]),
    ("Refunds", [("day-diff.md", {"Step 5c refunds"})], ["app/refunds/*_test.go"]),
    ("Expenses", [("backoffice.md", {"Expenses"}), ("day-diff.md", {"Step 6a expense"})], ["app/expenses/*_test.go"]),
    ("Receipts, kitchen tickets and printer",
     [("day-diff.md", {"Step 1 kitchen ticket", "Receipts: currency symbol", "Receipts: order number",
                       "Receipts: customer", "Receipts: date locale", "Receipts: zero-change lines", "Receipts: line order"}),
      ("backoffice.md", {"Receipt printer"})],
     ["app/receipt/*_test.go"]),
    ("Kitchen display and stations",
     [("backoffice.md", {"Kitchen (KDS)", "Kitchen stations"})],
     ["app/kitchen/*_test.go", "app/stations/*_test.go"]),
    ("Tables", [("daily.md", {"Tables"}), ("day-diff.md", {"Table status at end"})], ["app/tables/*_test.go"]),
    ("Customers and loyalty",
     [("daily.md", {"Customers"}), ("day-diff.md", {"Step 3 loyalty"}), ("backoffice.md", {"Loyalty"})],
     ["app/customers/*_test.go", "app/loyalty/*_test.go"]),
    ("Inventory and recipes", [("backoffice.md", {"Inventory"})], ["app/inventory/*_test.go"]),
    ("Payment methods", [("backoffice.md", {"Payment methods"})], ["app/payments/*_test.go"]),
    ("Settings and appearance",
     [("backoffice.md", {"Settings shell", "Business", "Appearance", "Order numbers", "Privacy",
                         "QR menu", "Mobile access", "Server app", "Tax", "Tax / Tax panel"})],
     ["app/settings/*_test.go"]),
    ("Staff, access and roles",
     [("backoffice.md", {"Staff", "Account"}), ("lan-robust.md", {"Roles"})],
     ["app/staff/*_test.go", "app/perm/*_test.go", "app/access/*_test.go"]),
    ("LAN hub, waiter and kitchen devices",
     [("lan-robust.md", {"LAN", "Robustness", "Numbers", "Polish", "Better than FloCafe"})],
     ["app/hub/*_test.go", "lan/host/host_test.go"]),
    ("WhatsApp and cloud", [("backoffice.md", {"WhatsApp"})], ["app/whatsapp/*_test.go"]),
    ("Backup and data", [("backoffice.md", {"Data"})], ["app/data/*_test.go"]),
    ("Auto-update", [("backoffice.md", {"Updates"})], ["app/updates/*_test.go", "app/updates-tab.test.tsx"]),
    ("Dashboard and reports",
     [("daily.md", {"Dashboard"}), ("day-diff.md", {"Dashboard/report numbers"})],
     ["app/dashboard/*_test.go"]),
]

ROW_RE = re.compile(r"^\|\s*\d+\s*\|([^|]*)\|([^|]*)\|([^|]*)\|")


def audit_rows():
    rows = {}
    for path in sorted(glob.glob(os.path.join(ROOT, "docs", "e2e", "*.md"))):
        name = os.path.basename(path)
        rows[name] = []
        with open(path, encoding="utf-8") as f:
            for line in f:
                m = ROW_RE.match(line)
                if not m:
                    continue
                rows[name].append((m.group(1).strip(), m.group(3).strip().lower()))
    return rows


def test_files(patterns):
    found = []
    for pat in patterns:
        for path in sorted(glob.glob(os.path.join(ROOT, pat), recursive=True)):
            rel = os.path.relpath(path, ROOT)
            if rel not in found:
                found.append(rel)
    return found


def status_for(counts):
    works = counts.get("works", 0)
    wrong = counts.get("wrong", 0)
    missing = counts.get("missing", 0)
    if works == 0 and wrong == 0 and missing > 0:
        return "missing"
    if works > 0 and wrong == 0 and missing == 0:
        return "complete"
    return "partial"


def read_report():
    """Read the audit date and the Not tested bullets from docs/E2E-REPORT.md."""
    path = os.path.join(ROOT, "docs", "E2E-REPORT.md")
    date = "unknown date"
    bullets = []
    in_nt = False
    with open(path, encoding="utf-8") as f:
        for line in f:
            line = line.rstrip("\n")
            if line.startswith("Date:") and date == "unknown date":
                date = line.split(".", 1)[0].replace("Date:", "").strip()
            if line.strip() == "## Not tested":
                in_nt = True
                continue
            if in_nt and line.startswith("## "):
                in_nt = False
            if in_nt and line.startswith("- "):
                bullets.append(line[2:].strip())
    return date, bullets


def render_not_tested():
    _, bullets = read_report()
    lines = [f"- {b}" for b in bullets]
    lines.append("- APK on a phone (the APK was built, not installed on a device).")
    return "\n".join(lines) + "\n"


def render(caption=True):
    audit = audit_rows()
    date, _ = read_report()
    lines = []
    if caption:
        lines.append(
            f"Status comes from the audit verdicts in docs/e2e/*.md ({date}). "
            "docs/E2E-REPORT.md records the fixes that landed after that audit."
        )
        lines.append("")
    lines += [
        "| Feature | Status | Audit evidence | Tests |",
        "|---|---|---|---|",
    ]
    for name, sources, patterns in FEATURES:
        counts = Counter()
        docs = []
        for doc, areas in sources:
            if doc not in docs:
                docs.append(doc)
            for area, verdict in audit.get(doc, []):
                if areas is None or area in areas:
                    counts[verdict] += 1
        tests = test_files(patterns)
        status = status_for(counts)
        doc_links = ", ".join(f"[{d}](docs/e2e/{d})" for d in docs)
        parts = [f"{k} {counts[k]}" for k in ("works", "wrong", "missing", "polish", "not covered") if counts.get(k)]
        if "not covered" in counts and counts["not covered"]:
            parts = [p for p in parts if not p.startswith("not covered")]
        evidence = doc_links + (": " + ", ".join(parts) if parts else "")
        if tests:
            tlink = f"[{tests[0]}]({tests[0]})"
            if len(tests) > 1:
                tlink += f" (+{len(tests) - 1})"
        else:
            tlink = "none"
        lines.append(f"| {name} | {status} | {evidence} | {tlink} |")
    return "\n".join(lines) + "\n"


def replace_block(text, start, end, body):
    if start not in text or end not in text:
        raise SystemExit(f"README.md has no {start} / {end} markers")
    head, rest = text.split(start, 1)
    _, tail = rest.split(end, 1)
    return head + start + "\n" + body + end + tail


def main():
    table = render()
    not_tested = render_not_tested()
    readme_path = os.path.join(ROOT, "README.md")
    if "--check" in sys.argv:
        with open(readme_path, encoding="utf-8") as f:
            text = f.read()
        cur_table = text.split(START, 1)[1].split(END, 1)[0].strip("\n") + "\n"
        cur_nt = text.split(NOT_START, 1)[1].split(NOT_END, 1)[0].strip("\n") + "\n"
        if cur_table != table or cur_nt != not_tested:
            print("README.md generated blocks are stale; run python3 scripts/readme-features.py --write")
            return 1
        print("README generated blocks are current")
        return 0
    if "--write" in sys.argv:
        with open(readme_path, encoding="utf-8") as f:
            text = f.read()
        text = replace_block(text, START, END, table)
        text = replace_block(text, NOT_START, NOT_END, not_tested)
        with open(readme_path, "w", encoding="utf-8") as f:
            f.write(text)
        print("updated README.md generated blocks")
        return 0
    sys.stdout.write(table + "\n" + not_tested)
    return 0


if __name__ == "__main__":
    sys.exit(main())
