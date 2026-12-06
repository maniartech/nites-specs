# NITES 2.0 paper — Review findings and recommendations

Independent review of the 2.0 paper in `contents/`, done 2026-11-04 by two reviewers who had
not seen the design discussion: one reading as a library author (*could two implementers
build the same thing from this?*), one as a technical editor (*is it accurate, well argued
and publishable?*). Every Blocker and High finding was then verified against the files by
hand; the values of the reference instants were recomputed independently and are correct.

Distinct from [REVIEW.md](REVIEW.md) (the 1.0 audit) and [DESIGN-ISSUES.md](DESIGN-ISSUES.md)
(design-phase issues). IDs are stable (`R-nn`). Do not renumber. File references are
relative to `contents/` unless they name another folder.

**Verdict of both reviewers, which I share:** not publishable yet. The core idea is sound and
clearly argued in places: case-insensitive picture layouts, runs that are never split, loud
compile errors, a named registry. But the paper currently (1) contains wrong worked examples,
one of them inside the "computed" conformance vectors; (2) overclaims that only one layout
changes meaning silently from 1.0; (3) makes a headline promise, *never wrong output*, that
the most common pasted pattern in the world (`yyyy-MM-dd HH:mm:ss`) breaks without an error;
and (4) leaves parsing, the adjacency rule, case folding, named-layout selection and error
identity too loose for two implementers to agree.

---

## ▶ RESUME HERE

**State (2026-12-06, end of day):** The review is **applied**. Every finding R-01 to R-78
is Fixed in `contents/`, `conformance/` and the built docx, except R-20's study, which is
Deferred by decision (natural and intuitive are stated as design goals; the study is future
work). The paper is now **NITES 1.0, Draft, December 2026**
(`NITES_Specification_1.0.0-draft.2026-12.docx`). `conformance/check.py` cross-checks the
Go generator against the independent Python implementation and every example in the paper:
352 vector checks, 212 paper checks, 0 failures.

Where applying a recommended fix exposed a conflict, the fix was adjusted; each adjustment is
listed under **Deviations from recommended fixes** below, with its reason. None changes a
decision the author took.

**Next action:** (1) the author reads the docx end to end; (2) PDF via `scripts/build.ps1`
(needs Word); (3) move gotime to NITES 1.0; (4) design and run the guess-the-output study
(R-20), then finalize NITES 1.0.

### Deviations from recommended fixes

| Finding | Recommended | Applied | Why |
|---|---|---|---|
| R-31 | validate the day against a leap year, but default the year to 1 | default year **0** (and week-year 0) | year 0 is a leap year in the proleptic, astronomical calendar the paper adopts, so one rule does both jobs; year 1 would let `02-29` resolve to a date that does not exist |
| R-28 | compile error when two different tokens share a unit | **agreement rule**: both may appear; on input their values must agree | a compile error forbids harmless layouts such as `mmm (mm)`, and the agreement rule gives the same safety on input; the value never differs |
| R-30 | `yyyy` reads an optional `-` and 4 or more digits | optional `-` and **exactly 4** digits; wider years still format | keeps `yyyymmdd` readable without an adjacency error; round trip is promised for −9999 to 9999 only |
| R-37 | `vv` writes `Etc/GMT∓h` for whole-hour fixed offsets | `UTC` for UTC, extended offset for any other bare offset | `Etc/GMT` names invert the sign (`Etc/GMT-5` is +05:00), a trap the paper should not hand readers |
| R-77 | compile error for a layout with no fields | adopted as **E8** | listed because it adds an error code the grammar chapter did not have |

**Open concern (no decision needed now):** `kkkk` is the ISO week-year, a different quantity
from `k`/`kk` on the same letter. It is documented as the fourth exception to the width rule.
If readers stumble on it, the alternative is a separate letter (from the unassigned set).

**Severity:** Blocker = two implementers diverge or cannot implement · High = would embarrass
the paper or mislead a reader · Medium = a gap a careful implementer must guess at, or a
weakened argument · Low = polish.

**Status:** Open · Decided · Fixed · Deferred

---

## Recommended order of work, and why

1. **B first, because every other fix depends on it.** R-10 (the `hh:mm` hole) decides
   whether the compile-time checker gains a cross-token rule, which changes the grammar
   chapter, the error list, the axioms text and the vectors. R-12 to R-16 decide what the
   parser is; group C cannot be written until they are settled.
2. **A second, because it is cheap and it stops the paper lying.** Fix the generator, add a
   second oracle (R-73) so a wrong expectation cannot pass again, regenerate, re-check.
3. **C third: write the parse semantics properly.** This is the largest single piece of
   work and the one that makes independent implementations possible. It is best written as
   one chapter, *Parsing*, with a normative sub-section per token family.
4. **D and E together**, because both are about what the paper claims. Most are one-line
   corrections; the two High items (R-43, R-44) are a paragraph each.
5. **F, G, H last.** The worked example, quick reference and porting table (R-61) should be
   written after the semantics are final, or they will need rewriting.

**The three changes that most raise the paper's standing** (both reviewers, independently):
close or own the `hh:mm` hole and ship a porting table (R-10, R-61); fix every wrong fact and
example and cross-check the vectors with a second implementation (A, R-73); make the three
claims honestly testable or call two of them design goals (R-20, R-43).

---

## A. Wrong examples and vectors — mechanical fixes

**R-01 · Blocker.** `conformance/generate.go:159`; `2.nites/03.literals.md:18`;
`3.conformance/00.conformance.md:75`.
*Problem.* `hh[h] ii[m]` is given as `17h 09m`. `hh` is the 12-hour clock, so the correct
output is `05h 09m`. The generator builds the expectation with `t.Hour()` (24-hour).
*Why it matters.* An implementation that is correct by the rung table fails this vector; one
that passes it is wrong. It is also proof that "computed" vectors can be hand-written wrongly
(R-44, R-73).
*Fix.* Use the 12-hour value in the generator; regenerate; re-run the paper-vs-vectors check.
Then add the second oracle (R-73) so this class of error is caught mechanically.

**R-02 · High.** `2.nites/03.literals.md:17`.
*Problem.* `www, dd mmm yyyy hu:ii:ss [GMT]` is shown giving `… 11:39:26 GMT`. A plain
layout renders in the instant's own zone, so it gives `17:09:26 GMT`: a false GMT label.
*Why it matters.* This is exactly the mistake `http` exists to prevent, and the paper says so
three chapters later. A reader will copy this example.
*Fix.* Show `17:09:26 GMT` and add one sentence: *the label is a literal; nothing converts the
instant. For a real HTTP date use the `http` named layout.* That turns a wrong example into
the warning the reader needs.

**R-03 · Blocker.** `conformance/generate.go:142`; `vectors.json` `named_layouts.http`.
*Problem.* `http` is emitted with a plain `definition` and no `intrinsic` flag. A harness that
compiles the definition at the primary instant gets `17:09:26`, not the expected `11:39:26`.
*Fix.* Add `"intrinsic": true` to `http`, `isoweekdate`, `unix`, `epochmilli`; rename their
`definition` key to `shape` (or omit it). Document the vector schema in the generator header.

**R-04 · Blocker.** `conformance/generate.go:84–128`; `vectors.json` `format_only` flags.
*Problem.* `q`, `qq`, `qqq`, `qqqq`, `w`, `ww`, `www`, `wwww`, `wb`, `wwu`, `wwwu` are flagged
format-only; the paper says only `t`-tokens and `v` are. `qb` is not flagged but `wb` is.
*Fix.* Decide R-12, then make the flags match the paper exactly and add a test in the
generator that asserts the format-only set equals the paper's list.

**R-05 · Medium.** `2.nites/04.grammar.md:57`.
*Problem.* The `md` ambiguity example `712` is not ambiguous: 71 is not a month.
*Fix.* Use `111` (1 Nov or 11 Jan). The example should be one a reader cannot argue with.

**R-06 · High.** `2.nites/03.literals.md:55`.
*Problem.* "NITES sits in the Moment family" is false. In Moment and day.js `mm` is the minute,
`DD` the day, `dddd` the weekday and `w` the week of year. Only the `[...]` escape is shared.
*Fix.* Keep only the bracket-escape precedent: *Moment.js and day.js use `[...]` for literal
text.* Delete the family claim.

**R-07 · Low.** `2.nites/03.literals.md:10`. "Seven escapes to write one word" names no word.
*Fix.* Give the word (`\W\e\e\k\d\a\y`) or cut the sentence.

**R-08 · Low.** `2.nites/03.literals.md:24`. `20yy` hard-codes the century, which the paper
elsewhere refuses to do.
*Fix.* Use a harmless digit literal, e.g. `yyyy-mm-dd 00:00` or `[Q]q 2026`.

**R-09 · Medium.** `conformance/generate.go:6,231`; `vectors.json` `spec`.
*Problem.* The run instruction (`go run ./conformance` from the root) fails because `go.mod`
is in `conformance/`; `os.WriteFile` writes relative to the current directory and its error is
ignored; the spec string is still `NITES 2.0-draft`.
*Fix.* Instruction: `cd conformance && go run .`; write next to the source file using the
executable's directory or a flag; check the error; set the spec string to `NITES 2.0`.

---

## B. Design decisions — need the author

Taken in this order; each later item is easier once the earlier one is settled.

| ID | Decision needed | Status |
|---|---|---|
| R-10 | The `hh:mm` pasted-pattern hole: compile rule, own it, or both | Fixed; decided: (b) own it + porting table |
| R-11 | Migration: list `w`/`ww`, `o`, `z` as silent changes; gotime warning | Fixed; decided: list all four; `z` kept; `o`/`z` rungs swapped; new `k` week family |
| R-12 | Which tokens parse: `q`/`w` family as derived checks; `m` names determine | Fixed; decided: parseable; tolerant vs strict is implementation-defined (value never differs); lone quarter sets month |
| R-13 | `Compile` without a parse mode: format-only error at first `Parse` | Fixed; decided: principle P-1 - meaning normative; API, parse support and conformance class are the implementer's; values never differ |
| R-14 | Named layouts via a separate lookup, names case-insensitive | Fixed; decided: names used independently, never inside a layout; unique, case-insensitive, aliases included |
| R-15 | `rfc3339`: intrinsic, not an alias of `iso` | Fixed; decided: built-in; output = `iso`, input = full RFC 3339 grammar |
| R-16 | Adjacency rule restated in terms of digit-consuming tokens; `[]` does not separate | Fixed; decided: option 1 - variable-width number never followed by a number; `[]` does not separate |
| R-17 | `hu` as exception 4 with its mnemonic; unpadded 24-hour form absent, documented | Fixed; decided: `hu` renamed `hg`; `g` modifier = greater range, legal only on `h` |
| R-18 | `kitchen` matches Go (`5:09PM`) | Fixed; decided: renamed `shorttime` (`5:09 PM`); gotime may add `kitchen` as a library name |
| R-19 | Migration chapter normative; gotime guide is product docs | Fixed; decided: earlier text was a draft; paper becomes NITES 1.0; changes chapter informative |
| R-20 | Natural/intuitive: run the study, or call them design goals | Deferred (study); Decided: design goals now; study as future work, results in a later revision |

**R-10 · High · the `hh:mm` hole.** `1.intro/00.intro.md:5`; `2.nites/00.claims.md:15–19`;
`2.nites/01.axioms.md:22`.
*Problem.* Paste Java's canonical `yyyy-MM-dd HH:mm:ss`, or Excel's `yyyy-mm-dd hh:mm:ss`.
Both fold to `yyyy-mm-dd hh:mm:ss`, which compiles and produces `2026-03-14 05:03:26`: the
12-hour hour, then the *month* where the minute belongs, with no error.
*Why it matters.* The paper's headline promise is "never wrong output", and the single most
common date pattern in existence breaks it. The MM/mm bug class is not removed; it is moved
to the moment someone pastes an existing pattern, which is what every new user does first.
*Options.*
(a) **Compile-time rule.** Reject `mm` when it immediately follows an hour token and one
separator (`hh:mm`, `hu:mm`, `h.mm`), with the message *"`mm` after an hour is almost always
a minute; the minute is `ii`. If you meant the month, write `hh:[]mm`."* Reject `hh` in a
layout that also has `ii` but no `aa`? No: `hh:ii` without a marker is a legitimate 12-hour
display and is defined (05.parsing.md). Keep the rule to the `mm` case. A6 already permits
whole-layout *compile-time* checks, so no axiom changes.
(b) **Own it.** State plainly that pasted LDML and Excel patterns are silently wrong, and
ship a porting table (R-61).
(c) Both.
*Recommendation: (c).* The rule costs one compile check and catches the one pattern that
matters; it does not forbid `hh:mm` forever, since `hh:[]mm` still expresses it. The porting
table is needed regardless, because `HH` → `hu` cannot be caught by any rule. A4's spirit,
*silence is forbidden*, argues for the rule: the language already rejects `hhh` because it is
"the likeliest typo"; `hh:mm` is likelier still.

**Decision (2026-11-04): (b) own it; no compile rule.** Reasoning: `hh:mm` is a well-formed
layout with one clear meaning in NITES (hour, then month), and a rule that rejects a
well-formed layout because of what it means in *another* language is a heuristic, not a
grammar rule. Such a rule would have no principled stopping point (why `hh:mm` but not
`HH` → `hh`, `dd/mm` for US users, or `ss.sss`?), would need the `hh:[]mm` escape to be
taught, and would make the compiler's error list depend on foreign notations. NITES keeps its
compile errors to properties of NITES itself (unknown rungs, bad modifiers, unterminated
literals, no-split violations). The pasted-pattern risk is a porting concern and is handled
where porting is explained: the paper states plainly that patterns pasted from LDML, Java,
.NET or Excel are not NITES and may be silently wrong, and ships a porting table (R-61,
REVIEW.md E-01) whose first rows are `MM`/`mm` → `ii` and `HH` → `hu`. The headline claim is
reworded to what is actually guaranteed: a NITES layout never produces wrong output *for the
layout as written*. Status table: Decided.

**R-11 · High · "only one silent change" is false.** `3.conformance/02.migration.md:11,21`;
`3.conformance/01.changes.md:13,22`.
*Problem.* By the paper's own definition (*valid in both versions with different meanings*)
there are at least three more: 1.0 `w`/`ww` (week of year) still compile in 2.0 as the
weekday number (`11` → `06`); 1.0 `o` (`+05`) now gives `+05:30`; `z` changes from a literal
`Z` to the real offset. The migration chapter files `w`/`ww` under "changed loudly", but a
compiler cannot know the author's intent, so it does not fail.
*Recommendation.* Rewrite the migration classes honestly. "Changed silently" lists `.000`,
`w`/`ww`, `o`, `z`, each with its 1.0 and 2.0 output at the primary instant. Keep "behaviour
fixed, spelling kept" as a sub-heading of it for `o` and `z`, because the new output is the
correct one, but say that downstream consumers will see different text. For gotime v3,
recommend a one-release *deprecation warning* on `w`/`ww` (not an error: the tokens are
valid 2.0), which is the only practical way to make that change loud. Do not change the
2.0 language for this; the preserved-spelling policy was the right call, and this is its
known cost.

**Decision:** _in progress_, token by token (the author prefers the 1.0 meanings, so each is
re-examined rather than taken as settled).
- `z` (2026-11-04): **keep 2.0.** `Z` only when the offset is exactly zero. Reasoning: 1.0's
  unconditional `Z` labelled every non-UTC instant as UTC and parsed back cleanly, a silent
  5.5-hour error for IST; a literal `Z` is still available as `[Z]`.
- `o`/`oo` and `z`/`zz` (2026-11-04): **swap the two rungs so the ladder reads short to
  long; no hours-only form.** `o` → `+0530`, `oo` → `+05:30`; `z` → `Z` or `+0530`,
  `zz` → `Z` or `+05:30`. Reasoning: every other row of the rung table grows with the rung,
  and `+0530` is the shorter spelling, so rung 1 should be the basic form. Hours-only was
  examined and dropped: a fixed-shape `+05` silently loses the half hour for IST, Nepal,
  Iran and others (REVIEW.md N-02, Critical); a "compact" form that drops `:00` only when
  the minutes are zero was rejected because the author wants a fixed shape per token; and a
  format-time error for non-whole-hour zones was judged not worth a new failure mode. 1.0's
  `o` (`+05`) therefore stays removed, and migrating `o` remains a silent change to list.
  Knock-on edits: rung table and Zone table (02.specifiers.md), primary vector table
  (00.conformance.md), `iso`/`isomilli`/`isonano` definitions become `...zz`
  (07.named-layouts.md), `generate.go`, and DESIGN.md's tables.
- `w`/`ww` (2026-11-04): **keep the `w` family as the weekday and add an ISO week family
  on `k`.** `k` → `11` (week number, unpadded), `kk` → `06` (padded), `kkk` error,
  `kkkk` → `2026` (ISO week-year). Compile rule: a layout containing any `k` token MUST NOT
  contain a calendar-date token (`y`, `m`, `d`, `j`, `q` families); `w` may appear with
  either family. Reasoning: ISO 8601 pairs the week number with the *week-year*, and every
  major library that offers a week number also offers the week-year (strftime `%V`/`%G`,
  LDML `w`/`Y`, SQL `IW`/`IYYY`); week numbers are a daily requirement in European
  business (KW, ERP, logistics, payroll, retail calendars), so leaving them out is a real
  gap. The known bugs are week number beside the calendar year (`2024-W01` for
  30 Dec 2024) and week-year beside the calendar month (Java's `YYYY-MM-dd`); the compile
  rule makes both unwritable, which is DEC-05's "make the bug unrepresentable" applied
  to this family, and it replaces DEC-21's blanket removal. 1.0's `ww` is *not* restored,
  because that would make the `w` ladder two units (number = week, name = weekday) and break
  the rung rule the paper rests on; the `ww` migration stays a listed silent change with a
  gotime deprecation warning. Letter `k` chosen (mnemonic KW, Kalenderwoche; unassigned).
  Rendering (primary / secondary / 30 Dec 2025): `kkkk-[W]kk-w` → `2026-W11-6` /
  `2026-W06-4` / `2026-W01-2`; `kkkk[W]kkw` → `2026W116`; `[KW ]k` → `KW 11`;
  `kkkk[]kk` → `202611` (no-split rule: `kkkkkk` is an error); `yyyy-[W]kk` and
  `kkkk-mm-dd` are compile errors. Parsing: absent fields default to 1 (week-year 1, week 1,
  Monday), so `2026-W11` → 2026-03-09 and `2026` with `kkkk` → 2025-12-29; the week is
  range-checked against its week-year (`2025-W53` is a parse error, `2026-W53` is valid);
  in a week layout `w` determines the date, in a calendar layout it is only validated.
  `isoweekdate` is now definable as `kkkk-[W]kk-w` and stops being intrinsic. Knock-on
  edits: rung table, Date table and Reserved letters (02.specifiers.md; `k` leaves the
  unassigned list), grammar error list (04.grammar.md, new error "week and calendar fields
  in one layout"), parsing chapter (05.parsing.md: determining vs derived `w`, defaults,
  week range), named layouts (07.named-layouts.md), vectors (`generate.go`, add a 30 Dec
  2025 edge case), changes/migration chapters, DESIGN.md and DECISIONS.md (new DEC-40
  superseding DEC-21).

**Decision summary (2026-11-04): R-11 decided.** Migration chapter lists `.000`, `w`/`ww`,
`o`, `z` as silent changes with before/after output; gotime v3 warns on `w`/`ww` for one
release. Token meanings per the three bullets above. Status table: Decided.

**R-12 · Blocker · which tokens parse.** `2.nites/05.parsing.md:41`; vectors flags.
*Problem.* The paper says `q` and the `w` family parse as *derived* fields (validated, cannot
determine the date); the vectors say they are format-only. The same line also lists "the name
rungs of `m`" as derived, which is wrong: `dd mmm yyyy` must fix the month, or `http`,
`stamp` and `longdate` cannot parse.
*Recommendation.* Derived and parseable: `q`, `qq`, `qqq`, `qqqq`, `w`, `ww`, `www`, `wwww`
and their modifiers, plus a meridiem alongside `hu`. On input they are matched and then
checked against the resolved date; a mismatch is a parse error. Remove the `m` name rungs
from the list; they are ordinary determining fields. Reasoning: a layout with a weekday
in it is common (`http`, every email date) and parsing it must work; treating the weekday as
a check rather than a determinant is what every mature library does.

**Decision (2026-12-06): parseable and tolerant by default; strict is optional.** Not the
recommendation above: the author chose tolerance over rejection.
- **Derived fields are read, not enforced.** A weekday (`w` family in a calendar layout), a
  quarter (`q` family in a layout that has a month or day-of-year) and a meridiem beside
  `hu` MUST match a valid value of their rung in the right position; the value is then
  ignored if it disagrees with the resolved date or time. `Sun, 14 Mar 2026` parses as
  2026-03-14; `Q3 2026-03-14` parses as 2026-03-14; `17:09 AM` with `hu:ii aa` parses as
  17:09. `Xyz, 14 Mar 2026` is a parse error, because `Xyz` is not a weekday name.
- **Tolerant or strict is implementation-defined** (amended 2026-12-06, see below). An
  implementation MAY accept a disagreeing derived field or MAY reject it, MAY offer both,
  and MUST document which is its default.
- **A quarter with no month or day-of-year in the layout sets the month** to the quarter's
  first month: `qqq yyyy` reading `Q3 2026` gives 2026-07-01.
- **In a week layout `w` determines** (R-11), so no disagreement can arise.
- **Month names are determining fields** and leave the derived list; that line of
  05.parsing.md was a slip.
- The vectors' `format_only` flags on the `q` and `w` families are removed; vectors are
  added for each row above, including the tolerant mismatch cases.

Reasoning: the weekday, the quarter beside a month, and the marker beside a 24-hour hour are
redundant. The determining fields already fix the instant, so ignoring a disagreeing
redundant field guesses nothing and produces exactly what the determining fields say.
Real systems emit such dates, and rejecting them breaks interoperability over a field
nobody needed: RFC 9110 asks HTTP recipients to be robust in parsing, and C `strptime`,
Python and Go read the weekday without enforcing it. Java and .NET reject a mismatch, and
RFC 5322 says the weekday MUST match, which is why a strict parse is allowed for users who
want corrupted input caught (audit, finance). Format-only was rejected outright: it would
make `http`, `stamp` and every email date unparseable. Cost, accepted: a corrupted date
with an intact weekday passes by default. Wording to fix when applying: the parsing
chapter says derived fields are "validated for consistency"; it becomes "read, not
enforced", and the claims chapter must not say contradictory input is rejected. The
library behaviours cited here are from memory and MUST be verified against their
documentation and cited before they enter the paper. Status table: Decided.

**Amendment (2026-12-06): the default is left to the implementer.** The author's principle:
the specification fixes what a layout means and leaves library policy to the library.
Guardrail that keeps this safe: the two permitted behaviours differ only in *accept or
reject*, never in the value. If the input is accepted, the result MUST be exactly what the
determining fields give. So two conforming implementations can never return different
instants for the same input and layout; one may return an error where the other returns
the value. Still normative for all: an invalid name is an error; a lone quarter sets the
month; month names determine; `w` determines in a week layout. Vectors for the mismatch
cases carry the expected value and are tagged `accept_or_error`. The paper recommends
tolerance as the default for interoperability, as a SHOULD-free note, not a requirement.

**R-13 · Blocker · `Compile` has no parse mode.** `2.nites/04.grammar.md:58,67`;
`1.intro/01.purpose.md:28`.
*Problem.* Error 8 ("format-only specifier in a parsing layout") and the `vv` conformance
level need the compiler to know whether a layout will parse. `Compile("dd mmmm yyyy dt")`:
reject it (makes `t` unusable for formatting) or accept and fail later at `Parse`
(contradicts "every error is raised at compile").
*Recommendation.* `Compile` accepts every well-formed layout. A compiled layout carries a
flag *parseable*. Calling `Parse` on a non-parseable layout returns a defined error naming
the offending token; this is the one error the paper documents as raised after compile, and
the purpose chapter's sentence is amended to say "every error about the layout's *shape* is
raised at compile; whether it can parse is reported at the first parse". Reasoning: a mode
parameter doubles the API surface for a case that is rare, and a layout compiled once is
routinely used both ways.

**Decision (2026-12-06): the API shape is left to the implementer; the spec fixes only the
outcome.** Normative text: a layout containing a format-only token (`t`-modified tokens,
`v`) is well-formed and MUST format. It MUST NOT be parsed: an implementation MUST report
an error naming the token no later than the first attempt to parse with it, before any
input is consumed, and MUST NOT silently skip or guess. *When* the error is raised
(a separate parse-compile function, a flag on the compiled layout, or the first `Parse`
call) is implementation-defined. Reasoning: `Compile`/`MustCompile` in the paper is an
illustration of an error channel, not a mandated API; languages differ (Go returns errors,
Java throws, Rust has `Result`), and a spec that dictates function names over-reaches. The
contradiction is removed by amending two sentences: error 8 leaves the *compile* error
list and becomes a parse-side rule in 05.parsing.md, and the purpose chapter says every
error about a layout's *shape* is raised when the layout is compiled. The `vv`
conformance-level wording follows the same pattern. Status table: Decided.

**Amendment (2026-12-06): principle P-1, "NITES never interferes".** Stated by the author:
the specification defines what a layout *means*; how much of it a library supports, and
through what API, is the implementer's decision. This supersedes "MUST NOT be parsed"
above. Normative shape:
- **Formatting and parsing are separate conformance classes.** An implementation MAY be a
  formatter only, a parser only, or both, and conforms for the class it implements.
- **"Format-only" becomes "parse support optional".** For `t`-modified tokens, `v` and
  `vv`, an implementation MAY support parsing or not. One that does not MUST report an
  error naming the token no later than the first parse attempt, before input is consumed,
  and MUST NOT silently skip the token.
- **Guardrail, same as R-12: support may differ, values may not.** If ordinals are parsed,
  `14th` reads as 14. If `v` is parsed, the abbreviation is read as text and MUST NOT be
  the source of the offset, because `IST` is India, Israel and Ireland; the offset comes
  from `z`/`o`/`vv`, or from the default or the parse-in-location variant. So for one
  input and layout, conforming implementations return the same instant or an error, never
  two different instants.
- **Implementations MUST document** which class they implement, which optional tokens they
  parse, and their R-12 default.
- R-12's default (tolerant or strict) stays fully open: no SHOULD.
Reasoning: languages and runtimes differ (some ship no time-zone database, some want a
formatter in a few kilobytes, some can parse ordinals cheaply); a standard that forbids
what a library can do correctly, or demands what it cannot, gets ignored. The standard's
value is that a layout means one thing everywhere, and the guardrail preserves exactly
that. Knock-on edits: 02.specifiers.md (`v` and `t` rows say "parse support optional"),
04.grammar.md (error 8 leaves the compile list), 05.parsing.md (new sub-section "Optional
parse support"), 01.axioms.md:44 (drop the format-only example), 00.conformance.md
(conformance classes replace the single `vv` paragraph; vectors tagged by class and
`accept_or_error`), 01.changes.md:28.

**R-14 · Blocker · named-layout selection.** `2.nites/07.named-layouts.md`;
`1.intro/01.purpose.md:27`.
*Problem.* Every name is also a lexically possible layout: `iso` is `i`+`s`+`o`, giving
`926+05:30`; `sql` and `unix` contain unknown letters. Nothing says whether `Compile("iso")`
means the registry entry, whether names are case-insensitive, or how aliases resolve.
*Recommendation.* A separate entry point, stated abstractly: *implementations MUST expose
named layouts through a lookup distinct from compiling a layout string* (in Go, `Named("iso")`
or a typed constant). Names are matched case-insensitively (A2 applies to them too); aliases
resolve at lookup; an unknown name is an error naming the nearest registry entries. Reasoning:
a sigil such as `@iso` inside layout strings would make `@` the first special non-letter
character and break "every non-letter is literal"; a separate lookup keeps the layout
language untouched.

**Decision (2026-12-06): names are used on their own, never inside a layout string, and
names are unique.**
- **Independent use.** A named layout is selected by its name alone. A name is never
  embedded in, combined with, or recognised inside a layout string, and a layout string is
  never looked up as a name. So `iso` given as a layout string is minute, second, offset
  (`926+0530`); `iso` given as a name is the registry entry. There is no sigil and no
  "names win" rule. How a library exposes the selection (a function, constants, an enum) is
  the implementer's choice (P-1).
- **Unique.** Within the registry no two entries share a name, compared case-insensitively
  (A2), and this includes aliases: an alias is one more name for exactly one entry. An
  implementation MAY add its own names; they MUST NOT redefine or collide with a name
  defined by the specification. An unknown name is an error, never a fallback to
  interpreting the string as a layout.
Reasoning: a string that can be read two ways is the ambiguity NITES exists to remove; a
sigil such as `@iso` would make `@` the first special non-letter and break "every
non-letter is literal"; letting names win would let a future registry addition silently
change the meaning of an existing layout string. Uniqueness is what makes a name portable:
`iso` must mean the same entry in every library. Edits: 07.named-layouts.md gains a
"Selecting a named layout" section with these rules; 01.purpose.md:27 reworded. Status
table: Decided.

**R-15 · High · `rfc3339` alias.** `2.nites/07.named-layouts.md:26`.
*Problem.* `rfc3339` as an alias of `iso` rejects valid RFC 3339 input: optional fractional
seconds, lowercase `t` and `z` (RFC 3339 §5.6 note), second 60.
*Recommendation.* Make `rfc3339` intrinsic: on output identical to `iso`; on input it accepts
the RFC 3339 grammar (any fraction length, `t`/`T`, `z`/`Z`, offset forms). Drop the alias.
Reasoning: an alias that is wrong on input is worse than no alias, and RFC 3339 is the one
wire format every service parses; the paper's "no optional sections" rule is about *layouts*
and intrinsics are explicitly outside it.

**Decision (2026-12-06): `rfc3339` is a built-in (intrinsic) entry; the alias is dropped.**
On output it is identical to `iso` (`2026-03-14T17:09:26+05:30`). On input it accepts the
RFC 3339 `date-time` grammar: fraction absent or of any length, `Z`/`z` or a numeric offset,
`T`/`t` or a space as separator (RFC 3339 §5.6 note), any letter case. Reasoning: an alias
that rejects valid input is worse than no name; RFC 3339 is the de facto JSON date (JSON
Schema and OpenAPI `date-time` cite it, and the most common JSON timestamp, JavaScript's
`2026-03-14T11:39:26.535Z`, has a fraction `iso` rejects); intrinsic entries already exist
(`http`, `unix`), and the "no optional sections" rule governs layouts, not intrinsics. A
compound name such as `rfc3339iso` was considered and rejected: it repeats one meaning,
users search for the plain name, and numbers in names are easily mistyped. The registry
table shows the relation instead: same output as `iso`, wider input. Open detail for the
apply phase: second 60 (leap second) handling, which must follow the paper's existing
range rules; decide when writing the entry. JSON library behaviours cited in the
discussion are from memory and MUST be verified before they enter the paper. Edits:
07.named-layouts.md (new row, alias removed, note), vectors (input cases for each form).
Status table: Decided.

**R-16 · Blocker · adjacency and greedy parsing.** `2.nites/04.grammar.md:57`;
`2.nites/05.parsing.md:53,62`; `2.nites/03.literals.md:63`.
*Problem.* The rule bans only two *variable-width* fields side by side, so `dmm` compiles.
`dmm` formats 2026-03-01 as `103`; a greedy one-pass parser (the paper forbids backtracking)
reads `d` = 10, then `mm` sees one digit and fails, breaking the MUST round trip. The
variable-width set is never enumerated (`q`, `w`, `ffc`, `z`, negative `yyyy`, `vv`), and it
is unclear whether `[]` counts as "something between" (`m[]d`).
*Recommendation.* Replace the rule with one that is checkable per token pair: *a field that
consumes digits on input MUST NOT be immediately followed by another token that consumes
digits unless the first is fixed-width.* Fixed-width digit tokens: `yy`, `yyyy`, `qq`, `mm`,
`dd`, `ww`, `jjj`, `hh`, `hu`, `ii`, `ss`, `f`×n, `zz`, `oo`. Variable-width: every rung-1
numeric token, `b`-modified tokens, `ffc`, `z`, `o`. `[]` does not separate (it emits
nothing, so the output is still adjacent). `vv` is not a digit token but may contain `+`/`-`,
so `vv` followed by `z`/`o` is also rejected. Reasoning: the rule must guarantee that greedy
one-pass parsing round-trips, so it must be stated in terms of what the parser sees.

**Decision (2026-12-06): option 1, a complete adjacency rule.** The author first chose to
keep the current rule (option 3, on the view that fixing one glued-digit case exposes the
next) and then changed to option 1 after discussion. Normative rule, replacing compile
error 7: *a variable-width numeric field MUST NOT be immediately followed by another
numeric field.* Fixed-width fields may be followed by anything, so `yyyymmdd` and `mmd` are
legal; `md`, `m[]d` and `dmm` are errors.
- **The variable-width set is listed** so the rule is checkable: every rung-1 numeric
  token except `q` and `w` (always one digit), `k`, `b`-modified tokens, `ffc`, and `yyyy`
  for years outside 0-9999. `q`, `w`, `kk` and every rung-2+ numeric token are fixed.
- **`[]` does not separate.** It emits nothing, so `m[]d` prints the same `712` as `md`.
  It keeps its role of splitting same-letter runs (`mm[]m`, `kkkk[]kk`).
- **The round-trip promise stays whole.** Every layout that compiles and avoids the
  optional-parse tokens round-trips with a greedy one-pass parser.
Reasoning: the set of numeric tokens is small and fixed, so one rule covers every case and
nothing new can appear after it; the problem is not open-ended. Option 3 would have kept
"it formatted fine but would not parse back", which the background chapter lists as a
problem NITES solves. The cost is near zero: the forbidden layouts are ones nobody needs
(`ddmm` says what `dmm` says and reads back). Status table: Decided.

**R-17 · High · `hu` and the missing unpadded 24-hour form.** `2.nites/02.specifiers.md:38,83,125`;
`2.nites/01.axioms.md:46`.
*Problem.* `u` means uppercase everywhere except after `h`, where it selects the 24-hour
clock: a fourth, unlisted exception to A3, with no mnemonic given. And there is no unpadded
24-hour form, so `H:mm` (`6:07`) cannot be written; this is not listed among the known
asymmetries.
*Recommendation.* Keep `hu` (the decision record is clear on why) but be honest: list it as
exception 4 in the axioms chapter with its mnemonic (*`u` = universal time-of-day, the
24-hour clock*), and add the missing unpadded form to the known-asymmetries paragraph with
the workaround (`hub` is not available either; use `hu`). If the author wants the gap closed,
the only letter-preserving option is a modifier on `h` at rung 1, which conflicts with
"a modifier replaces the last letter" at rung 1; the asymmetry is the cheaper choice.

**Decision (2026-12-06): `hu` becomes `hg`; `g` is a new modifier, "greater range".**
Proposed by the author. `hg` is the 24-hour hour, padded (`06`, `17`). `g` is a fifth
modifier, legal only on `h` at rung 2. `u` now means uppercase everywhere, with no
exception. Reserved-letters note: `g` carries the general meaning *greater range than the
default*, so a future version MAY apply it elsewhere (expanded ISO 8601 years such as
`+012026` are the one plausible case) without a new letter; nothing beyond `hg` is defined
in this version. The two gaps stay and are documented as known asymmetries: there is no
unpadded 24-hour form (`6:07`), because a modifier replaces the last letter and `h` has
only one; and no blank-padded one, because a token carries at most one modifier.
Reasoning: each modifier gets exactly one meaning, which removes the unlisted fourth
exception to A3; the mnemonic "`u` = universal" was dropped because "universal time"
means UTC, so `hu` invited the misreading "hour in UTC"; `hg` keeps `h` visible, so the
layout still reads as an hour on sight (A1); a single-use modifier follows existing
precedent (`c` only on fractions, `t` only on day, month and quarter). Alternatives
rejected: keep `hu` (overloaded `u`, UTC confusion); `g` as its own letter (closes both
gaps but `gg:ii` does not read as an hour). Cost: NITES 2.0 has no users yet, so only
the paper changes. Knock-on edits: every `hu` in contents/ (rung table, Time table,
modifiers table, axioms exception list, grammar EBNF `modifier`, named layouts `iso`,
`isotime`, `isomilli`, `isonano`, `sql`, `compact`, `stamp`, `http`, `rfc3339`,
migration and changes chapters, all examples), `generate.go` and vectors, DESIGN.md,
DECISIONS.md (new DEC entry). 1.0 → 2.0 migration: 1.0 `hhh` → 2.0 `hg`. Status table:
Decided.

**R-18 · Medium · `kitchen`.** `2.nites/07.named-layouts.md:15`.
*Problem.* The name is borrowed from Go, but Go's `Kitchen` is `3:04PM` with no space; the
NITES entry gives `5:09 PM`.
*Recommendation.* Match Go (`h:iiaa` → `5:09PM`). Reasoning: a borrowed name should mean the
borrowed thing; the Go implementation is the reference one, and its users will expect the Go
output.

**Decision (2026-12-06): rename `kitchen` to `shorttime`, output `5:09 PM` (`h:ii aa`).**
Not the recommendation above, which was revised after a cross-language check. gotime MAY
add `kitchen` as its own library name meaning Go's `5:09PM` (R-14 allows library names
that do not collide with specification names). Reasoning: NITES is a standard for every
language and should not carry one language's folklore name; outside Go, a short clock
time is written with a space (.NET `t`, Java short time, JavaScript, Apple and Windows
clocks, style guides), so `5:09 PM` is what most developers expect, and the name now says
what the entry is; Go users keep the familiar name through gotime with the output Go
gives. Cross-language check of the rest of the registry (from memory; MUST be verified
before citing): only `kitchen` conflicted. Two entries get one clarifying sentence each
in 07.named-layouts.md: `unix` is epoch seconds, not Go's `UnixDate` string; `longdate`
(`March 14, 2026`) matches Java's long date and omits the weekday that .NET's long date
includes. Knock-on edits: 07.named-layouts.md, vectors, any mention of `kitchen` in
contents/. Status table: Decided.

**R-19 · Medium · which migration text is normative.** `1.intro/02.scope.md:29`;
`3.conformance/02.migration.md:3`.
*Recommendation.* The migration chapter is normative for the *language* (what changed and
how); the gotime guide is product documentation for *users of that library*. Say exactly that
in both places and drop "a separate guide accompanies" from Scope.

**Decision (2026-12-06): the earlier text was a draft; this paper is NITES 1.0, and
migration is informative only.** New fact from the author: the earlier NITES text was a
draft with suggestions, never a finalized standard. Consequences, all decided:
- **Version.** This paper is **NITES 1.0**, the first final version. The earlier text is
  "the 2024 draft". Every "NITES 2.0" in contents/ becomes "NITES 1.0"; every "NITES 1.0"
  that means the earlier text becomes "the draft"; metadata version `1.0`, `.env`
  `PROJECT_VERSION="1.0.0"`, output `NITES_Specification_1.0.0.docx`; DESIGN.md,
  DECISIONS.md and README.md follow. Review files keep their names (REVIEW-2.0.md is a
  historical label for this review).
- **Migration.** The paper has no normative migration chapter: nobody can be bound to
  upgrade from a draft. 02.migration.md and 01.changes.md merge into one informative
  chapter, "Changes from the draft", which keeps the change table, the reasons, and the
  list of spellings whose meaning changed (`.000`, `w`/`ww`, `o`, `z` per R-11). Upgrade
  steps for gotime users live in gotime's own guide, which links to that chapter; if they
  differ, the paper wins on what the language means.
- **Unchanged.** The R-11 policy of keeping draft spellings where possible stays, because
  gotime v2 users have layouts written against the draft.
Reasoning: calling the first final version 2.0 tells readers a final 1.0 existed and invites
"what was wrong with it?"; a normative migration path from a draft over-reaches and
conflicts with P-1 (the paper defines the language, each library documents its own upgrade).
Nothing is published yet, so the rename costs only edits. Status table: Decided.

**Amendment (2026-12-06): released as a dated draft first.** Requested by the author. The
paper is labelled **"NITES 1.0, Draft, December 2026"** until it is finalized, then the word
"Draft" and the date label are dropped and it becomes NITES 1.0. The body text says
"NITES 1.0" throughout from the start, so finalizing changes only the title page, the
version settings and the file name. Labels: metadata `version: "1.0 Draft (December 2026)"`;
`.env` `PROJECT_VERSION="1.0.0-draft.2026-12"`; output
`NITES_Specification_1.0.0-draft.2026-12.docx` (semantic-versioning pre-release form, so
it sorts before `1.0.0`). The earlier text stays "the 2024 draft". A later draft before
final, if needed, takes its month (for example `1.0.0-draft.2027-02`).

**R-20 · High · "testable" claims with no test.** `2.nites/00.claims.md:3,5`;
`1.intro/00.intro.md:5`.
*Problem.* Natural and intuitive are called testable; the conformance suite tests
implementations, not people. No protocol, metric or study exists.
*Recommendation.* Run the study (DECISIONS.md Open #3) and report it: N developers, M target
formats, first-guess success rate for NITES vs strftime, Go and LDML, with and without one
worked example shown first (the second condition is the hackability test). Until the study
exists, recast *natural* and *intuitive* as design goals with stated predictions, and keep
"testable" for hackability and for the conformance suite. Reasoning: a paper that promises a
test it never runs invites the obvious objection; a paper that reports even a small study
closes it.

**Decision (2026-12-06): option C, honest wording now, study later.** The paper calls
*natural* and *intuitive* **design goals**, each with a stated, checkable prediction, and
stops calling them testable or proven. *Hackable* stays a claim backed by the defined
rules and the conformance suite. The "guess the layout" study is named as planned future
work with its protocol (about ten target formats; NITES vs strftime, Go and Java; 20-30
developers; first-try success without docs, then again after one worked example, the
second round measuring hackability). Results are added in a later revision. Reasoning: a
paper that promises a test it never runs invites the obvious objection; recasting the two
claims costs a few sentences and does not block publishing; reporting even a small study
later would give NITES measured evidence no other layout language has. Edits:
00.claims.md, 00.intro.md (abstract), 01.purpose.md, and a "Future work" section; DECISIONS.md
Open #3 points here. Status table: Decided.

---

## C. Parse semantics — undefined behaviour

All Blocker unless marked. The recommended fix for the whole group is one normative
sub-section per token family in the parsing chapter, each stating: characters accepted,
minimum and maximum width, leading zeros and sign, case, and the error when it fails. The
individual recommendations below are the content of those sub-sections.

**R-21.** `01.axioms.md:22`; `04.grammar.md:5`. "Fold to lower case before tokenizing"
contradicts the examples, where `[T]` gives `T`. *Fix.* Folding applies to specifier letters
only. Bracketed text and bare literals, ASCII or not, keep their case on output and are
matched exactly on input (see R-35).

**R-22.** `04.grammar.md:5`. Folding is not stated as ASCII-only; Unicode lowercasing turns
`İ` into a minute specifier and `K` (Kelvin sign) into an unknown letter. *Fix.* State:
*only ASCII `A–Z` fold to `a–z`; every other code point is a literal and is never folded.*

**R-23.** Digits consumed per numeric token on input. *Fix.* Rung 1 accepts 1 to the unit's
maximum width (`d` 1–2, `j` 1–3, `yyyy` is rung 4 and exact) with leading zeros allowed;
rung 2 and above accept exactly the rung width. So `d` accepts `05` and `dd` rejects `5`.
Reasoning: rung 1 means "as written", and humans write `05`; rung 2 means "exactly two",
which is what makes `yyyymmdd` parseable.

**R-24.** Zone input. *Fix.* `z` accepts `Z`, `z`, `±hh:mm`; `zz` accepts `Z`, `z`, `±hhmm`;
`o`/`oo` accept only the numeric forms and reject `Z`; `-00:00` is accepted as UTC; hours
0–23, minutes 0–59 (reject `+25:00`, `+05:61`). Reasoning: `z` is the ISO designator and
ISO permits `Z`; `o` was defined as "never emits `Z`" so it should never read it.

**R-25.** `vv` input. *Fix.* `vv` consumes the longest run of `[A-Za-z0-9/_+-]` that is a
known identifier in the implementation's database, matched case-insensitively; unknown
identifiers are a parse error. If `z`/`o` appears in the same layout, the offset MUST agree
with the zone at that instant, else a parse error. Reasoning: both fields are evidence about
the same instant; silently preferring one hides corrupt input.

**R-26 · Major.** Fractions. *Fix.* Output truncates, never rounds (`fff` on .5358… is `535`);
state it. Input: `f`×n requires exactly n digits; `f`×n with `c` accepts 1 to n digits;
`0` is accepted. Round trip of `c`-modified tokens is guaranteed within the width.
Reasoning: truncation is what every library does for sub-second display, and rounding can
carry into the seconds field.

**R-27 · Major.** Blank-padded input. *Fix.* A `b`-modified token accepts the value with
leading spaces, leading zeros or neither, up to the rung width (` 5`, `05`, `5`). Reasoning:
blank padding exists for column alignment on output; being strict about it on input serves
no one.

**R-28.** Duplicate units in a layout (`mm[]m`, `yyyy yy`, `hh hu`). *Fix.* A compile-time
error unless the two tokens are identical; identical duplicates are allowed for formatting
only and are a parse-time error (R-13 style). Reasoning: two different renderings of one
unit cannot both be authoritative on input; rejecting at compile is the A4 answer.

**R-29.** Derived fields against defaulted fields. *Fix.* A derived field is validated only
against fields that were *present in the input*; `www hu:ii` on `Sat 10:00` parses, the
weekday is checked against nothing and discarded. `hu aa`: the meridiem MUST agree with the
24-hour value (`12 AM` is an error, `00 AM` is not). Reasoning: validating against a default
rejects inputs that are not wrong.
**Aligned with R-12 (2026-12-06).** The "meridiem MUST agree" sentence is replaced by
R-12's rule: a disagreeing `aa` beside `hg` is accepted or rejected by implementation
choice, and if accepted the value comes from `hg`. The rest of the fix stands: derived
fields are checked only against fields present in the input.

**R-30 · Major.** Year range. *Fix.* `yyyy` emits exactly four digits for 0–9999, a sign plus
four digits for negative years (`-0005`), and five or more digits for 10000+ (never
truncates). On input `yyyy` accepts an optional leading `-` and 4 or more digits; `+` is
rejected. `yy` with a negative year is a format-time error of the kind R-13 defines for
parse: it cannot happen at compile, so it is the second documented post-compile error.

**R-31 · Major.** Absent year defaults to 1, not a leap year, so `mm-dd` rejects `02-29`.
*Fix.* Validate the day-of-month against a leap year when the year is absent (year 2000 as
the validation year), and still default the resolved year to 1. Reasoning: an input without
a year carries no information about leap status; rejecting 29 Feb is a guess.

**R-32 · Major.** Hour 0 on the 12-hour clock. *Fix.* State: `h`/`hh` emit `12` for hours 0
and 12. Add 00:05 and 12:05 to the secondary vectors (R-72).

**R-33 · Major.** The en-US ordinal rule. *Fix.* State it: `st`/`nd`/`rd` for values ending
in 1, 2, 3 except 11, 12, 13; `th` otherwise. Add 11th, 12th, 13th, 21st, 22nd, 23rd to the
vectors.

**R-34 · Major.** `u` legality. *Fix.* A fixed list, not a data-dependent rule: `u` is legal
on `mmm`, `mmmm`, `www`, `wwww`, `qqqq`; an error everywhere else (including `qqq`, `v`, `vv`,
`aa`). Reasoning: the rung table is the single definition of what is legal; this belongs in
it as a column.

**R-35 · Major.** Literal case on input. *Fix.* Literal and bracketed text is matched
exactly, case included. Reasoning: literals are the author's text; case-insensitive *names*
are a locale matter and literals are not. (If R-15 makes `rfc3339` intrinsic, the lowercase
`t`/`z` case no longer needs the layout language to bend.)
**Decision (2026-12-06): case-insensitive, not the fix above.** Literal and bracketed text
is matched ignoring ASCII case on input, like names: `[T]` reads `T` or `t`, `[Week ]`
reads `week `. Output is unchanged; literals are written exactly as given. Reasoning: with
R-12's tolerance and names already case-insensitive, one rule now covers every letter in
the input, which is simpler to state and to learn; a literal's case carries no information
a date needs. Non-ASCII literal letters follow the same folding rule as names in a future
language pack; in this version, ASCII only.

**R-36 · Major.** Offsets with seconds (LMT `+05:53:28`). *Fix.* `z`, `zz`, `o`, `oo` emit
minutes precision, truncated; such instants are not round-trippable and the paper says so
in the round-trip section. Reasoning: no wire format carries offset seconds; ISO 8601 does
not.

**R-37 · Major.** `vv`/`v` for a fixed-offset or UTC zone. *Fix.* `vv` emits `UTC` for UTC
and `Etc/GMT∓h` only when the offset is a whole hour; otherwise the extended numeric offset
(`+05:30`), which is not an identifier and is not round-trippable through `vv`. `v` emits the
database abbreviation, or the numeric offset when the database has none. State that `v`
output depends on the database version.

**R-38 · Major.** Intrinsic layouts undefined. *Fix.* Give each intrinsic a normative
definition in the named-layouts chapter: `isoweekdate` = ISO 8601 extended week date,
`yyyy-Www-d`, year padded as `yyyy`; `unix` = decimal integer seconds since 1970-01-01T00:00:00Z,
sign allowed, no leading zeros, floor for pre-epoch; `epochmilli` likewise in milliseconds;
`http` = IMF-fixdate (RFC 9110 §5.6.7), always GMT, input accepted only in that form.

**R-39 · Major.** Round trip. *Fix.* Define "identifies the instant": a layout is
round-trippable iff it contains a year (`yyyy`, or `yy` within the window), a month and day
(or `jjj`), a 24-hour hour or a 12-hour hour with `aa`, minute, second, a fraction wide
enough for the instant, and a zone (`z`, `zz`, `o`, `oo`, or `vv`). Say that `hh:ii` without
`aa` and any layout without a zone are therefore not round-trippable, and mark `iso` as
round-tripping the instant but not the zone identity.

**R-40 · Major.** Error identity. *Fix.* Give each compile error a stable code (`E1`…`E8`,
plus the post-compile `P1` format-only, `P2` negative `yy`); state that the message MUST
include the code, the offending token and its character offset; when several errors exist,
report the leftmost. Resolve the overlaps: `ddu` is E5 (misapplied modifier; the rung exists
for the letter); a stray modifier letter not after a run is E4 (unknown letter); two
modifiers (`hub`) is E5. Add error vectors (R-72).

**R-41 · Minor.** EBNF gaps. *Fix.* Define `char`, replace `same-field-letter` with a prose
note that runs are maximal (EBNF cannot express it), and remove `[[`/`]]` from `literal` so
that the bracket rules live in one place (the positional table).

**R-42 · Minor.** "Fixed width" for zones; "never emits more than its rung width". *Fix.*
Say zone tokens are fixed *form*, not fixed width (`z` is 1 or 6 characters), and list `z`,
`vv` and signed years as the exceptions to the output-bound claim in the security section.

---

## D. Claims and argument

**R-43 · High.** `00.claims.md:39,45`. *Problem.* "One example plus one rule yields the rest"
covers rungs and modifiers only; 14 letters, 4 modifiers and `hu` must be memorised, and the
"horizontal" axis has no order to hack along. The chop-a-segment example (`hu:ii:ss` →
`hu:ii`) holds in every format language. *Fix.* State the claim's scope precisely: *given a
unit's letter, every form of that unit is derivable; the letters themselves are a short table
to learn once.* Replace the segment example with one that is specific to NITES (the modifier
axis: `dd` → `db` → `dt`).

**R-44 · High.** `00.conformance.md:3`; `00.intro.md:7`. *Problem.* "Computed, not
hand-written" overstates: the generator hand-writes one Go expression per vector, and
hard-codes `1st quarter`, `14th`, `a]b`. *Fix.* Say: *expected values are produced by a
generator built on Go's `time` package and cross-checked against an independent second
implementation* — and make that true (R-73).

**R-45 · Medium.** `01.axioms.md:3`. *Fix.* Drop "every rule follows from one of them" or add
a short table mapping each normative rule to an axiom, with "convention" as the honest entry
for the century window, defaults, leap seconds and strictness.

**R-46 · Medium.** `01.axioms.md:18`. *Fix.* Replace the assertion with the argument: optional
parts make a layout match several shapes, so one layout no longer determines one output
length or one parse; the cost is handled by intrinsics (R-15) and by trying two layouts.

**R-47 · Medium.** `01.axioms.md:46–52`; `02.specifiers.md:46`. *Fix.* Retitle "exceptions to
the width rule"; change "the only truncating specifier" to "the only truncating *date*
specifier; fractions truncate by definition".

**R-48 · Medium.** `00.claims.md:51` vs `01.changes.md:10`. *Fix.* Say "1.0's reference
implementation produced `7b` for `mb`" — the spec defined it, the implementation passed it
through (REVIEW.md I-03).

**R-49 · Medium.** `00.conformance.md:16–17`. *Fix.* State the true property: *no two fields
of the same width share a value except `yy`/`s` (26), and the secondary instant separates
those.* Change "every field is a single digit" to "every field that can be padded".

**R-50 · Medium.** `05.parsing.md:13`. *Fix.* Add: *this is the POSIX `strptime` and Go
window; it is fixed so that the same string parses identically everywhere. It will need a
new major version around 2050.*

---

## E. Factual accuracy about other systems

**R-51 · Medium.** `03.background.md:13`. Excel treats `m`/`mm` as minutes after `h`/`hh`
*or before `ss`*; Excel `hh` is 24-hour unless AM/PM is present. *Fix.* State both; the
second fact is what makes R-10 bite for spreadsheet users.

**R-52 · Medium.** `03.background.md:7`; `01.changes.md:23`. PHP `date()` is its own table;
PHP's `strftime` is deprecated since 8.1; PHP `i` is the *padded* minute. *Fix.* Rewrite the
sentence; cite PHP as precedent for `ii`, not `i`.

**R-53 · Medium.** `03.background.md:11`. Java `YYYY` differs "for a few days around every
new year" is overstated; it depends on locale week rules. The "documented, recurring" bug
cites nothing. *Fix.* "In most years", and cite one incident (Twitter, 29 December 2014) plus
Java `DD` (day of year) as the second classic.

**R-54 · Medium.** `03.literals.md:59`; `02.migration.md:29`. Optional sections belong to
`DateTimeFormatter.ofPattern` patterns generally. *Fix.* Say "Java's `DateTimeFormatter`
patterns".

**R-55 · Medium.** `03.literals.md:53`. "`[` and `]` are string delimiters nowhere": Lua long
strings are `[[…]]`; in Excel `[h]` is elapsed hours and `[Red]` a directive. *Fix.* Add both
to the cost paragraph; the Excel one matters because the paper cites spreadsheet users as
evidence.

**R-56 · Medium.** `07.named-layouts.md:24`; `4.finalization/00.references.md:7`. RFC 7231 is
obsoleted by RFC 9110 (§5.6.7); HTTP-date is case-sensitive and recipients must also accept
rfc850/asctime. *Fix.* Cite RFC 9110; say `http` emits and parses IMF-fixdate only.

**R-57 · Low.** `06.locale.md:19,33`. French uses an ordinal only for the 1st (`1er`). *Fix.*
Use `1er mars` / `14 mars` as the example of a rule that is not a suffix list.

**R-58 · Low.** `02.specifiers.md:58`. *Fix.* One line: `w` is 1 = Monday (ISO); strftime
`%w` and JavaScript `getDay()` are 0 = Sunday.

**R-59 · Low.** `01.purpose.md:15`; `01.axioms.md:16`. *Fix.* Cite UTS #35's field table for
the LDML count; soften "outlived every competitor" to "are the notation non-programmers use".

**R-60 · Low.** `00.references.md`. *Fix.* Remove Django; add Excel, `SimpleDateFormat`,
ICU/CLDR, Ruby, ISO 8601 week dates, RFC 9110; move the internal files to a "companion
material" note outside the reference list.

---

## F. Structure and prose

**R-61 · High.** Whole paper. No end-to-end worked example, no quick-reference card, no
porting table from strftime / Go / LDML / .NET / Moment / Excel. *Fix.* Three additions, in
this order: (1) a one-page *quick reference* (the rung table plus modifiers plus escapes);
(2) a *worked example* chapter: one layout, format it, parse it, a failed parse with its
message, a bad layout with its compile error; (3) a *porting table* with one row per foreign
token, written after R-10 is decided. This is REVIEW.md E-01.

**R-62 · Medium.** Misplaced sections. *Fix.* "What is deliberately not expressible" becomes
its own short chapter after Specifiers; Security considerations becomes a chapter after
Parsing; Changes and Migration move to an appendix part after References.

**R-63 · Medium.** `04.grammar.md:66–69`. Go signatures in a language-neutral spec. *Fix.*
State the two operations abstractly (checked compile returning an error value; compile-or-
abort for constants) and move the Go form to a note.

**R-64 · Medium.** "Run" used for both a letter run and a bracketed literal. *Fix.* Call the
latter "a bracketed literal" throughout the escaping table.

**R-65 · Medium.** Prose says the modifier replaces the last letter; EBNF appends it. *Fix.*
`field = run | run-less-one modifier` is awkward in EBNF; keep `run [ modifier ]` and add the
sentence *the rung is the length of the whole field, modifier included*, which is what
"replace" was trying to say. Reword the Terms entry to match.

**R-66 · Low.** `04.grammar.md:55`. `ddt` is "ordinal at a rung that does not exist", not "at
a name rung"; `a` alone belongs under "unused rung", not "misapplied modifier".

**R-67 · Low.** `01.purpose.md:19`. *Fix.* "Instant: a point in time. A *zoned* instant also
carries a time zone; layouts that emit zone fields need one."

**R-68 · Low.** `02.specifiers.md:116`. Resolved by R-34's fixed list.

**R-69 · Low.** `01.purpose.md:9,32`. *Fix.* Refer to chapters by name, or number the
headings in the build.

**R-70 · Low.** Duplication. *Fix.* Keep the Java note in Migration only; keep the ISO-week
rationale in "not expressible" only; keep the unchanged-token list in Changes only and have
Migration refer to it.

**R-71 · Low.** `misc/metadata.md:5`. *Fix.* "Mohamed Aamir Maniar, ManiarTech".
**Decision (2026-12-06): "Mohamed Aamir Maniar, ManiarTech"**, as recommended.

---

## G. Conformance tooling

**R-72 · Major.** Vector coverage. *Fix.* Add: a UTC instant (so `z` → `Z` is tested); parse
vectors (input, layout, expected instant or expected error) covering the century window,
meridiem resolution, strictness, leap seconds, blank-padded input, derived-field checks;
error vectors (layout, expected error code); `[]`, `mm[]m`, `[T]`; `qqqu`, `fc`, 00:05 and
12:05, year 999, year −5. Keep the two instants normative and add the third (UTC) with the
same status.

**R-73 · Major.** One hand-written oracle. *Fix.* Add a second generator in another language
(Python's `datetime` plus `zoneinfo` is enough) that produces the same JSON, and a check that
diffs the two. A vector is accepted only when both agree. Reasoning: R-01 shows that a single
oracle encodes its author's mistakes.

---

## H. Objections the paper must answer

**R-74 · High.** "Why not LDML/CLDR?" The paper answers only with LDML's size and case
sensitivity. *Fix.* Add a short section to Purpose: CLDR gives localisation data, and NITES
packs SHOULD be generated from CLDR; ICU exists everywhere, and NITES is small enough to
implement on top of it in an afternoon; what a case-insensitive *profile* of LDML cannot do
is remove `MM`/`mm` without also removing the rung-1/rung-2 distinction, which is the whole
reason NITES exists.

**R-75 · High.** "Case-insensitive means fewer letters" leads to `i` and `hu`. *Fix.* Concede
it in one sentence and quantify it: two non-guessable letters and one modifier, against a
bug class that case sensitivity causes in every language that has it. Then let the study
(R-20) measure it.

**R-76 · Medium.** "No optional sections." *Fix.* State the answer: try the layouts you
accept, in order, and use the intrinsic `rfc3339` for the one wire format that needs options.

**R-77 · Medium.** "Digits are literal" lets a pasted Go layout compile and print a constant.
*Fix.* A compile error for a layout containing no field token at all (*"this layout has no
fields; every character is literal"*), which catches the pasted Go layout and costs nothing,
since a layout with no fields has no use.

**R-78 · Medium.** "English only" with no pack model. *Fix.* Name CLDR as the source of pack
data and say packs are versioned with the CLDR release they come from.
