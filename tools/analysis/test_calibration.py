"""Tests for calibration.py on synthetic data with known answers."""
import json
import random
import tempfile
import unittest
from pathlib import Path

import calibration as c


def synth(module, level, n, acc, rt_mu, goal, people=5, seed=1):
    r = random.Random(seed)
    out = []
    for i in range(n):
        ok = r.random() < acc
        rt = max(150, r.gauss(rt_mu, rt_mu * 0.2))
        out.append({"pseudonym": f"P-{i % people}", "module_id": module, "level": level, "practice": False, "scored": True,
                    "correct": ok, "rt_ms": int(rt), "soft_goal_ms": goal, "stair_success": ok and rt <= goal, "day_offset": i // 20})
    return out


class Calibration(unittest.TestCase):
    def test_flags(self):
        trials = (synth("d2_sort_deliveries", 3, 200, 0.78, 2400, 2000)     # goal too tight
                  + synth("d2_sort_deliveries", 4, 200, 0.95, 1000, 3000)   # too easy, goal loose
                  + synth("d1_catch_your_bus", 1, 10, 0.5, 900, 1500)       # too little data
                  + [{"pseudonym": "P-9", "module_id": "d1_catch_your_bus", "level": 1, "practice": True, "scored": True,
                      "correct": False, "rt_ms": 99999, "soft_goal_ms": 1500, "stair_success": False}])
        rows = {(r["module_id"], r["level"]): r for r in c.summarise(trials)}
        self.assertIn("too tight", rows[("d2_sort_deliveries", 3)]["flags"])
        self.assertIn("too easy", rows[("d2_sort_deliveries", 4)]["flags"])
        self.assertIn("loose", rows[("d2_sort_deliveries", 4)]["flags"])
        self.assertIn("too early", rows[("d1_catch_your_bus", 1)]["flags"])
        self.assertEqual(rows[("d1_catch_your_bus", 1)]["scored_trials"], 10, "practice trials are left out")
        self.assertAlmostEqual(rows[("d2_sort_deliveries", 3)]["accuracy"], 0.78, delta=0.07)

    def test_report_files(self):
        trials = synth("d3_track_van", 2, 120, 0.77, 1800, 2500)
        with tempfile.TemporaryDirectory() as d:
            src = Path(d) / "export.json"
            src.write_text(json.dumps({"count": len(trials), "trials": trials}))
            self.assertEqual(c.main([str(src), "--out", str(Path(d) / "r")]), 0)
            md = (Path(d) / "r.md").read_text()
            self.assertIn("d3_track_van", md)
            self.assertIn("None: every level", md)
            self.assertTrue((Path(d) / "r.csv").read_text().startswith("module_id,level"))


if __name__ == "__main__":
    unittest.main()
