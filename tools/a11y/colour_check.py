#!/usr/bin/env python3
"""Colour-blindness and contrast check for the patient app and the clinic portal
(GAP G-017). Run: python3 tools/a11y/colour_check.py  (exit 1 on a failure).

What it checks
  1. Text contrast: every text/background pair the design system uses reaches
     WCAG 2.2 AA (4.5:1; 3:1 for large text), for normal vision.
  2. Colour as information: inside each game, any two colours that look clearly
     different to normal vision but become hard to tell apart with protanopia,
     deuteranopia or tritanopia (Machado et al. 2009, full severity) are listed.
     A pair is a failure unless the game is recorded in ALLOWED below with the
     reason the colour does not carry the answer (a shape, word or position does).

Why: about 1 in 12 men in India has red-green colour blindness; a game that
needs it would measure colour vision instead of cognition.
"""
import json
import math
import pathlib
import re
import sys

ROOT = pathlib.Path(__file__).resolve().parents[2]

MACHADO = {
    "protanopia": [[0.152286, 1.052583, -0.204868], [0.114503, 0.786281, 0.099216], [-0.003882, -0.048116, 1.051998]],
    "deuteranopia": [[0.367322, 0.860646, -0.227968], [0.280085, 0.672501, 0.047413], [-0.011820, 0.042940, 0.968881]],
    "tritanopia": [[1.255528, -0.076749, -0.178779], [-0.078411, 0.930809, 0.147602], [0.004733, 0.691367, 0.303900]],
}


def hex_rgb(h):
    h = h.lstrip("#")
    if len(h) == 3:
        h = "".join(c * 2 for c in h)
    return tuple(int(h[i:i + 2], 16) / 255 for i in (0, 2, 4))


def lin(c):
    return c / 12.92 if c <= 0.04045 else ((c + 0.055) / 1.055) ** 2.4


def unlin(c):
    c = min(max(c, 0.0), 1.0)
    return 12.92 * c if c <= 0.0031308 else 1.055 * c ** (1 / 2.4) - 0.055


def simulate(rgb, kind):
    l = [lin(c) for c in rgb]
    m = MACHADO[kind]
    return tuple(unlin(sum(m[i][j] * l[j] for j in range(3))) for i in range(3))


def luminance(rgb):
    r, g, b = (lin(c) for c in rgb)
    return 0.2126 * r + 0.7152 * g + 0.0722 * b


def contrast(a, b):
    la, lb = sorted((luminance(a), luminance(b)), reverse=True)
    return (la + 0.05) / (lb + 0.05)


def lab(rgb):
    r, g, b = (lin(c) for c in rgb)
    x = (0.4124 * r + 0.3576 * g + 0.1805 * b) / 0.95047
    y = 0.2126 * r + 0.7152 * g + 0.0722 * b
    z = (0.0193 * r + 0.1192 * g + 0.9505 * b) / 1.08883
    f = lambda t: t ** (1 / 3) if t > 0.008856 else 7.787 * t + 16 / 116
    return 116 * f(y) - 16, 500 * (f(x) - f(y)), 200 * (f(y) - f(z))


def delta_e(a, b):
    """CIEDE2000 colour difference."""
    L1, a1, b1 = lab(a)
    L2, a2, b2 = lab(b)
    C1, C2 = math.hypot(a1, b1), math.hypot(a2, b2)
    Cb = (C1 + C2) / 2
    G = 0.5 * (1 - math.sqrt(Cb ** 7 / (Cb ** 7 + 25 ** 7)))
    a1p, a2p = (1 + G) * a1, (1 + G) * a2
    C1p, C2p = math.hypot(a1p, b1), math.hypot(a2p, b2)
    h1p = math.degrees(math.atan2(b1, a1p)) % 360
    h2p = math.degrees(math.atan2(b2, a2p)) % 360
    dLp, dCp = L2 - L1, C2p - C1p
    dhp = 0 if C1p * C2p == 0 else (h2p - h1p if abs(h2p - h1p) <= 180 else h2p - h1p - 360 if h2p > h1p else h2p - h1p + 360)
    dHp = 2 * math.sqrt(C1p * C2p) * math.sin(math.radians(dhp / 2))
    Lbp, Cbp = (L1 + L2) / 2, (C1p + C2p) / 2
    hbp = (h1p + h2p) / 2 if abs(h1p - h2p) <= 180 else (h1p + h2p + 360) / 2 if h1p + h2p < 360 else (h1p + h2p - 360) / 2
    if C1p * C2p == 0:
        hbp = h1p + h2p
    T = 1 - 0.17 * math.cos(math.radians(hbp - 30)) + 0.24 * math.cos(math.radians(2 * hbp)) + 0.32 * math.cos(math.radians(3 * hbp + 6)) - 0.20 * math.cos(math.radians(4 * hbp - 63))
    Sl = 1 + 0.015 * (Lbp - 50) ** 2 / math.sqrt(20 + (Lbp - 50) ** 2)
    Sc, Sh = 1 + 0.045 * Cbp, 1 + 0.015 * Cbp * T
    Rt = -2 * math.sqrt(Cbp ** 7 / (Cbp ** 7 + 25 ** 7)) * math.sin(math.radians(60 * math.exp(-(((hbp - 275) / 25) ** 2))))
    return math.sqrt((dLp / Sl) ** 2 + (dCp / Sc) ** 2 + (dHp / Sh) ** 2 + Rt * (dCp / Sc) * (dHp / Sh))


# ---------------------------------------------------------------- 1. text contrast
def ui_tokens():
    src = (ROOT / "apps/patient-app/sdk/ui/ui.gd").read_text()
    return {k: hex_rgb(v) for k, v in re.findall(r'const ([A-Z_]+) := Color\("([0-9a-fA-F]{6})"\)', src)}


def portal_tokens():
    css = (ROOT / "apps/clinic-portal/src/styles.css").read_text()
    block = re.search(r":root\s*\{([^}]*)\}", css)
    return {k: hex_rgb(v) for k, v in re.findall(r"--([a-z0-9-]+):\s*#([0-9a-fA-F]{6})\b", block.group(1) if block else "")}


# (text, background, large?) pairs the screens actually use.
APP_TEXT = [("INK", "PAPER", False), ("INK", "MIST", False), ("MUTED", "PAPER", False), ("MUTED", "MIST", False),
            ("PAPER", "TEAL", False), ("PAPER", "TEAL_DARK", False), ("PAPER", "NIGHT", False), ("INK", "TURMERIC", True),
            ("INK", "TURMERIC_SOFT", False), ("INK", "TEAL_SOFT", False), ("INK", "SLATE_SOFT", False), ("PAPER", "SLATE", False),
            ("PAPER", "GOOD", False), ("TEAL_DARK", "PAPER", False)]
# Portal: CSS variables by name, or literal colours from styles.css (white cards are #ffffff).
PORTAL_TEXT = [("ink", "mist"), ("ink", "#ffffff"), ("muted", "mist"), ("muted", "#ffffff"), ("teal-dark", "#ffffff"),
               ("teal-dark", "mist"), ("#dbe6ef", "night"), ("teal-dark", "teal-soft"), ("slate", "slate-soft"),
               ("#6a4a0e", "turmeric-soft"), ("#7a4f0b", "#fbe9c8"), ("#8a5a12", "#ffffff"), ("good", "#ffffff"), ("#ffffff", "teal")]

# Games where colours collapse for some colour blindness but the colour is not
# the answer. Each entry must say what carries the answer instead.
ALLOWED = json.loads((ROOT / "tools/a11y/colour_allowed.json").read_text())


def main():
    fails, notes = [], []
    tok = ui_tokens()
    for fg, bg, large in APP_TEXT:
        if fg not in tok or bg not in tok:
            fails.append(f"app: token {fg} or {bg} missing")
            continue
        c = contrast(tok[fg], tok[bg])
        need = 3.0 if large else 4.5
        (notes if c >= need else fails).append(f"app text {fg} on {bg}: {c:.2f}:1 (needs {need})")
    pt = portal_tokens()
    col = lambda x: hex_rgb(x) if x.startswith("#") else pt.get(x)
    for fg, bg in PORTAL_TEXT:
        if col(fg) is None or col(bg) is None:
            fails.append(f"portal: {fg} or {bg} is not a colour in styles.css :root")
            continue
        c = contrast(col(fg), col(bg))
        (notes if c >= 4.5 else fails).append(f"portal text {fg} on {bg}: {c:.2f}:1 (needs 4.5)")

    # ------------------------------------------------------------ 2. colour as information in games
    games = sorted((ROOT / "apps/patient-app/modules").glob("d*/*/"))
    for g in games:
        cols = set()
        for f in [*g.glob("*.gd"), *g.glob("themes/*/theme.json")]:
            text = f.read_text()
            cols |= {c.lower() for c in re.findall(r'Color\("#?([0-9a-fA-F]{6})"\)', text)}
            cols |= {c.lower() for c in re.findall(r'"#([0-9a-fA-F]{6})"', text)}
        cols = sorted(cols)
        clashes = []
        for i, a in enumerate(cols):
            for b in cols[i + 1:]:
                ra, rb = hex_rgb(a), hex_rgb(b)
                if delta_e(ra, rb) < 20:
                    continue   # already similar for everyone: not used to tell things apart
                for kind in MACHADO:
                    d = delta_e(simulate(ra, kind), simulate(rb, kind))
                    if d < 8:
                        clashes.append(f"#{a} vs #{b} ({kind}, ΔE {d:.1f})")
        name = g.name
        if clashes:
            why = ALLOWED.get(name)
            line = f"game {name}: {len(clashes)} colour pair(s) hard to tell apart with colour blindness, e.g. {clashes[0]}"
            if why:
                notes.append(line + f" -> allowed: {why}")
            else:
                fails.append(line + " -> not allowed: say what carries the answer in tools/a11y/colour_allowed.json, or change a colour")
        else:
            notes.append(f"game {name}: every colour pair stays distinguishable")
    for n in notes:
        print("  ok  ", n)
    for f in fails:
        print("  FAIL", f)
    print(f"colour check: {len(notes)} ok, {len(fails)} failed")
    return 1 if fails else 0


if __name__ == "__main__":
    sys.exit(main())
