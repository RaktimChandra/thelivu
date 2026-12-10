"""Build a review workbook of every patient-facing string: English, Tamil and Hindi
side by side, with columns for the clinical reviewers (GAP-REGISTER G-014).

  python3 tools/i18n/review_sheet.py [out.xlsx]

Reads apps/patient-app/locales/*.json and each module's i18n/*.json. Reviewers mark
each row OK or write a better wording; the engineer copies accepted wording back.
"""
import json, pathlib, sys
from openpyxl import Workbook
from openpyxl.styles import Alignment, Font, PatternFill
from openpyxl.worksheet.datavalidation import DataValidation

ROOT = pathlib.Path(__file__).resolve().parents[2] / "apps" / "patient-app"

def flat(d, prefix=""):
    for k, v in d.items():
        if k.startswith("_"):
            continue
        key = f"{prefix}{k}"
        if isinstance(v, dict):
            yield from flat(v, key + ".")
        elif isinstance(v, list):
            yield key, " | ".join(map(str, v))
        else:
            yield key, str(v)

def load(folder):
    langs = {}
    for lang in ("en", "ta", "hi"):
        f = folder / f"{lang}.json"
        langs[lang] = dict(flat(json.loads(f.read_text(encoding="utf-8")))) if f.exists() else {}
    return langs

sources = [("App", ROOT / "locales")] + sorted(
    (str(p.parent.parent.relative_to(ROOT / "modules")), p) for p in ROOT.glob("modules/*/*/i18n") if "_archive" not in str(p))
wb = Workbook()
ws = wb.active
ws.title = "Strings"
head = ["Where", "Key", "English", "Tamil", "Tamil OK?", "Tamil: better wording", "Hindi", "Hindi OK?", "Hindi: better wording", "Notes"]
ws.append(head)
for c in ws[1]:
    c.font = Font(bold=True, color="FFFFFF")
    c.fill = PatternFill("solid", fgColor="1E7568")
missing = 0
for where, folder in sources:
    langs = load(folder)
    for key, en in langs["en"].items():
        ta, hi = langs["ta"].get(key, ""), langs["hi"].get(key, "")
        missing += (ta == "") + (hi == "")
        ws.append([where, key, en, ta, "", "", hi, "", "", "MISSING TRANSLATION" if not (ta and hi) else ""])
dv = DataValidation(type="list", formula1='"OK,Change"', allow_blank=True)
ws.add_data_validation(dv)
dv.add(f"E2:E{ws.max_row}")
dv.add(f"H2:H{ws.max_row}")
for col, w in zip("ABCDEFGHIJ", [22, 34, 48, 48, 10, 40, 48, 10, 40, 24]):
    ws.column_dimensions[col].width = w
for row in ws.iter_rows(min_row=2):
    for c in row:
        c.alignment = Alignment(wrap_text=True, vertical="top")
ws.freeze_panes = "C2"
ws.auto_filter.ref = ws.dimensions
info = wb.create_sheet("How to review")
for line in ["Review every row in your language. Mark OK, or Change and write the better wording.",
             "Keep {placeholders} exactly as they are. Keep it short: phone screens are narrow.",
             "Use everyday words a patient with 8 years of schooling understands; avoid stigmatising terms.",
             "Rows marked MISSING TRANSLATION need wording.",
             f"Strings: {ws.max_row - 1}. Missing translations: {missing}."]:
    info.append([line])
info.column_dimensions["A"].width = 110
out = sys.argv[1] if len(sys.argv) > 1 else "Thelivu-Translation-Review.xlsx"
wb.save(out)
print(f"{out}: {ws.max_row - 1} strings from {len(sources)} sources, {missing} missing translations")
