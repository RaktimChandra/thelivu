# Accessibility checks (THL-A11Y-001)

What was checked, how, and what is still open. Updated December 2026 (app 0.3.5,
portal 0.4.4).

## 1. Colour blindness (GAP G-017): automated, every commit

**What:** `tools/a11y/colour_check.py`, part of `tools/check.sh` and CI.

- **Text contrast.** Every text-on-background pair in the patient app and the
  portal is measured against WCAG 2.2 AA (4.5:1, large text 3:1). All 28 pairs
  pass; the lowest is slate on its pale background in the portal (4.87:1).
- **Colour as information in games.** For each game, every pair of its colours is
  run through simulations of protanopia, deuteranopia and tritanopia (Machado et
  al. 2009, full severity). A pair that looks clearly different to most people
  but alike to a colour-blind person fails the check, unless the game is listed in
  `tools/a11y/colour_allowed.json` with what carries the answer instead.

**Result:** 19 of 21 games use no colour pair that collapses. Two do, and in both
the colour does not carry the answer:

| Game | What collapses | Why it is acceptable |
|---|---|---|
| Find it on the shelf | blue/green and red/brown items | The target always differs from a distractor by shape or by label symbol; colour never decides alone. |
| Where did I put it | pastel compartment colours | Each compartment also has its own mark and fixed place. A colour-blind patient gets one cue fewer at the "distinct" level. **For the study team:** note this when interpreting that level. |

The portal's status words (paid, overdue, on/off) are always written, never shown
as colour alone.

## 2. Screen readers and TalkBack (GAP G-016)

**The limit, plainly:** the patient app is built with Godot 4.5, whose
screen-reader support (AccessKit) works on Windows, macOS and Linux but **not yet
on Android**. TalkBack cannot read the app on a phone today, whatever labels the
app has. Nothing in this repository can change that; it depends on a future
Godot release.

**What the app does instead:**

- **"Read buttons aloud"** (Settings, off by default): the app speaks each
  button's name with the phone's own voice when it is tapped or selected. It stays
  quiet during a game's play, where the game speaks for itself and the words can
  be the task.
- **Voice instructions** (on by default) already read every game's instructions.
- **Every button has a name.** `tests/test_access.gd` opens every screen and
  every game (instructions and first trial) and fails if any button a patient can
  press has no name. Three games had drawn buttons without one (find it on the
  shelf, find the sign, household problem); they now say "Item 3" or the
  option's text. The names are also given to Godot as accessibility names, so
  they reach TalkBack as soon as Godot supports it, and desktop screen readers now.

**The portal** is a normal web page: it works with TalkBack in Chrome, NVDA and
VoiceOver. Forms have labels, alerts use `role="alert"`/`role="status"`, and the
automated acceptance tests find controls by their accessible names.

## 3. Still open (needs people or a phone)

| Check | Who | When |
|---|---|---|
| A patient with low vision tries the app with "Read buttons aloud" and the largest text | Clinical team | First phone pilot (docs/testing/PHONE-TEST-PLAN.md) |
| A colour-blind person plays "Find it on the shelf" and "Where did I put it" | Anyone colour-blind (about 1 in 12 men) | Same pilot |
| TalkBack on a phone, once Godot adds Android screen-reader support | Engineering | When Godot ships it; re-run `tests/test_access.gd` first |
| Portal with NVDA or VoiceOver by a screen-reader user | Owner | Before selling to a second clinic |
| Whether severe visual impairment should exclude a patient | Clinical (G-153) | Before enrolment |
