# THL-BRAND-001 · The Thelivu logo

![Thelivu lockup](thelivu-lockup.png)

## The idea

**Thelivu (தெளிவு) means clarity.** The mark is a glass lens of clarity on a deep teal tile, rimmed in turmeric gold. Inside the lens, three connected points rise like steps of progress, from small to large; the last one is gold and sparkles. It says what the app is for — steady practice that makes thinking clearer — without a brain, a pill or anything clinical.

It looks three-dimensional (glass, bevel, soft shadow, highlights) but uses gradients only, no SVG filters. It therefore renders the same in Godot, every browser, Android launchers and print.

## Colours

| Name | Hex | Use |
|---|---|---|
| Teal (light, brand, deep) | `#2b9483` · `#1e7568` · `#0d453d` | Tile, path, nodes; also the app's main colour (`Ui.TEAL`) |
| Turmeric (light, brand, deep) | `#f6cf7c` · `#d49a33` · `#a86f17` | Lens rim, the last node; the app's accent (`Ui.TURMERIC`) |
| Mint glass | `#e8f4f0` | Inside the lens; the app's background (`Ui.MIST`) |

The logo uses the app's existing palette, so the icon, the app and the portal look like one family.

## Files (all made by `tools/brand/make_logo.py`; edit the script, never the outputs)

| File | Where it is used |
|---|---|
| `thelivu-mark.svg` | Master mark (1024 px tile) |
| `thelivu-lockup.svg/.png`, `-dark` | Mark with the wordmark, for documents, slides and the website |
| `play-icon-512.png`, `play-feature-graphic.png` | Google Play listing (512 px icon, 1024 × 500 feature graphic) |
| `apps/patient-app/icon.svg` | Godot project icon; the web demo's favicon and home-screen icon |
| `apps/patient-app/assets/brand/icon_192.png`, `icon_fg_432.png`, `icon_bg_432.png`, `icon_mono_432.png` | Android launcher: legacy, adaptive foreground and background, Android 13 themed (monochrome) |
| `apps/patient-app/assets/brand/splash.png` | Splash screen while the app loads |
| `apps/patient-app/assets/brand/logo_256.png` | Language and sign-in screens (`Ui.logo()`) |
| `apps/clinic-portal/public/icon.svg`, `apple-touch-icon.png` | Portal sidebar, sign-in page, browser tab, iPhone home screen |

## Rules

- Keep clear space of at least a quarter of the tile's width around the mark.
- Smallest size: 24 px on screen. Below 32 px the inner path simplifies visually but the gold ring stays recognisable.
- Don't recolour, stretch, rotate or add effects. On dark backgrounds use the tile as it is or the dark lockup.
- The wordmark is set in Baloo 2 (Latin) and Baloo Thambi 2 (Tamil), the app's own fonts (SIL Open Font Licence).
- Trademark: register the name and the mark before launch (GAP-REGISTER G-158).
