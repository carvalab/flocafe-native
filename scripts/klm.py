#!/usr/bin/env python3
"""Predict task time from the KLM operator lists in docs/ux/tasks.md.

Touch costs: P 1.1 s, K 0.28 s, M 1.35 s, R is the measured wait in seconds.
`--check` exits 1 when an MVP task has more taps or a longer predicted time
than the FloCafe task of the same id.
"""

import argparse
import re
import sys
from dataclasses import dataclass, field
from pathlib import Path

P_SECONDS = 1.1
K_SECONDS = 0.28
M_SECONDS = 1.35

DEFAULT_DOC = Path(__file__).resolve().parent.parent / "docs" / "ux" / "tasks.md"
SIDES = ("flocafe", "mvp")
R_OPERATOR = re.compile(r"^R\((\d+(?:\.\d+)?)\)$")
TASK_ID = re.compile(r"^[A-Za-z0-9_-]+$")


class KlmError(Exception):
    pass


@dataclass
class OperatorList:
    taps: int = 0
    keys: int = 0
    mental: int = 0
    wait: float = 0.0

    def seconds(self) -> float:
        return self.taps * P_SECONDS + self.keys * K_SECONDS + self.mental * M_SECONDS + self.wait


@dataclass
class Task:
    task_id: str
    sides: dict = field(default_factory=dict)


def parse_operators(tokens, where):
    counts = OperatorList()
    for token in tokens:
        if token == "P":
            counts.taps += 1
        elif token == "K":
            counts.keys += 1
        elif token == "M":
            counts.mental += 1
        else:
            match = R_OPERATOR.match(token)
            if not match:
                raise KlmError(f"{where}: unknown operator '{token}'")
            counts.wait += float(match.group(1))
    return counts


def parse_document(text):
    tasks = {}
    order = []
    in_block = False
    blocks = 0
    for lineno, raw in enumerate(text.splitlines(), 1):
        line = raw.strip()
        if line.startswith("```"):
            if line == "```klm":
                in_block = True
                blocks += 1
            elif in_block:
                in_block = False
            continue
        if not in_block:
            continue
        line = line.split("#", 1)[0].strip()
        if not line:
            continue
        parts = line.split()
        if len(parts) < 3:
            raise KlmError(f"line {lineno}: expected '<task> <flocafe|mvp> <operators...>'")
        task_id, side, tokens = parts[0], parts[1], parts[2:]
        if not TASK_ID.match(task_id):
            raise KlmError(f"line {lineno}: bad task id '{task_id}'")
        if side not in SIDES:
            raise KlmError(f"line {lineno}: unknown side '{side}'")
        if task_id not in tasks:
            tasks[task_id] = Task(task_id)
            order.append(task_id)
        if side in tasks[task_id].sides:
            raise KlmError(f"line {lineno}: duplicate {side} list for '{task_id}'")
        where = f"line {lineno} ({task_id} {side})"
        tasks[task_id].sides[side] = parse_operators(tokens, where)
    if blocks == 0:
        raise KlmError("no ```klm block found")
    if not order:
        raise KlmError("the ```klm block has no operator lists")
    for task_id in order:
        missing = [s for s in SIDES if s not in tasks[task_id].sides]
        if missing:
            raise KlmError(f"task '{task_id}' has no {', '.join(missing)} list")
    return [tasks[task_id] for task_id in order]


def print_table(tasks, stream):
    stream.write(f"{'task':<22} {'side':<8} {'P':>3} {'K':>3} {'M':>3} {'R(s)':>7} {'time(s)':>8}\n")
    for task in tasks:
        for side in SIDES:
            row = task.sides[side]
            stream.write(
                f"{task.task_id:<22} {side:<8} {row.taps:>3} {row.keys:>3} {row.mental:>3} "
                f"{row.wait:>7.3f} {row.seconds():>8.3f}\n"
            )


def check(tasks, stream):
    ok = True
    for task in tasks:
        fc = task.sides["flocafe"]
        mvp = task.sides["mvp"]
        reasons = []
        if mvp.taps > fc.taps:
            reasons.append(f"taps {mvp.taps} > {fc.taps}")
        if mvp.seconds() > fc.seconds() + 1e-9:
            reasons.append(f"time {mvp.seconds():.3f} s > {fc.seconds():.3f} s")
        if reasons:
            ok = False
            stream.write(f"FAIL {task.task_id}: mvp {'; '.join(reasons)}\n")
        else:
            stream.write(
                f"PASS {task.task_id}: mvp {mvp.taps} taps / {mvp.seconds():.3f} s "
                f"<= flocafe {fc.taps} taps / {fc.seconds():.3f} s\n"
            )
    return ok


def main(argv=None):
    parser = argparse.ArgumentParser(description="KLM predicted time gate (docs/ux/tasks.md)")
    parser.add_argument("doc", nargs="?", default=str(DEFAULT_DOC), help="path to tasks.md")
    parser.add_argument("--check", action="store_true", help="fail when an MVP task is worse than FloCafe")
    args = parser.parse_args(argv)
    try:
        tasks = parse_document(Path(args.doc).read_text())
    except (OSError, KlmError) as err:
        sys.stderr.write(f"klm: {err}\n")
        return 2
    print_table(tasks, sys.stdout)
    if args.check:
        return 0 if check(tasks, sys.stdout) else 1
    return 0


if __name__ == "__main__":
    sys.exit(main())
