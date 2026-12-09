# THL-SPEC-D7 · Domain 7, Social cognition: task specifications

| | |
| --- | --- |
| Source | Client document, 1 Dec 2026, §7 (`docs/client/`) |
| Rules applied | THL-DES-001 C1–C13; ADR-0008; ADR-0009 |
| Status | Built, SDK 1.1, module version 1.0.0 |
| Claims | Training prototypes. Not validated assessments, not MCCB tests (in particular not the MSCEIT), no efficacy claim. |

The client's design principle for this domain:

- use contextualised, culturally appropriate material;
- separate observable cues from interpretations;
- acknowledge uncertainty;
- recognise that social-cognitive tasks also recruit language and executive skills.

All three tasks are content-driven. The text (names, places, conventions) is local to Tamil Nadu and North India, and every item exists in English, Tamil and Hindi.

| Task | Content builder | Items |
| --- | --- | --- |
| 7.A | `tools/content/build_emotion_context.py` | 10 emotional + 4 neutral situations |
| 7.B | `tools/content/build_what_they_mean.py` | 19 exchanges |
| 7.C | `tools/content/build_another_explanation.py` | 6 situations |

Content tests check every string in every language and the scoring rules of every item.

Strategy prompts are proposed by Thelivu (CLIENT?-5).

---

## 7.A Read the Emotion in Context · `d7_emotion_context`

| Field | Specification |
| --- | --- |
| Primary target | Emotion perception and understanding |
| Secondary demands | Reading the situation and what was said; judging one's own confidence |
| Trial structure | One moment per trial, 10 per block. Each moment shows three cues: the context (what is happening), what the person says (shown, and spoken by the phone voice), with the tone of voice described in words, and their face. Choose a feeling: happy, sad, angry, worried, surprised, or "Not enough information". Then say how sure you are. |
| Faces | Real photographs from `res://assets/media/faces/<emotion>_<strong|subtle>_<n>` are used when present. Until a licensed face set is chosen (CLIENT?-3: research face databases such as an Indian face set, with licence), the app draws a face with matching parameters (brows, eyes, mouth), in Indian skin tones. Dropping photos into that folder needs no code change. |
| Difficulty (one variable) | `cues`: clear (congruent, full-strength face) → subtle (face at 40%, milder words and tone) → mixed (the face shows a different feeling; context and voice agree, and the answer follows those two) → insufficient (about half the moments are neutral, and "Not enough information" is the right answer). |
| Design boundary | "A facial expression alone is not definitive evidence": at the mixed level the face is outvoted, and the feedback says so. |
| Measures | `accuracy_supported_items`, `not_enough_info_used_correctly` / `not_enough_info_items`, `not_enough_info_used_when_supported`, confidence counts, `accuracy_when_sure` (calibration). |
| Strategy prompt (proposed) | "Did checking the situation and the voice, not just the face, help you?" |
| Transfer | With consent, watch a short TV-serial scene with the therapist; pause, name a character's feeling and the cues; compare notes. |

## 7.B What Might They Mean? · `d7_what_they_mean`

| Field | Specification |
| --- | --- |
| Primary target | Understanding intentions and nonliteral communication |
| Secondary demands | Reading short sentences (also spoken); language comprehension |
| Trial structure | One exchange per trial, 8 per block. Show the context and what the person says. Step 1: what do they mean? Step 2: which words told you? (Tap the phrase chunks; this measures cue identification.) |
| Difficulty (one variable) | `kind`: explicit statements ("Can you please pass me the salt?") → indirect requests, offers and refusals ("It's getting a bit cold in here", by an open window) → meaning that depends on the situation ("My legs are tired today", said by an elderly man standing by your bus seat) → several plausible meanings ("Maybe some other time": busy, or a polite no). At the last level the patient marks every possible meaning, and can mark "I would ask them what they mean", which counts as recognising ambiguity. |
| Design boundary | No sarcasm at any level. Conventions are local, for example the host's "It's already ten o'clock!" or the shopkeeper's "Do you have anything smaller?". |
| Measures | `interpretation_accuracy`, `cue_identification`, `recognised_ambiguity_would_ask` / `ambiguous_items`. |
| Strategy prompt (proposed) | "Did thinking about the situation help you understand what they meant?" |
| Transfer | Role-play everyday exchanges with the therapist and practise clarifying questions ("Do you mean another day would be better?"). |

## 7.C Consider Another Explanation · `d7_another_explanation`

| Field | Specification |
| --- | --- |
| Primary target | Flexible social attribution |
| Secondary demands | Reading; language and executive skills (weighing evidence) |
| Situations | A neighbour does not wave back, a cousin replies only "OK", people laugh in a tea shop, a friend does not turn up, a shopkeeper serves someone else first, a group member moves her chair. Each comes with two stated facts. |
| Difficulty (one variable) | `step`: **choose** every explanation that could be true → **generate**: a first thought, then at least two more, or one more plus your own typed idea → **weigh**: sort statements into "seen or heard" and "a guess", then choose ways to find out more → **update**: choose, then news arrives, and decide which explanations fit now. |
| Scoring | Considering alternatives counts: at least two (or three) explanations that fit the facts, and none that a stated fact rules out. Which fitting explanations are chosen does not matter, welcome or unwelcome. The client measures "not agreement with a predetermined benign explanation", so the unwelcome one ("he is upset with me") is accepted until news rules it out. Updating means keeping at least one explanation that fits the news and dropping those it rules out. |
| Design boundary | Emotionally safe, fictional situations. Legitimate concerns are never framed as errors: feedback says "several explanations fit", never "you were wrong to think he was upset". |
| Measures | `plausible_alternatives_per_situation`, `explanations_against_the_facts` (evidence use), `fact_vs_guess_accuracy`, `useful_ways_to_find_out`, `unhelpful_ways_picked`, `updates_ok` / `updates_n`, `own_ideas`. |
| Strategy prompt (proposed) | "Did asking 'what else could explain it?' change how you saw the situation?" |
| Transfer | Therapist-supported reflection on a small, low-stakes or made-up moment: what was seen versus guessed, two or three explanations, one way to find out. |
