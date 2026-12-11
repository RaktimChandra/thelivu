#!/usr/bin/env python3
"""Calibration pilot report (requirements R7-R9).

Reads the pseudonymised research export (GET /v1/research/trials?purpose=research&recipient=<who>)
and summarises, for every task and level:

  participants, scored trials, accuracy, median and 75th-percentile response time of
  correct answers, the time goal in force, and the share of correct answers within it.

It then flags levels whose time goal looks too tight or too loose and levels that are
far from the 75-80% accuracy band the programme aims for, so the clinical team can
adjust `levels.json` (one variable at a time) or the clinic time scale.

Usage:
  python3 calibration.py export.json [--out report]     # writes report.csv and report.md

Only the standard library is used, so it runs on any computer with Python 3.9+.
Nothing here identifies a person: rows carry pseudonyms and day offsets only.
"""
from __future__ import annotations

import argparse
import csv
import json
import statistics
import sys
from collections import defaultdict
from pathlib import Path

MIN_TRIALS = 30          # fewer scored trials than this: too early to judge
BAND = (0.75, 0.80)      # target block accuracy
TIGHT = 1.10             # p75 correct RT above goal x this -> goal likely too tight
LOOSE = 0.50             # p75 correct RT below goal x this -> goal likely too loose


def percentile(xs: list[float], q: float) -> float | None:
    if not xs:
        return None
    xs = sorted(xs)
    k = (len(xs) - 1) * q
    lo, hi = int(k), min(int(k) + 1, len(xs) - 1)
    return xs[lo] + (xs[hi] - xs[lo]) * (k - lo)


def summarise(trials: list[dict]) -> list[dict]:
    groups: dict[tuple[str, int], list[dict]] = defaultdict(list)
    for t in trials:
        if t.get("practice") or not t.get("scored", True):
            continue
        groups[(t["module_id"], int(t["level"]))].append(t)
    rows = []
    for (module, level), ts in sorted(groups.items()):
        correct = [t for t in ts if t.get("correct")]
        rts = [float(t["rt_ms"]) for t in correct if t.get("rt_ms") is not None and t["rt_ms"] >= 0]
        goals = [float(t["soft_goal_ms"]) for t in ts if t.get("soft_goal_ms")]
        goal = statistics.median(goals) if goals else None
        acc = len(correct) / len(ts)
        p50, p75 = percentile(rts, 0.5), percentile(rts, 0.75)
        quick = sum(1 for t in correct if t.get("stair_success")) / len(correct) if correct else None
        flags = []
        if len(ts) < MIN_TRIALS:
            flags.append(f"only {len(ts)} scored trials: too early to judge")
        else:
            if acc > 0.90:
                flags.append("accuracy above 90%: level may be too easy")
            elif acc < 0.60:
                flags.append("accuracy below 60%: level may be too hard")
            if goal and p75 is not None:
                if p75 > goal * TIGHT:
                    flags.append(f"time goal may be too tight: consider about {round(p75, -2):.0f} ms")
                elif p75 < goal * LOOSE:
                    flags.append(f"time goal may be loose: most correct answers take under {round(p75, -2):.0f} ms")
        rows.append({
            "module_id": module, "level": level,
            "participants": len({t["pseudonym"] for t in ts}),
            "scored_trials": len(ts),
            "accuracy": round(acc, 3),
            "rt_median_ms": None if p50 is None else round(p50),
            "rt_p75_ms": None if p75 is None else round(p75),
            "time_goal_ms": None if goal is None else round(goal),
            "within_goal": None if quick is None else round(quick, 3),
            "flags": "; ".join(flags),
        })
    return rows


def band_attainment(trials: list[dict]) -> dict[str, float]:
    """Share of participant-task-days whose accuracy fell in the target band, per task."""
    days: dict[tuple[str, str, int], list[bool]] = defaultdict(list)
    for t in trials:
        if t.get("practice") or not t.get("scored", True):
            continue
        days[(t["module_id"], t["pseudonym"], int(t.get("day_offset", 0)))].append(bool(t.get("correct")))
    per_task: dict[str, list[bool]] = defaultdict(list)
    for (module, _, _), oks in days.items():
        if len(oks) >= 8:
            a = sum(oks) / len(oks)
            per_task[module].append(BAND[0] - 0.05 <= a <= BAND[1] + 0.05)
    return {m: round(sum(v) / len(v), 3) for m, v in sorted(per_task.items()) if v}


def write(rows: list[dict], band: dict[str, float], n_trials: int, out: Path) -> None:
    with open(out.with_suffix(".csv"), "w", newline="") as f:
        w = csv.DictWriter(f, fieldnames=list(rows[0].keys()) if rows else ["module_id"])
        w.writeheader()
        w.writerows(rows)
    lines = [
        "# Calibration pilot report", "",
        f"{n_trials} trials from the research export. Practice and unscored trials are left out. "
        f"Target accuracy band {BAND[0]:.0%}–{BAND[1]:.0%}; time goals are judged by the 75th percentile of correct response times.", "",
        "## Levels that need a look", "",
    ]
    flagged = [r for r in rows if r["flags"]]
    if not flagged:
        lines.append("None: every level with enough data is within the expected ranges.")
    for r in flagged:
        lines.append(f"- **{r['module_id']} level {r['level']}** ({r['participants']} participants, {r['scored_trials']} trials, "
                     f"accuracy {r['accuracy']:.0%}): {r['flags']}")
    lines += ["", "## Time near the target band", "",
              "Share of participant-days (8+ scored trials) with accuracy within 70–85%:", ""]
    lines += [f"- {m}: {v:.0%}" for m, v in band.items()] or ["- not enough data yet"]
    lines += ["", "## All levels", "", "| Task | Level | People | Trials | Accuracy | RT median | RT p75 | Goal | Within goal |",
              "|---|---:|---:|---:|---:|---:|---:|---:|---:|"]
    fmt = lambda v, pct=False: "–" if v is None else (f"{v:.0%}" if pct else f"{v}")
    for r in rows:
        lines.append(f"| {r['module_id']} | {r['level']} | {r['participants']} | {r['scored_trials']} | {fmt(r['accuracy'], True)} | "
                     f"{fmt(r['rt_median_ms'])} | {fmt(r['rt_p75_ms'])} | {fmt(r['time_goal_ms'])} | {fmt(r['within_goal'], True)} |")
    lines += ["", "Changes to levels should keep the client's rule of one difficulty variable per step. "
              "This report supports a clinical decision; it does not make one."]
    out.with_suffix(".md").write_text("\n".join(lines) + "\n")


def main(argv: list[str]) -> int:
    ap = argparse.ArgumentParser(description=__doc__.splitlines()[0])
    ap.add_argument("export", type=Path, help="JSON from GET /v1/research/trials")
    ap.add_argument("--out", type=Path, default=Path("calibration-report"))
    a = ap.parse_args(argv)
    data = json.loads(a.export.read_text())
    trials = data["trials"] if isinstance(data, dict) else data
    rows = summarise(trials)
    write(rows, band_attainment(trials), len(trials), a.out)
    print(f"wrote {a.out.with_suffix('.md')} and {a.out.with_suffix('.csv')}: {len(rows)} task-levels, "
          f"{sum(1 for r in rows if r['flags'])} flagged")
    return 0


if __name__ == "__main__":
    sys.exit(main(sys.argv[1:]))
