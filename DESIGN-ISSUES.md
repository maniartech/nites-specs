# NITES 2.0 — Open Design Issues

Issues in the **2.0 design**, tracked for sequential resolution.
Distinct from [REVIEW.md](REVIEW.md), which tracks defects in **1.0**.
Decisions already settled are in [DECISIONS.md](DECISIONS.md).

IDs are stable (`DI-nn`). Do not renumber.

---

## ▶ RESUME HERE

> **Superseded (2026-12-06).** This tracker is closed; the current resume anchor is in REVIEW-2.0.md. The specification is the paper in
> `contents/`, now **NITES 1.0, Draft, December 2026**, and the decisions taken after this
> file closed are in [REVIEW-2.0.md](REVIEW-2.0.md) (summary: DECISIONS.md DEC-40). Names
> used below that later changed: "1.0" here means the 2024 draft and "2.0" means NITES 1.0;
> `hu` is now `hg`; `kitchen` is now `shorttime`; `z`/`o` rungs, the `k` week family and
> error codes E1 to E8 are as in the paper.

**Current state (2026-09-26):** Locked today — **reading ignores capitals** for all names;
**`aa` writes `PM`** exactly as 1.0 did (no `au`, no lowercase modifier); **English only**
in v1, with other languages to be added later **only additively** (DESIGN.md §10, which now
lists what a language pack contains and three known needs for later). DI-22 and DI-30 fixed.

With `aa` back to its 1.0 spelling, **`.000` is now the only silently-changing layout**
between 1.0 and 2.0.

DESIGN.md, the generator and the vectors are consistent — verified: all values match.

**DI-02 fixed (2026-09-27).** DECISIONS.md is reconciled: 38 decisions, three marked
superseded in place, twelve new, no dangling references. DI-05 decided: a migration guide
for gotime users, no tool.

**2026-10-29 — design is closed.** DI-07, 08, 13, 14, 28, 29, 31 fixed (DEC-39): rung table
is normative in DESIGN.md §4; `http` is intrinsic; A6 scope sentence added; `yyyb` and `qqu`
are errors; era stays reserved; `qqqq` stays `1st quarter`.

**Phase 3 — the paper (started 2026-10-29).** Design committed as `98b5f81`; commits are
allowed again. `contents/` is being rewritten from DESIGN.md, one commit per chapter, each
finished chapter sent to the author for review. Chapter files are zero-padded (`00.`, `01.`)
so both build scripts order them identically; `#` = chapter, `##` = section, deeper headings
become bold text.

| Chapter | Files | Status |
|---|---|---|
| 1 Intro — abstract, purpose, scope, background | `contents/1.intro/` | **Done** |
| 2 Language — claims, axioms, ladder + rung table, date/time/zone, modifiers, literals, grammar, errors, not expressible, parsing, locale, named layouts | `contents/2.nites/` | **Done** |
| 3 Conformance — instants, vectors, changes from 1.0, migration | `contents/3.conformance/` | **Done** |
| 4 References | `contents/4.finalization/` | **Done** |
| Retire duplicates: delete `misc/other/*`, README → short index, banner DESIGN.md as superseded design record (DI-27, P-01, B-01) | | **Done** |
| Version 2.0 in `misc/metadata.md` and `.env` (B-08); full build check | | **Done** — docx built; PDF needs Word (`build.ps1`) |

**2026-10-29, later.** Terms and Security considerations sections added; REVIEW.md
resolutions filled for 53 findings. `scripts/build.sh` runs end to end and produced the
root `NITES_Specification_2.0.0.docx`. Still open in REVIEW.md: I-01..I-07 (gotime sync),
P-02 and DI-26 (vectors in CI), B-02/03/06/07/10 (build toolchain), E-01 (strftime ↔ Go ↔
LDML ↔ NITES conversion tables — a strong adoption lever for the paper).

**2026-11-04 - independent review of the paper done.** 78 findings with a recommended fix each in [REVIEW-2.0.md](REVIEW-2.0.md): wrong worked examples (one inside the vectors), the hh:mm pasted-pattern hole (R-10), an overclaimed migration story (R-11), and parse semantics too loose for two implementers to agree (group C).

**Next action:** work through REVIEW-2.0.md group B with the author, R-10 first; then A, C-H. Resume from REVIEW-2.0.md's own anchor.


## Severity

| Level | Meaning |
|---|---|
| **Critical** | A published artefact states something the design no longer says. |
| **High** | Blocks implementation, or a claim in the spec is not true as written. |
| **Medium** | A real gap; two implementers could diverge. |
| **Low** | Clarity or completeness. |

**Status:** `Open` · `In progress` · `Fixed` · `Deferred`

---

## Summary

### A. Published artefacts now contradict the design

| ID | Issue | Severity | Status |
|---|---|---|---|
| DI-01 | DESIGN.md contradicts the design in five places | Critical | **Fixed** |
| DI-02 | DECISIONS.md has three superseded decisions | Critical | **Fixed** |
| DI-03 | Committed `conformance/` is stale against the working vectors | High | **Fixed** |

### B. Open decisions — need the author

| ID | Issue | Severity | Status |
|---|---|---|---|
| DI-04 | 12-hour parsing with no am/pm marker | High | **Fixed** — no transformation applied |
| DI-05 | Is the 1.0→2.0 linter a required deliverable? | High | **Decided** — migration guide, no tool |
| DI-06 | `hhhh` is the most verbose token and the commonest case | Medium | **Fixed** — `hu` |
| DI-07 | Era specifier: define, or keep `e` reserved? | Low | **Fixed — `e` stays reserved** |
| DI-08 | `qqqq` — `1st quarter` or `Quarter 1`? | Low | **Fixed — stays `1st quarter`** |

### C. Claims that are no longer true as written

| ID | Issue | Severity | Status |
|---|---|---|---|
| DI-09 | "Repetition is width" now has four exceptions | High | **Fixed** — restated; three exceptions |
| DI-10 | `t` ordinals are width-agnostic | Medium | **Fixed** — stated as exception 3 |
| DI-11 | `yy` is only conditionally round-trippable | Medium | **Fixed** |
| DI-12 | Rung-1 uppercase is unexpressible | Low | **Fixed** — noted at am/pm rung 1 |
| DI-13 | `qqqq` overlaps `qt` | Low | **Fixed — noted; kept with DI-08** |

### D. Specification gaps

| ID | Issue | Severity | Status |
|---|---|---|---|
| DI-14 | No normative rung table | High | **Fixed — rung table in §4** |
| DI-15 | No modifier validity matrix; well-formed dead cells exist | High | **Fixed** — matrix + blank-pad rule |
| DI-16 | Fields absent from a parse layout have no defined default | Medium | **Fixed** |
| DI-17 | Leap seconds undefined | Low | **Fixed** |
| DI-18 | Non-ASCII letters undefined | Low | **Fixed** |
| DI-19 | Empty brackets `[]` undefined | Low | **Fixed** |
| DI-20 | `w` derived-field status not stated in the parse rules | Low | **Fixed** |

### E. Migration hazards

| ID | Issue | Severity | Status |
|---|---|---|---|
| DI-21 | `.000` silently becomes a literal | High | Documented in §15; needs DI-05 |
| DI-22 | `aa` flips case from 1.0 | Low | **Fixed** — `aa` writes `PM`, as in 1.0 |
| DI-23 | No 1.0→2.0 mapping table exists yet | High | **Fixed** — DESIGN.md §15 |

### F. Conformance and tooling

| ID | Issue | Severity | Status |
|---|---|---|---|
| DI-24 | `vv` parsing requires a tz database | Medium | Open |
| DI-25 | Two reference instants are required; not yet normative | Medium | **Fixed** |
| DI-26 | Vectors are not wired into CI | Medium | Open |
| DI-27 | There are now five copies of the specifier tables | High | **Fixed** — one normative copy in `contents/`; DESIGN.md is a bannered design record |
| DI-28 | `yyyb` is legal but not demonstrable by either instant | Low | **Fixed — `yyyb` is an error** |
| DI-29 | `http`'s UTC conversion is not expressible in its definition | Medium | **Fixed — `http` is intrinsic** |
| DI-30 | Input case-sensitivity for name-valued tokens is unspecified | High | **Fixed** — names read in any case |
| DI-31 | A6's scope does not distinguish token meaning from layout well-formedness | Medium | **Fixed — A6 scope sentence added** |

---

# A. Published artefacts contradict the design

## DI-01 · DESIGN.md contradicts the design in five places

**Severity:** Critical · **Status:** **Fixed — DESIGN.md rewritten and verified against the vectors**

DESIGN.md was committed (`9820b34`) before five reversals were agreed. As published it
is wrong about:

| DESIGN.md says | Agreed design |
|---|---|
| `hh` is the 24-hour clock | `hh` is the **12-hour** clock; `hhh`/`hhhh` are the 24-clock, unpadded and padded |
| `g`/`gg` are the 12-hour clock | `g` does not exist |
| `ddd`/`dddd` are the weekday | the **`w` family** is the weekday; `ddd` is an error |
| `a` is `pm`, `au` is `PM` | `aa` is `pm`, `au` is `PM`; rung 1 is reserved |
| modifiers **append** (`mmmu`, `iib`, `aau`) | modifiers **replace the last character** (`mmu`, `ib`, `au`) |

Sections affected: §1, §3, §3a, §4, §5, §6, §7, §11, §12, §13, §16.

**Fix.** Regenerate §4, §11 and §12 from the working vectors, and hand-edit the prose in
§3/§3a (the ladder statement), §6 (field letters — drop `g`, restore `w`), §7 (error
examples), §13 (the change table) and §16 (open questions).

**Nothing else should be written until this is done** — every other document cites
DESIGN.md.

---

## DI-02 · DECISIONS.md has three superseded decisions

**Severity:** Critical · **Status:** **Fixed** (2026-09-27) — DEC-12, DEC-13, DEC-17 marked superseded in place; DEC-27 to DEC-38 added; reversal table and Open list updated

| Decision | Status |
|---|---|
| **DEC-12** `ddd`/`dddd` are the weekday, no separate weekday letter | **Superseded** — the `w` family is the weekday |
| **DEC-13** `hh` is 24-hour, `g`/`gg` is 12-hour | **Superseded** — `hh` is 12-hour, `hhh`/`hhhh` are the 24-clock |
| **DEC-17** modifiers are trailing (append) | **Superseded** — modifiers replace the last character |

Three more entries need adding, since they were agreed after the file was written: the
am/pm rungs, the `c` compact-fraction modifier, and the replace-last modifier rule.

**Fix.** Mark the three as superseded *in place* with the reason — do not delete them;
the reversal history is the most useful part of the file. Add the new entries. Extend the
"Decisions reversed during design" table, which should now have eight rows.

**Note the pattern worth recording:** four of the five reversals were driven by the same
argument — *preserving 1.0 spellings removes silent-migration traps*. That is a stronger
rationale than familiarity and belongs in DECISIONS.md explicitly.

---

## DI-03 · Committed `conformance/` is stale

**Severity:** High · **Status:** **Fixed — generator and vectors synced**

The committed vectors describe the pre-reversal language: they contain `g`/`gg`, `ddd`
as weekday, bare `a`, appended modifiers, and no secondary instant. The working
generator is correct and self-consistent.

**Fix.** Copy the working generator and vectors in, confirm `gofmt`/`go vet` clean, and
re-verify every value in DESIGN.md against them.

---

# B. Open decisions

## DI-04 · 12-hour parsing with no am/pm marker

**Severity:** High · **Status:** **Fixed** — the author must be explicit

`hh:ii` parsing `05:09` — is that 05:09 or 17:09? The string carries no information, so
the parser must either guess or refuse.

**This is now more pressing than when first raised.** With `hh` restored to the 12-hour
clock (DI-01), `hh:ii` is the layout people will write by default, so parse layouts will
hit this constantly rather than rarely.

- **Author's stated preference:** assume AM.
- **Reviewer's recommendation:** legal for formatting (a wall-clock display is
  legitimate), compile error when parsing. The machinery already exists — it is how
  format-only specifiers are handled.

**The concern with assume-AM**, recorded once and not to be re-litigated: it is silently
wrong for half of all inputs, produces no signal, and round-trips cleanly so nothing
downstream can detect it. That is the same failure shape as 1.0's `z` (REVIEW.md
**N-01**), which was classified Critical and removed. It also sits awkwardly beside
making `hhh` a hard error for being a mere typo.

**Decision (2026-09-14).** Neither guess nor reject: **an absent marker means no
transformation is applied.**

- `hh:ii` accepts hours 1–12 and takes the value as written when no marker is present, so
  `12:05` parses to `12:05`. With `aa` present the marker transforms the hour
  (`12:05 AM` → `00:05`).
- `hu:ii` accepts 0–23. A marker alongside it is derived and must agree, so `13:09 am`
  fails.

So `hh:ii` and `hu:ii` parse identically for hours 1–12 and differ only in what they
**accept** — `hh:ii` rejects `17:09`, since 17 is not a 12-hour reading. Choosing the
12-hour layout asserts something about the input and the parser checks it.

Two earlier positions were withdrawn: the author's "assume AM" (silently wrong half the
time), and the reviewer's "compile error" — the latter rested on a misreading of *"when
user don't write it, ignore it"*, which meant ignore the **marker**, not require one. There
is nothing ambiguous to reject: the value is simply read as written.

---

## DI-05 · Is the 1.0→2.0 linter a required deliverable?

**Severity:** High · **Status:** **Decided** — migration guide, no tool

Some 1.0 layouts are valid 2.0 layouts with different meanings, so the language's
loud-failure guarantee cannot catch them (see DI-21, DI-22). A mechanical linter is the
only thing that can.

Four of six such traps were eliminated by the reversals in DI-01. Two remain, and one of
them (`.000`) silently produces wrong data.

**Options.** Required deliverable alongside the spec; or documented as a migration table
only (DI-23) and left to implementations.

**Recommendation:** required. A clean-slate break without mechanical migration support
puts the cost on every user rather than once on the spec.

**Decision (2026-09-26).** **No checking tool.** Instead, a **written migration guide for
gotime users**, from NITES 1.x layouts to 2.x. The guide must give the silent case — digit
runs like `.000` — the most prominent place, since the language itself cannot catch it.

Now that `aa` is unchanged (DI-22), `.000` is the *only* silent change, which is what makes
a guide sufficient: one well-flagged warning does the job a tool would have done.

The guide is written when gotime syncs to 2.0 (DEC-02), not before.

---

## DI-06 · `hhhh` is the most verbose token and the commonest case

**Severity:** Medium · **Status:** **Fixed — resolved by `hu`**

With `hh` as the 12-hour clock, 24-hour time needs four characters, and 24-hour is what
most machine-readable formats use:

```
iso      yyyy-mm-dd[T]hhhh:ii:ssz
sql      yyyy-mm-dd hhhh:ii:ss
compact  yyyymmddhhhhiiss
```

`compact` in particular is hard to read.

**Mitigation already in place:** DEC-26 — these are named layouts precisely so the
verbosity stays out of application code.

**Alternative if it is judged too costly:** define only `hhh` as the 24-clock (padded),
leaving `hhhh` an error. Shortens ISO by one character but drops the unpadded 24-hour
form and diverges from gotime v2, which already implements `hhhh` as 24-hour.

**Recommendation:** accept as-is. The current split is the only one under which *both*
1.0's spec (`hhh`) and 1.0's implementation (`hhhh`) remain valid, which resolves
REVIEW.md **I-02** rather than picking a side.

**Decision:** Recommendation taken (DEC-39).

---

## DI-07 · Era specifier

**Severity:** Low · **Status:** **Fixed** — `e` stays reserved

`e` is reserved and no era specifier is defined. Negative years format with a leading
`-` under proleptic Gregorian with astronomical numbering.

**Recommendation:** keep reserved for v1. BC dates are rare and the reservation costs
nothing.

**Decision:** Recommendation taken (DEC-39).

---

## DI-08 · `qqqq` — `1st quarter` or `Quarter 1`?

**Severity:** Low · **Status:** **Fixed** — stays `1st quarter`

`1st quarter` is LDML's en-US value, so it stays aligned if names later delegate to CLDR
(DEC-23). But it is the only full name that is not a proper noun, and it duplicates the
ordinal logic that `qt` already provides (DI-13).

**Recommendation:** keep `1st quarter`, for the CLDR alignment.

**Decision:** Recommendation taken (DEC-39).

---

# C. Claims no longer true as written

## DI-09 · "Repetition is width" now has four exceptions

**Severity:** High · **Status:** **Fixed — restated as *the rung selects the form*; three exceptions**

The rule as stated in DESIGN.md §4 is contradicted by:

1. Rungs 3–4 are **names** for month, weekday and quarter.
2. `yy` **truncates** rather than padding.
3. `t` ordinals are **width-agnostic** — `dt` is 2 characters and emits `14th` (DI-10).
4. Hours: rungs 3–4 are the **24-clock**, not widths — `hhh` is 3 characters and emits
   `17`.

**Fix — restate rather than footnote:**

> The rung selects which **form** of the unit you get. For most units the forms are
> widths; for units with names, rungs 3 and 4 are the short and full name; for the hour,
> rungs 3 and 4 are the 24-hour clock.

Vaguer, but true, and it preserves hackability: one ladder per unit, learned once, with
errors that teach the ladder when a guess misses. Claiming one rule and footnoting it
four times is worse than stating the real rule.

Requires the normative rung table in DI-14 to carry the detail.

---

## DI-10 · `t` ordinals are width-agnostic

**Severity:** Medium · **Status:** **Fixed — stated as exception 3 in §3a**

`dt` is two characters but emits `14th` (four), or `1st` (three) on the 1st. Ordinals are
variable-width by nature. Consequently `t` is defined only at rung 2, and `ddt` — rung 3
— is an error, so the rung number carries no information for ordinals.

**Fix.** State it explicitly in the modifier matrix (DI-15). Not fixable in the design;
giving ordinals their own letter would be worse.

---

## DI-11 · `yy` is only conditionally round-trippable

**Severity:** Medium · **Status:** **Fixed — qualified in §9**

The round-trip guarantee in §9 is unqualified, but `yy` truncates: it round-trips only
within the century window 1969–2068 (DEC-22). Outside it, the guarantee is false.

**Fix.** List `yy` as conditionally round-trippable and state the condition.

---

## DI-12 · Rung-1 uppercase is unexpressible

**Severity:** Low · **Status:** **Fixed — noted at am/pm rung 1 in §4**

Under replace-last, a modifier consumes a character, so a rung-1 token cannot carry one.
Currently harmless — no rung-1 form produces letters — but it would block a narrow am/pm
form (`p`/`P`) if one were ever added at rung 1 (DI-07 territory).

**Fix.** Note the constraint so a future narrow form is not designed into a slot that
cannot express case.

---

## DI-13 · `qqqq` overlaps `qt`

**Severity:** Low · **Status:** **Fixed** — noted; kept with DI-08

`qqqq` → `1st quarter` and `qt` → `1st` both produce English ordinals, from different
mechanisms. Harmless redundancy, but the ordinal rule now lives in two places, which
matters for the locale hook (DEC-23).

**Fix.** Resolve with DI-08; if `qqqq` becomes `Quarter 1` the overlap disappears.

---

# D. Specification gaps

## DI-14 · No normative rung table

**Severity:** High · **Status:** **Fixed** — rung table in §4

§4 says "each unit declares which rungs it uses" but never tabulates them, so the
"unused rung" error (§7) cannot be implemented consistently. Two implementers would
diverge on `yyy`, `ddd`, `jj`, `hhhhh`, `qqqqq`.

**Fix.** One normative table: unit × rung → form, or *error*. This is also what DI-09's
restatement needs to lean on.

---

## DI-15 · No modifier validity matrix; well-formed dead cells exist

**Severity:** High · **Status:** **Fixed — modifier matrix plus blank-pad legality rule in §4**

Which (unit, rung, modifier) triples are legal is undefined. Concretely:

- `yb` is well-formed — year, rung 2, blank-pad — but year rung 2 is always exactly two
  digits, so padding can never apply. Should error.
- `zu`, `vu`, `ou` — uppercase on zone tokens, which are already uppercase or numeric.
- `ffb` — blank-padding a fraction.
- `ddt` — ordinal at rung 3, which for day does not exist (DI-10).

**Fix.** One normative matrix, with each illegal cell erroring and naming the reason.

---

## DI-16 · Fields absent from a parse layout have no defined default

**Severity:** Medium · **Status:** **Fixed — defaults pinned in §9**

Parsing `14:30` with `hhhh:ii` yields what date? Undefined.

**Recommendation.** Year 1, month 1, day 1, 00:00:00.000000000, UTC. Implementations MAY
offer a parse-in-location variant. Pin it, because an unpinned default is how the same
string becomes different instants in different languages — the failure DEC-22 exists to
prevent.

---

## DI-17 · Leap seconds undefined

**Severity:** Low · **Status:** **Fixed — leap seconds rejected, §9**

Is `:60` accepted on input? ISO 8601 permits it; most libraries reject it.

**Recommendation.** Reject, and state it.

---

## DI-18 · Non-ASCII letters undefined

**Severity:** Low · **Status:** **Fixed — only ASCII a–z are specifier letters, §6**

Is `à` a letter needing brackets, or a literal?

**Recommendation.** Only ASCII `a`–`z` are specifier letters; every other character,
including non-ASCII letters, is literal. International literal text then needs no
brackets, which is a small win worth stating.

---

## DI-19 · Empty brackets `[]` undefined

**Severity:** Low · **Status:** **Fixed — legal, emits nothing, §5**

`[]` emits nothing. Is it legal?

**Recommendation.** Legal, and documented as the explicit separator for two runs of the
same letter — which no-split (DEC-07) otherwise makes unwritable. `mm[]m` is the only way
to place a padded month immediately before an unpadded one.

---

## DI-20 · `w` derived-field status not stated in the parse rules

**Severity:** Low · **Status:** **Fixed — derived-field list updated, §9**

§9 lists derived fields but was written when the weekday lived on `ddd`. With the `w`
family restored, the weekday is `w` and cannot determine a date; on input it validates
for consistency only.

**Fix.** Update the derived-field list.

---

# E. Migration hazards

## DI-21 · `.000` silently becomes a literal

**Severity:** High · **Status:** Documented in DESIGN.md §15; closure depends on DI-05

In 1.0, `0` was a fractional-second digit, so `hh:ii:ss.000` emitted milliseconds. In 2.0
digits are always literal (DEC-15), so the same layout emits a literal `000` — silently,
with no error, producing a timestamp whose fraction is always zero.

**Not fixable in the language.** Freeing digits to be literal was deliberate and is worth
keeping. This is the strongest argument for DI-05.

**Fix.** The most prominent warning in the gotime migration guide (DI-05), plus the migration table (DI-23).

---

## DI-22 · `aa` flips case from 1.0

**Severity:** Low · **Status:** **Fixed** — `aa` writes `PM` exactly as 1.0 did, so there is no flip

1.0: `aa` → `PM`. 2.0: `aa` → `pm`, with `au` → `PM`. Silent, but cosmetic — no
timestamp is wrong, only its casing.

**Fix.** Resolved — see DI-30; `aa` is unchanged from 1.0.

---

## DI-23 · No 1.0→2.0 mapping table exists yet

**Severity:** High · **Status:** **Fixed — DESIGN.md §15** · **Related:** REVIEW.md **E-01**, **D-08**

REVIEW.md **D-08** notes that 1.0's Scope promises "Backward Compatibility", which DEC-01
abandons — so that promise is now actively false, not merely undefined.

**Fix.** A normative migration table, token by token, marking each as unchanged, changed
loudly (errors), or **changed silently** — the third category being the one that
justifies DI-05.

---

# F. Conformance and tooling

## DI-24 · `vv` parsing requires a tz database

**Severity:** Medium · **Status:** Open

`vv` (IANA identifier) is the only round-trippable zone form, but parsing one requires
tzdata. An implementation without it cannot conform.

**Fix.** Resolve via conformance levels (REVIEW.md **D-09**): zone-identifier parsing
belongs in a level above Core.

---

## DI-25 · Two reference instants are required; not yet normative

**Severity:** Medium · **Status:** **Fixed — both instants normative, §11**

Neither instant alone is sufficient, and this should be stated as a property rather than
left to look like an accident:

- **Primary** `2026-03-14T17:09:26.535897932+05:30` separates the clocks —
  `h`→`5` versus `hhh`→`17`.
- **Secondary** `2026-02-05T06:07:08+05:30` separates 24-hour padding —
  `hhh`→`6` versus `hhhh`→`06`.

A morning instant cannot separate the clocks (both read `6`); an afternoon one cannot show
24-hour padding (always ≥ 13). Every field of the secondary instant is a single digit, so
padding and blank-padding are observable throughout.

**Fix.** Promote both to normative in §11, with this rationale.

---

## DI-26 · Vectors are not wired into CI

**Severity:** Medium · **Status:** Open · **Related:** REVIEW.md **P-02**

`vectors.json` exists and is generated rather than hand-written, but nothing runs it.
The checks that DESIGN.md matches it have been ad-hoc.

**Fix.** A CI job that regenerates the vectors, fails on any diff, and asserts every
table in DESIGN.md against them.

---

## DI-27 · There are now five copies of the specifier tables

**Severity:** High · **Status:** **Fixed** (2026-10-29) — `misc/other/*` deleted, README.md hand-written, DESIGN.md bannered as a design record; `contents/` is the one normative copy · **Related:** REVIEW.md **P-01**, **B-01**

`contents/2.nites/`, `misc/other/6.formats.md`, `misc/other/nites copy.md`, `README.md`
(generated but committed) and now DESIGN.md.

DESIGN.md is generated-consistent with the vectors; the other four describe 1.0 and
disagree with it and with each other. The design work made P-01 worse, not better.

**Fix.** Sequenced after DI-01: delete the `misc/other/` copies, rewrite `contents/`
from DESIGN.md, and resolve `README.md` under REVIEW.md **B-01**.

---

## DI-28 · `yyyb` is legal but not demonstrable

**Severity:** Low · **Status:** **Fixed** — `yyyb` is an error

The blank-pad rule (§4) makes `yyyb` legal — year 999 would render `" 999"` rather than
`"0999"`. Neither reference instant can show it, since both are 2026, so the conformance
suite cannot catch an implementation that gets it wrong.

**Options.** Add a pre-1000 instant to the suite; or declare years under 1000 out of scope
and make `yyyb` an error.

**Recommendation.** Declare them out of scope. A third reference instant costs more than
the case is worth, and years under 1000 raise calendar questions (§14) that v1 does not
want.

---

## DI-29 · `http`'s UTC conversion is not expressible in its own definition

**Severity:** Medium · **Status:** **Fixed** — `http` is intrinsic

§12 claims every named layout is "written in NITES itself so it is checkable". That is
false for `http`: its definition is `www, dd mmm yyyy hu:ii:ss [GMT]`, but it also
converts the instant to UTC before formatting, which no part of that string says. The
conversion lives in a sentence of prose underneath — exactly the prose-definition defect
that made 1.0's registry unusable (REVIEW.md **D-01**).

It is also the only named layout whose behaviour is not a pure function of its definition,
which sits awkwardly beside **A6**: tokens are local and context-free, yet this layout has
a hidden non-local step.

**Options.**

1. **Mark `http` intrinsic**, like `isoweekdate` and `unix`. Honest, and needs no new
   syntax. The registry then has two kinds of entry, which it already does.
2. **Add a zone-conversion specifier** so the layout can say it — e.g. a token meaning
   "render in UTC". Expressible, but spends a letter on a rare need and lets any layout
   silently change the instant's zone.
3. Leave the prose exception and soften §12's claim.

**Recommendation.** Option 1. `http` is a fixed wire format; nobody needs to vary it.

---

## DI-30 · Input case-sensitivity for name-valued tokens is unspecified

**Severity:** High · **Status:** **Fixed** (2026-09-26)

**Decision (2026-09-26).** Names are **read in any case** and **written in canonical case**.
`aa` writes `PM` (as 1.0 did) and reads `PM`, `pm`, `Pm`; `mmm` writes `Mar` and reads
`MAR`, `Mar`, `mar`. No `au` and no lowercase modifier in v1 — both would add surface for
little gain and can be added later without breaking anything. Names are read by longest
match. This also removed DI-22. Localization was locked at the same time: English only in
v1, other languages added later and only additively (DESIGN.md §10).

A2 says *layouts* fold to lower case. Nothing says anything about the **input** being
parsed. So it is undefined whether `aa` matches `AM`, whether `mmm` matches `MAR` or
`mar`, and whether `au` matches `pm`.

Shape-matching (§9) plus A6 imply the strict reading — a token matches exactly what it
would have produced, so `aa` matches `pm`/`am`, `au` matches `PM`/`AM`, `mmm` matches
`Mar`, `mmu` matches `MAR`. That is consistent and checkable, but it is nowhere stated,
and it will surprise anyone parsing real-world data where casing is inconsistent.

This matters more than it looks: `12:05 PM` parsed with `hh:ii aa` would **fail** under the
strict reading, because `aa` produces lowercase. That is a very easy trap.

**Options.** Strict (a token matches only its own output); case-insensitive on input for
name-valued tokens only; or case-insensitive input generally.

**Recommendation.** Case-insensitive matching for name-valued tokens on input, stated
explicitly. It preserves A6 (the token still decides alone, it just compares loosely) and
avoids a trap that would otherwise hit almost every real parsing task. Formatting is
unaffected — output casing is still exactly what the token specifies.

---

## DI-31 · A6's scope does not distinguish token meaning from layout well-formedness

**Severity:** Medium · **Status:** **Fixed** — A6 scope sentence added

A6 says no token's meaning depends on what else the layout contains. Read literally, that
appears to forbid the **ambiguous adjacency** check (§7 error 7), which is inherently a
statement about two neighbouring tokens.

It does not, in fact: adjacency is a *compile-time well-formedness* check that rejects the
layout, and it never changes what `m` or `d` mean. But the axiom does not say so, and an
implementer could reasonably read A6 as ruling the check out.

**Fix.** One sentence in A6: it governs token **semantics**, not layout well-formedness.
Compile-time checks may inspect the whole layout; nothing at format or parse time may.
