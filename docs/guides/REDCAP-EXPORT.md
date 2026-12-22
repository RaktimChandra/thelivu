# Sending training data to REDCap

**For:** the study's data manager and the service owner. **Since:** API 2.20 (G-091).

Thelivu can give the study's REDCap project one row per participant per training week: how many answers each participant gave in each of the seven areas, the share correct, the typical response time and the highest level reached. The rows come from the same research export as the JSON one, so the same rules hold: only participants whose latest **research** consent is granted, pseudonyms only (never names, Thelivu IDs or dates of birth), practice left out, the small-numbers check (G-116), and a record of who received which participants' data (G-115).

## Once: create the forms in REDCap

1. In REDCap, open the project. Under **Project Setup**, switch on **Repeating instruments and events**.
2. Download the dictionary (owner account):
   `GET /v1/research/redcap-dictionary` → `thelivu-redcap-dictionary.csv`
3. In REDCap: **Dictionary → Upload**, choose the file, and commit. This creates two forms: **participant** (pseudonym, study arm) and **weekly_training**.
4. Under **Repeating instruments**, mark **weekly_training** as repeating.

## Each time: export and import

1. Export (owner account), with the person who will receive it:
   `GET /v1/research/trials?purpose=research&since=2027-01-01&recipient=Study%20statistician&format=redcap`
2. **More than one page?** One answer holds up to `limit` rows (10,000 by default, at most 50,000), always as whole participants. If the answer has the header `X-Thelivu-Next: P-…`, ask again with `&after=P-…` added, and repeat until that header is gone; import every file. The JSON version says the same in `next` and `complete`. Each page is recorded as its own export.
3. If the answer carries the header `X-Thelivu-Disclosure: review`, read the JSON version's `disclosure` warnings before sharing (small groups can identify people).
4. In REDCap: **Data Import Tool → CSV**, upload the file. Existing rows are updated, not duplicated: the pseudonym and the week number identify each row.

## What the columns mean

| Column | Meaning |
|---|---|
| `record_id` | The participant's pseudonym (the same in every export) |
| `study_arm` | The arm, when the export is not blinded |
| `week` / `redcap_repeat_instance` | Training week: 1 = the participant's first 7 days |
| `att_`, `spd_`, `wm_`, `vrb_`, `vis_`, `rsn_`, `soc_` | Attention, speed of processing, working memory, verbal learning, visual learning, reasoning and problem solving, social cognition |
| `…_trials` | Answers in the week (practice left out) |
| `…_accuracy` | Percent correct, of scored answers |
| `…_rt_median` | Median response time of correct scored answers, in milliseconds |
| `…_level_max` | The highest level played in the week |

**For the clinical team to decide:** whether these weekly measures are the ones the analysis plan needs (a different grouping, or adding the standardised assessments, is a small change). One export returns at most 50,000 answers; use `since` to export in parts if needed.
