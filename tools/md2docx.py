"""Markdown -> Word via pandoc, then house style: Calibri, teal headings, bordered tables with a dark header row."""
import subprocess, sys
from docx import Document
from docx.shared import Pt, RGBColor
from docx.oxml import OxmlElement
from docx.oxml.ns import qn

src, out, header = sys.argv[1], sys.argv[2], sys.argv[3]
subprocess.run(["pandoc", src, "-o", out], check=True)
d = Document(out)
for st in d.styles:
    try:
        if st.font is not None:
            st.font.name = "Calibri"
            st.element.rPr.rFonts.set(qn("w:eastAsia"), "Calibri") if st.element.rPr is not None and st.element.rPr.rFonts is not None else None
    except Exception:
        pass
d.styles["Normal"].font.size = Pt(10.5)
for name, size, color in [("Heading 1", 18, "152F45"), ("Heading 2", 13.5, "1E7568"), ("Heading 3", 11.5, "1E7568"), ("Title", 22, "152F45")]:
    for s in [x for x in d.styles if (x.name or "").lower() == name.lower()]:
        s.font.size = Pt(size); s.font.color.rgb = RGBColor.from_string(color); s.font.bold = True
for t in d.tables:
    tblPr = t._tbl.tblPr
    borders = OxmlElement("w:tblBorders")
    for edge in ("top", "left", "bottom", "right", "insideH", "insideV"):
        e = OxmlElement(f"w:{edge}"); e.set(qn("w:val"), "single"); e.set(qn("w:sz"), "4"); e.set(qn("w:color"), "D2DEDA"); borders.append(e)
    tblPr.append(borders)
    for i, row in enumerate(t.rows):
        for cell in row.cells:
            for p in cell.paragraphs:
                for r in p.runs:
                    r.font.size = Pt(9.5)
                    if i == 0:
                        r.font.bold = True; r.font.color.rgb = RGBColor(0xFF, 0xFF, 0xFF)
            if i == 0:
                sh = OxmlElement("w:shd"); sh.set(qn("w:val"), "clear"); sh.set(qn("w:color"), "auto"); sh.set(qn("w:fill"), "152F45")
                cell._tc.get_or_add_tcPr().append(sh)
sec = d.sections[0]
hp = sec.header.paragraphs[0]; hp.text = header
for r in hp.runs:
    r.font.size = Pt(8); r.font.color.rgb = RGBColor(0x5B, 0x6B, 0x70)
d.save(out)
