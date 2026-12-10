"""Turn a simulation run (tools/sim/run.sh output folder) into a Markdown report.

  python3 tools/sim/report.py /tmp/thelivu-sim > docs/testing/SIMULATION-REPORT-DATA.md
"""
import json, pathlib, statistics, sys

out = pathlib.Path(sys.argv[1])
res = json.loads((out / "results.json").read_text())
rounds = res["rounds"]
checks = 50 * len(rounds)
passed = sum(r["passed_checks"] for r in rounds)

def col(group, kind="p95_ms"):
    xs = [r[kind].get(group) for r in rounds if r[kind].get(group) is not None]
    return (min(xs), statistics.median(xs), max(xs)) if xs else (0, 0, 0)

print(f"## Results\n")
print(f"- Rounds: **{len(rounds)}**; checks run: **{checks}**; passed: **{passed}**; failed: **{checks - passed}**.")
print(f"- Requests: {sum(r['requests'] for r in rounds):,}; answers uploaded and stored: {sum(r['trials_uploaded'] for r in rounds):,}; "
      f"'not feeling well' alerts: {sum(r['alerts_raised'] for r in rounds)}.")
print(f"- API memory: {rounds[0]['api_rss_mb']:.0f} MB after round 1, {rounds[-1]['api_rss_mb']:.0f} MB after round {len(rounds)}; "
      f"database connections at most {max(r['db_connections'] for r in rounds)}.\n")
print("### Speed at the real evening peak (p95 per round, milliseconds)\n")
print("| Request | Best round | Median round | Worst round | Target |\n|---|---|---|---|---|")
for g, name, target in [("peak_upload", "Upload 50 answers", 500), ("peak_roster", "Hospital roster, 1,000 patients", 1000),
                        ("peak_patient_page", "Patient page (3 requests)", 800), ("peak_overview", "Owner overview, 10 hospitals", 1500),
                        ("peak_owner_roster", "Owner roster, first 2,000 of 10,000", 3000)]:
    lo, med, hi = col(g)
    print(f"| {name} | {lo:.0f} | {med:.0f} | {hi:.0f} | {target} |")
print("\n### Stress burst (about 30 times the real rate; reported, not a pass/fail target)\n")
print("| Request | Median round p95 | Worst round p95 |\n|---|---|---|")
for g, name in [("upload", "Upload 60 answers"), ("roster", "Hospital roster"), ("patient_page", "Patient page"),
                ("overview", "Overview"), ("owner_roster", "Owner roster"), ("alerts", "Alerts page and follow-up")]:
    lo, med, hi = col(g)
    print(f"| {name} | {med:.0f} | {hi:.0f} |")
fails = res.get("failures") or {}
print("\n### Failed checks\n")
if not fails:
    print("None.")
else:
    for k, v in sorted(fails.items()):
        print(f"- {k}: {v} round(s)")
for name in ("seed.txt", "restore.txt"):
    f = out / name
    if f.exists():
        print(f"\n### {'Seeding' if name == 'seed.txt' else 'Restore drill'}\n\n```\n{f.read_text().strip()}\n```")
