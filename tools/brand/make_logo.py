"""Thelivu logo: one geometry, every variant (app tile, Android adaptive layers,
monochrome, favicon, splash, store graphics, wordmark lockup).

  python3 tools/brand/make_logo.py        # writes SVGs to assets, then PNGs with rsvg-convert

The mark: a glass lens of clarity (Thelivu, தெளிவு, means clarity) with a
turmeric rim, and inside it three connected points rising like steps of
progress; the last one sparkles. Depth comes from gradients and highlights only
(no SVG filters), so Godot, browsers, Android and print all render it the same.
"""
import pathlib, subprocess

ROOT = pathlib.Path(__file__).resolve().parents[2]
APP = ROOT / "apps" / "patient-app"
PORTAL = ROOT / "apps" / "clinic-portal" / "public"
BRAND = APP / "assets" / "brand"
DOCS = ROOT / "docs" / "brand"

TEAL_HI, TEAL, TEAL_DEEP = "#2b9483", "#1e7568", "#0d453d"
GOLD_HI, GOLD, GOLD_DEEP = "#f6cf7c", "#d49a33", "#a86f17"
MINT = "#e8f4f0"


def defs(p=""):
    return f'''<defs>
  <linearGradient id="{p}tile" x1="0.15" y1="0" x2="0.85" y2="1">
    <stop offset="0" stop-color="{TEAL_HI}"/><stop offset="0.55" stop-color="{TEAL}"/><stop offset="1" stop-color="{TEAL_DEEP}"/>
  </linearGradient>
  <linearGradient id="{p}gloss" x1="0" y1="0" x2="0" y2="1">
    <stop offset="0" stop-color="#ffffff" stop-opacity="0.18"/><stop offset="1" stop-color="#ffffff" stop-opacity="0"/>
  </linearGradient>
  <radialGradient id="{p}shadow" cx="0.5" cy="0.5" r="0.5">
    <stop offset="0" stop-color="#03241f" stop-opacity="0.45"/><stop offset="1" stop-color="#03241f" stop-opacity="0"/>
  </radialGradient>
  <radialGradient id="{p}glass" cx="0.36" cy="0.3" r="0.78">
    <stop offset="0" stop-color="#ffffff"/><stop offset="0.5" stop-color="{MINT}"/><stop offset="1" stop-color="#a9d3c8"/>
  </radialGradient>
  <linearGradient id="{p}rim" x1="0.2" y1="0.05" x2="0.8" y2="0.95">
    <stop offset="0" stop-color="{GOLD_HI}"/><stop offset="0.5" stop-color="{GOLD}"/><stop offset="1" stop-color="{GOLD_DEEP}"/>
  </linearGradient>
  <linearGradient id="{p}node" x1="0" y1="0" x2="1" y2="1">
    <stop offset="0" stop-color="{TEAL_HI}"/><stop offset="1" stop-color="{TEAL_DEEP}"/>
  </linearGradient>
  <radialGradient id="{p}goldnode" cx="0.35" cy="0.3" r="0.75">
    <stop offset="0" stop-color="#ffe7b0"/><stop offset="0.45" stop-color="{GOLD}"/><stop offset="1" stop-color="{GOLD_DEEP}"/>
  </radialGradient>
  <linearGradient id="{p}spec" x1="0" y1="0" x2="0" y2="1">
    <stop offset="0" stop-color="#ffffff" stop-opacity="0.9"/><stop offset="1" stop-color="#ffffff" stop-opacity="0"/>
  </linearGradient>
</defs>'''


def lens(cx, cy, r, p="", shadow=True):
    """The lens with its rising path, drawn for a lens of radius r centred at (cx, cy)."""
    k = r / 290.0
    pt = lambda x, y: (cx + (x - 512) * k, cy + (y - 512) * k)
    a, b, c = pt(372, 630), pt(498, 540), pt(628, 412)
    star = pt(700, 330)
    s = []
    if shadow:
        s.append(f'<ellipse cx="{cx}" cy="{cy + r * 1.02}" rx="{r * 0.92}" ry="{r * 0.16}" fill="url(#{p}shadow)"/>')
    s.append(f'<circle cx="{cx}" cy="{cy}" r="{r}" fill="url(#{p}rim)"/>')
    s.append(f'<circle cx="{cx}" cy="{cy}" r="{r * 0.885}" fill="#0d453d" fill-opacity="0.22"/>')
    s.append(f'<circle cx="{cx}" cy="{cy + r * 0.012}" r="{r * 0.865}" fill="url(#{p}glass)"/>')
    # the rising path of progress
    s.append(f'<path d="M{a[0]:.1f},{a[1]:.1f} C{pt(420, 566)[0]:.1f},{pt(420, 566)[1]:.1f} {pt(450, 552)[0]:.1f},{pt(450, 552)[1]:.1f} {b[0]:.1f},{b[1]:.1f} '
             f'S{pt(592, 468)[0]:.1f},{pt(592, 468)[1]:.1f} {c[0]:.1f},{c[1]:.1f}" fill="none" stroke="url(#{p}node)" stroke-width="{30 * k:.1f}" stroke-linecap="round"/>')
    for (x, y), rr in ((a, 42), (b, 52)):
        s.append(f'<circle cx="{x:.1f}" cy="{y + 4 * k:.1f}" r="{rr * k:.1f}" fill="#0d453d" fill-opacity="0.25"/>')
        s.append(f'<circle cx="{x:.1f}" cy="{y:.1f}" r="{rr * k:.1f}" fill="url(#{p}node)"/>')
        s.append(f'<circle cx="{x - rr * 0.32 * k:.1f}" cy="{y - rr * 0.35 * k:.1f}" r="{rr * 0.28 * k:.1f}" fill="#ffffff" fill-opacity="0.45"/>')
    s.append(f'<circle cx="{c[0]:.1f}" cy="{c[1] + 5 * k:.1f}" r="{64 * k:.1f}" fill="#7a4e0c" fill-opacity="0.28"/>')
    s.append(f'<circle cx="{c[0]:.1f}" cy="{c[1]:.1f}" r="{64 * k:.1f}" fill="url(#{p}goldnode)"/>')
    s.append(f'<circle cx="{c[0] - 18 * k:.1f}" cy="{c[1] - 20 * k:.1f}" r="{15 * k:.1f}" fill="#ffffff" fill-opacity="0.75"/>')
    # the spark of clarity
    L, w = 62 * k, 13 * k
    x, y = star
    s.append(f'<path d="M{x},{y - L} Q{x + w * 0.35},{y - w * 0.35} {x + L},{y} Q{x + w * 0.35},{y + w * 0.35} {x},{y + L} '
             f'Q{x - w * 0.35},{y + w * 0.35} {x - L},{y} Q{x - w * 0.35},{y - w * 0.35} {x},{y - L}Z" fill="#fff6dd"/>')
    # specular highlight on the glass
    hx, hy = pt(410, 360)
    s.append(f'<ellipse cx="{hx:.1f}" cy="{hy:.1f}" rx="{125 * k:.1f}" ry="{58 * k:.1f}" transform="rotate(-32 {hx:.1f} {hy:.1f})" fill="url(#{p}spec)" opacity="0.85"/>')
    return "\n".join(s)


def tile(size=1024):
    return f'''<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 1024 1024" width="{size}" height="{size}">
<title>Thelivu</title>
{defs()}
<rect x="40" y="40" width="944" height="944" rx="214" fill="url(#tile)"/>
<rect x="40" y="40" width="944" height="470" rx="214" fill="url(#gloss)"/>
{lens(512, 492, 318)}
</svg>
'''


def adaptive_bg():
    return f'''<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 432 432" width="432" height="432">
{defs()}<rect width="432" height="432" fill="url(#tile)"/><rect width="432" height="200" fill="url(#gloss)"/>
</svg>
'''


def adaptive_fg():
    # Android keeps a 72 dp circle of the 108 dp layer visible: radius 144 px of 432.
    return f'''<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 432 432" width="432" height="432">
{defs()}{lens(216, 206, 128)}
</svg>
'''


def mono():
    k = 128 / 290.0
    cx, cy = 216, 206
    pt = lambda x, y: (cx + (x - 512) * k, cy + (y - 512) * k)
    a, b, c, st = pt(372, 630), pt(498, 540), pt(628, 412), pt(700, 330)
    return f'''<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 432 432" width="432" height="432">
<circle cx="{cx}" cy="{cy}" r="{128 * 0.94:.1f}" fill="none" stroke="#ffffff" stroke-width="{128 * 0.12:.1f}"/>
<path d="M{a[0]:.1f},{a[1]:.1f} Q{pt(450, 548)[0]:.1f},{pt(450, 548)[1]:.1f} {b[0]:.1f},{b[1]:.1f} T{c[0]:.1f},{c[1]:.1f}" fill="none" stroke="#ffffff" stroke-width="{30 * k:.1f}" stroke-linecap="round"/>
<circle cx="{a[0]:.1f}" cy="{a[1]:.1f}" r="{42 * k:.1f}" fill="#ffffff"/><circle cx="{b[0]:.1f}" cy="{b[1]:.1f}" r="{52 * k:.1f}" fill="#ffffff"/>
<circle cx="{c[0]:.1f}" cy="{c[1]:.1f}" r="{64 * k:.1f}" fill="#ffffff"/>
<path d="M{st[0]:.1f},{st[1] - 62 * k:.1f} L{st[0] + 13 * k:.1f},{st[1]:.1f} L{st[0]:.1f},{st[1] + 62 * k:.1f} L{st[0] - 13 * k:.1f},{st[1]:.1f}Z M{st[0] - 62 * k:.1f},{st[1]:.1f} L{st[0]:.1f},{st[1] - 13 * k:.1f} L{st[0] + 62 * k:.1f},{st[1]:.1f} L{st[0]:.1f},{st[1] + 13 * k:.1f}Z" fill="#ffffff"/>
</svg>
'''


def lockup(dark=False):
    ink, sub = ("#ffffff", "#cfe6df") if dark else ("#16302b", "#4f625d")
    bg = f'<rect width="1600" height="480" fill="{TEAL_DEEP}"/>' if dark else ""
    return f'''<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 1600 480" width="1600" height="480">
<title>Thelivu · தெளிவு</title>
{defs()}{bg}
<g transform="translate(40 40) scale(0.390625)">
<rect x="40" y="40" width="944" height="944" rx="214" fill="url(#tile)"/>
<rect x="40" y="40" width="944" height="470" rx="214" fill="url(#gloss)"/>
{lens(512, 492, 318)}
</g>
<text x="470" y="250" font-family="'Baloo 2', Mukta, 'Noto Sans', sans-serif" font-weight="700" font-size="190" fill="{ink}" letter-spacing="-2">Thelivu</text>
<text x="478" y="372" font-size="88" fill="{sub}"><tspan font-family="'Baloo Thambi 2', 'Noto Sans Tamil', sans-serif" font-weight="600">தெளிவு</tspan><tspan font-family="Mukta, 'Noto Sans', sans-serif" font-weight="400">&#160;· clarity, every day</tspan></text>
</svg>
'''


def store_feature():
    return f'''<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 1024 500" width="1024" height="500">
{defs()}
<rect width="1024" height="500" fill="url(#tile)"/><rect width="1024" height="220" fill="url(#gloss)"/>
{lens(250, 238, 165)}
<text x="470" y="230" font-family="'Baloo 2', Mukta, 'Noto Sans', sans-serif" font-weight="700" font-size="120" fill="#ffffff">Thelivu</text>
<text x="474" y="306" font-family="'Baloo Thambi 2', 'Noto Sans Tamil', sans-serif" font-weight="600" font-size="54" fill="#f6e7c8">தெளிவு</text>
<text x="474" y="366" font-family="Mukta, 'Noto Sans', sans-serif" font-size="30" fill="#d3eae4">Daily brain training,</text>
<text x="474" y="404" font-family="Mukta, 'Noto Sans', sans-serif" font-size="30" fill="#d3eae4">guided by your care team</text>
</svg>
'''


def splash():
    return f'''<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 1024 1024" width="1024" height="1024">
{defs()}{lens(512, 470, 300)}
</svg>
'''


def write(path, text):
    path.parent.mkdir(parents=True, exist_ok=True)
    path.write_text(text, encoding="utf-8")


def png(svg, out, w, h=None):
    subprocess.run(["rsvg-convert", "-w", str(w), "-h", str(h or w), "-o", str(out), str(svg)], check=True)


if __name__ == "__main__":
    write(DOCS / "thelivu-mark.svg", tile())
    write(DOCS / "thelivu-lockup.svg", lockup())
    write(DOCS / "thelivu-lockup-dark.svg", lockup(True))
    write(DOCS / "play-feature-graphic.svg", store_feature())
    write(APP / "icon.svg", tile())
    write(BRAND / "icon.svg", tile())
    write(BRAND / "icon_fg.svg", adaptive_fg())
    write(BRAND / "icon_bg.svg", adaptive_bg())
    write(BRAND / "icon_mono.svg", mono())
    write(BRAND / "splash.svg", splash())
    write(PORTAL / "icon.svg", tile())
    png(BRAND / "icon.svg", BRAND / "icon_192.png", 192)
    png(BRAND / "icon_fg.svg", BRAND / "icon_fg_432.png", 432)
    png(BRAND / "icon_bg.svg", BRAND / "icon_bg_432.png", 432)
    png(BRAND / "icon_mono.svg", BRAND / "icon_mono_432.png", 432)
    png(BRAND / "splash.svg", BRAND / "splash.png", 512)
    png(BRAND / "icon.svg", BRAND / "logo_256.png", 256)
    png(DOCS / "thelivu-mark.svg", DOCS / "play-icon-512.png", 512)
    png(DOCS / "thelivu-mark.svg", PORTAL / "apple-touch-icon.png", 180)
    png(DOCS / "thelivu-lockup.svg", DOCS / "thelivu-lockup.png", 1600, 480)
    png(DOCS / "thelivu-lockup-dark.svg", DOCS / "thelivu-lockup-dark.png", 1600, 480)
    png(DOCS / "play-feature-graphic.svg", DOCS / "play-feature-graphic.png", 1024, 500)
    print("logo written")
