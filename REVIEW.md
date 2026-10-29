# NITES Specification — Review Tracker

Independent review of the NITES specification and its reference implementation
(`maniartech/gotime` v2), conducted 2026-09-12.

All findings carry stable IDs. Resolve them one at a time; update **Status** and fill
in **Resolution** as you go. Do not renumber — IDs are referenced from commit messages
and from the evidence appendix.

---

## ▶ RESUME HERE

**Current state (2026-09-12):** Audit complete across all four surfaces — the specifier
tables, the prose sections, the reference implementation, and the build toolchain.
**69 items logged, none resolved yet.** Nothing in the spec, the implementation or the
scripts has been changed as a result of this review.

**Audit coverage.** Every tracked file was read. `contents/**` line by line;
`README.md` (confirmed generated, byte-identical to `build/temp_combined.md`);
`misc/other/*` (the divergent copies); `misc/metadata.md`; `.env`; all three build
scripts; all three pandoc Lua filters; and gotime v2's `internal/nites/*` plus its NITES
documentation. Empirical claims were measured, not inferred — see Appendix A.

**Direction changed (2026-09-12, later):** gotime is explicitly off the critical path —
the spec now leads and the implementation syncs later. The priority is a best-in-class
format design, not incremental repair. Three decisions were taken: **clean slate**
(1.0 compatibility is not a constraint), **en-US core with a locale extension point**,
and **`hh` = 24-hour clock**.

The design answer lives in **[DESIGN.md](DESIGN.md)** (NITES 2.0 draft), and the reasoning
behind every decision — including the five that were reversed mid-design — is recorded in
**[DECISIONS.md](DECISIONS.md)** (26 finalised decisions, 8 still open). Read DECISIONS.md
first if you want the *why*; DESIGN.md is the *what*. Computed
conformance vectors in [conformance/vectors.json](conformance/vectors.json). Its §13
maps every finding below to the design decision that resolves it — 26 of the N- and
D-series items are answered there and should be closed as part of adopting it, not
fixed individually.

**Next action:** review DESIGN.md, especially its §16 open questions (`g` for the
12-hour clock, `j` for day-of-year, dropping loose ISO week fields, `v`/`vv` for zone
names). The I-series (gotime drift) is deliberately parked until the design settles.

The sequence below predates this change and applies to NITES 1.0. Items it lists that
DESIGN.md already answers are superseded; **P-**, **B-** and the remaining **D-** items
(prose, prior art, build toolchain) are unaffected and still stand on their own.

**Superseded next action:** Start with **N-01** (`z` emits a fixed `Z` literal and silently
falsifies the instant for every non-UTC time). It is the highest-severity finding, it
is spec-level rather than an implementation slip, and it sits in the most commonly
written layout shape.

**Why this order:** items 1–7 of the recommended sequence below are non-breaking or
near-enough and unblock everything else. The breaking specifier changes (N-06..N-11)
should be batched behind a single deliberate version bump rather than dribbled out.

**Recommended sequence:**

1. **N-01, N-02** — active data corruption in the timezone family.
2. **I-01** — case-insensitivity, the spec's flagship claim, is broken in the only implementation.
3. **N-04** — unknown token must be an error, not silent passthrough. Largest safety gain per line changed.
4. **P-01, P-02** — collapse the four divergent copies of the specifier tables and add a CI conformance check. Without this, every fix below drifts back.
5. **D-06, D-07** — canonical reference instant plus machine-readable test vectors. Everything else becomes verifiable once these exist.
6. **D-14, D-15** — two factual errors in the prose that any reviewer will catch: the false JavaScript claim in the opening paragraph, and the Scope section using `hh:mm:ss`, which is not valid NITES. Cheap to fix, disproportionate credibility cost if left.
7. **B-01, B-02** — README is generated output committed as source with its generator disabled in one of two diverged build scripts. Fix before the next publish, or the front page drifts from `contents/`.
8. **A-01, N-05** — decide the compilation model, then add literal quoting.
9. **N-06..N-11** — breaking specifier changes, batched into one version bump.

**Open decision blocking several items:** **A-01** (token-stream vs transpile-to-host
compilation model). N-04, N-05, N-13, N-14 and N-15 all depend on it.

---

## How to use this tracker

**Severity**

| Level | Meaning |
|---|---|
| **Critical** | Produces silently wrong data. No error surfaces; downstream systems cannot detect it. |
| **High** | Breaks a central claim of the spec, or makes a documented feature unusable. |
| **Medium** | Design flaw or specification gap that causes divergent implementations. |
| **Low** | Correctness-neutral. Clarity, hygiene, or credibility. |

**Status:** `Open` · `In progress` · `Resolved` · `Deferred` · `Won't fix`

**ID prefixes**

| Prefix | Area |
|---|---|
| `N-` | Specification defect — the spec itself is wrong or silent |
| `I-` | Implementation drift — gotime disagrees with the spec, or its docs do |
| `D-` | Document quality — what's missing for this to function as a specification |
| `P-` | Process — repo structure and the mechanism that let drift happen |
| `B-` | Build and document-production toolchain |
| `A-` | Architecture decision required before dependent items can be fixed |
| `E-` | Enhancement / positioning — not defects; the case for the work |

Evidence for every empirical claim is in [Appendix A](#appendix-a--evidence), with a
reproducible probe in [`review/evidence/`](review/evidence/).

---

## Status summary

### N — Specification defects

| ID | Finding | Severity | Status |
|---|---|---|---|
| N-01 | `z` is a fixed literal and falsifies the instant outside UTC | Critical | **Resolved in 2.0** |
| N-02 | `o` truncates sub-hour offsets (+05:30 → `+05`) | Critical | **Resolved in 2.0** |
| N-03 | No IANA zone identifier specifier | High | **Resolved in 2.0** |
| N-04 | Unrecognized tokens pass through as literals instead of erroring | High | **Resolved in 2.0** |
| N-05 | No literal quoting mechanism defined | High | **Resolved in 2.0** |
| N-06 | Repetition changes *field*, not width (`ddd`, `www`) | High | **Resolved in 2.0** |
| N-07 | `hh` defaults to 12-hour — a lossy, unrecoverable rendering | High | **Resolved in 2.0** |
| N-08 | Fractional seconds use digits `0`/`9`, violating the letter=field rule | Medium | **Resolved in 2.0** |
| N-09 | The stated design convention has more exceptions than instances | Medium | **Resolved in 2.0** |
| N-10 | Grid-filler specifiers with no use case (`y`, `yb`, `yt`, `it`, `st`, `wt`) | Medium | **Resolved in 2.0** |
| N-11 | `ww` week-of-year offered without a week-year companion | Medium | **Resolved in 2.0** |
| N-12 | `i` for minutes — keep it, but fix the "intuitive" claim | Low | **Resolved in 2.0** |
| N-13 | Two-digit year century window undefined | High | **Resolved in 2.0** |
| N-14 | Adjacent variable-width field ambiguity undefined | Medium | **Resolved in 2.0** |
| N-15 | Strict vs lenient parse validation undefined | Medium | **Resolved in 2.0** |
| N-16 | Format-only specifier list incomplete | Low | **Resolved in 2.0** |
| N-17 | Round-trip guarantee never stated | Medium | **Resolved in 2.0** |
| N-18 | Named layouts reference fields the syntax cannot express | Medium | **Resolved in 2.0** |
| N-19 | Calendar system, year range and BC years undefined | Low | **Resolved in 2.0** |
| N-20 | Ordinal suffixes are English-only | Medium | **Resolved in 2.0** |

### I — Implementation drift (gotime v2)

| ID | Finding | Severity | Status |
|---|---|---|---|
| I-01 | Case-insensitivity is completely broken | Critical | Open |
| I-02 | Spec says `hhh` = 24-hour; implementation uses `hhhh` | High | Open |
| I-03 | 14 specifiers unimplemented; they emit corrupted output silently | High | Open |
| I-04 | The backslash escape is a no-op | High | Open |
| I-05 | gotime docs' primary example is wrong | Medium | Open |
| I-06 | gotime docs document `y`, which is unimplemented | Low | Open |
| I-07 | Spec writes `0`/`9`; gotime docs write `.0`/`.9` | Low | Open |

### D — Document quality

| ID | Finding | Severity | Status |
|---|---|---|---|
| D-01 | Named Layouts is an unedited draft | High | **Resolved** |
| D-02 | No prior-art analysis — LDML/CLDR/ICU/POSIX unmentioned | High | **Resolved** |
| D-03 | i18n raised as motivation, then abandoned | High | **Resolved** |
| D-04 | No RFC 2119 normative language | High | **Resolved** |
| D-05 | No formal grammar | High | **Resolved** |
| D-06 | No canonical reference instant / conformance table | High | **Resolved** |
| D-07 | No machine-readable test vectors | High | **Resolved** |
| D-08 | "Backward Compatibility" goal is undefined | Medium | **Resolved** |
| D-09 | No conformance levels | Medium | **Resolved** |
| D-10 | No versioning or reserved extension namespace | Medium | **Resolved** |
| D-11 | No Security Considerations section | Medium | **Resolved** |
| D-12 | Missing front matter and terminology section | Medium | **Resolved** |
| D-13 | Citations broken and uncited; typos; stub section | Low | **Resolved** |
| D-14 | The JavaScript claim is factually false | High | **Resolved** |
| D-15 | Scope uses `hh:mm:ss`, which is invalid NITES | High | **Resolved** |
| D-16 | `hhh` described as unpadded but renders zero-padded | Medium | **Resolved** |
| D-17 | Offset claim unsupported by the spec's own table | Medium | **Resolved** |
| D-18 | "Hackable" is load-bearing and never defined | Low | Answered in DESIGN.md §3 |
| D-19 | Promotional register undercuts the technical argument | Medium | **Resolved** |
| D-20 | Purpose and Scope substantially duplicate each other | Low | **Resolved** |
| D-21 | `strftime`/`strptime` attribution is imprecise | Low | **Resolved** |
| D-22 | `created:` is a build timestamp mislabelled as creation date | Low | **Resolved** |
| D-23 | Fractional-second terminology is inconsistent | Low | **Resolved** |

### P — Process

| ID | Finding | Severity | Status |
|---|---|---|---|
| P-01 | Four tracked copies of the specifier tables, already divergent | High | **Resolved** |
| P-02 | No CI check binding spec to implementation | High | Open |
| P-03 | `.env` tracked; `--toc` stray artifact | Low | **Resolved in part** |

### B — Build and document production

| ID | Finding | Severity | Status |
|---|---|---|---|
| B-01 | README.md is a generated artifact whose generator is disabled | High | **Resolved** |
| B-02 | The two build scripts have diverged and produce different output | High | Open |
| B-03 | Page breaks are silently dropped by the pipeline | Medium | Open |
| B-04 | `add-cover-page.lua` is an unreferenced stub with placeholder text | Medium | **Resolved** |
| B-05 | Stray `--toc` file: empty output variable swallowed the next flag | Medium | **Resolved** |
| B-06 | `build.sh` is not defensively written | Medium | Open |
| B-07 | `generate-pdf.ps1` leaks a Word process on failure | Medium | Open |
| B-08 | The version is defined twice, and the two disagree | Medium | **Resolved** |
| B-09 | `adjust-headings.lua` removes all H3+ from the document structure | Low | **Resolved by convention** |
| B-10 | Build scripts depend on the working directory | Low | Open |

### A — Architecture decisions

| ID | Decision | Blocks | Status |
|---|---|---|---|
| A-01 | Token-stream compilation vs transpile-to-host-layout | N-04, N-05, N-13, N-14, N-15 | **Decided** |

### E — Enhancements and positioning

| ID | Item | Status |
|---|---|---|
| E-01 | Normative migration tables (strftime ↔ Go ↔ LDML ↔ NITES) | Open |
| E-02 | Promote the named-layout registry to the normative core | **Adopted** |
| E-03 | Reposition as an ergonomic surface layer, not an LDML competitor | **Adopted** |
| E-04 | Reframe case-insensitivity as "case is never semantic" | Revised — see entry |
| E-05 | Name pictorial isomorphism as the organizing axiom | **Adopted** |

---

# N — Specification defects

Each entry states the problem, the recommendation, the alternatives considered and
rejected, and the migration cost. `Resolution:` is left blank for you to fill in.

---

## N-01 · `z` is a fixed literal and falsifies the instant outside UTC

**Severity:** Critical · **Status:** Open
**Location:** [contents/2.nites/4.tz-specifiers.md](contents/2.nites/4.tz-specifiers.md)

The spec defines `z` as *"The Z literal represents UTC."* Taken literally — and the
implementation does take it literally — `z` emits the character `Z` regardless of the
actual zone:

```
IST (+05:30):  yyyy-mm-ddThhhh:ii:ssz  =>  2025-07-07T14:30:45Z
NPT (+05:45):  yyyy-mm-ddThhhh:ii:ssz  =>  2025-07-07T14:30:45Z
MST (-07:00):  yyyy-mm-ddThhhh:ii:ssz  =>  2025-07-07T14:30:45Z
```

**Problem.** For the IST case the true instant is `09:00:45Z`. The emitted string is
wrong by 5.5 hours, is syntactically valid, and parses back cleanly — so no downstream
system can detect it. A developer writing the obvious ISO-8601 layout gets correct
output only if the process happens to run in UTC, which means the bug appears on
deployment rather than in development. This is silent, environment-dependent data
corruption: the worst available failure mode.

**Recommendation.** Redefine `z` as a *conditional*: emit `Z` when the UTC offset is
zero, otherwise emit the numeric offset. This is exactly RFC 3339's rule and matches
Go's `Z07:00` token, so it is what both machines and developers already expect from an
ISO-shaped string. If a true unconditional literal is wanted, it belongs in the quoting
mechanism (N-05), not in a specifier.

**Alternatives rejected.** Keeping `z` literal and documenting "only use in UTC" —
rejected, because the failure is silent and depends on deployment environment.

**Cost.** Breaking only for deployments that are already UTC-only, where behavior is
unchanged. Everyone else is currently getting wrong output.

**Resolution:** Resolved in 2.0 (2026-10-29). `z` emits `Z` only when the offset is zero; `o` never does (contents/2.nites/02.specifiers.md, Zone).

---

## N-02 · `o` truncates sub-hour offsets

**Severity:** Critical · **Status:** Open
**Location:** [contents/2.nites/4.tz-specifiers.md](contents/2.nites/4.tz-specifiers.md)

Specified as *"Timezone offset with leading zero (only hours)"*:

```
+05:30  =>  "+05"     (India — 30 minutes lost)
+05:45  =>  "+05"     (Nepal — 45 minutes lost)
```

It also cannot round-trip: parsing `+05:30` with `o` fails with `extra text: ":30"`.

**Problem.** Hours-only offsets are not a valid representation of civil time for India,
Nepal, Iran, Newfoundland, Chatham Islands, and parts of Australia — roughly 1.5 billion
people. A specification whose stated purpose includes cross-timezone interoperability
cannot ship a lossy offset specifier.

**Recommendation.** Either delete `o`, or redefine it as *"hours only when the offset is
a whole number of hours, otherwise ±hh:mm."* Deleting is cleaner; `oo` and `ooo`
already cover every real need.

**Alternatives rejected.** Documenting the limitation — the loss is silent and the
affected populations are large.

**Cost.** Low. `o` is rarely the right choice today even where it works.

**Resolution:** Resolved in 2.0 (2026-10-29). Hours-only offsets removed; `o`/`oo` always carry minutes.

---

## N-03 · No IANA zone identifier specifier

**Severity:** High · **Status:** Open

`zz` emits zone *abbreviations*, which are ambiguous and therefore unparseable — `CST`
is US Central, China Standard, and Cuba Standard. There is no specifier for the IANA
identifier (`America/New_York`).

**Problem.** The IANA name is the only unambiguous, round-trippable zone representation.
For the distributed-systems interoperability the Purpose section claims, it is the
single most important zone specifier, and it is absent.

**Recommendation.** Add a specifier for the IANA identifier. Document `zz` as
format-only (not parseable) for the same reason ordinals are.

**Cost.** Additive; no break.

**Resolution:** Resolved in 2.0 (2026-10-29). `vv` is the IANA identifier and the only round-trippable zone form.

---

## N-04 · Unrecognized tokens pass through as literals instead of erroring

**Severity:** High · **Status:** Open · **Blocked by:** A-01

The spec never says what an implementation does with input it does not recognize. The
implementation emits it verbatim, so a typo becomes corrupted output rather than an
error:

```
"mb"   =>  "7b"      (intended: blank-padded month)
"hhh"  =>  "022"     (intended: 24-hour hour)
"ht"   =>  "2t"      (intended: ordinal hour)
"y"    =>  "y"       (intended: short year)
```

**Problem.** Purpose objective #5 is "Error Reduction." The current rule does the
opposite: it converts every mistake into undetectable wrong data. This single behavior
accounts for more real-world risk than any other item in this review.

**Recommendation.** An unrecognized token MUST be an error, raised when the layout is
compiled — not at format time, and never silently. Layout compilation should be
performed once and cached, so the check costs nothing per call.

**Alternatives rejected.** Warn-and-passthrough — warnings are ignored in practice and
would not have prevented any of the drift documented in this review.

**Cost.** Near zero once N-05 gives literals a quoting mechanism. Until then, formats
containing literal text would start failing, so N-05 should land first or together.

**Resolution:** Resolved in 2.0 (2026-10-29). Unknown letters are compile-time errors (A4; contents/2.nites/04.grammar.md).

---

## N-05 · No literal quoting mechanism defined

**Severity:** High · **Status:** Open · **Blocked by:** A-01

The spec does not mention escaping anywhere. Because NITES makes `y m d h i s a w z o
b t 0 9` all live — a larger reserved surface than strftime (`%` only) or Go (digits) —
ordinary text is destroyed:

```
"January"              =>  "Jpmnupmry"
"Monday, dd mmmm yyyy" =>  "M+00n7pmy, 07 July 2025"
```

**Problem.** As written, the spec cannot express `Day, dd mmm yyyy` — which is one of
its own named layouts (`http`). A format language that cannot represent its own
examples is incomplete.

**Recommendation.** Adopt **single-quote quoting**: a quoted run is literal, and a
doubled quote is a literal apostrophe. This is the LDML, Java `DateTimeFormatter`, and
C# convention, so every developer who has written an ICU or Java pattern already knows
the rule — which directly serves the "reduce the learning curve" objective. Retain
backslash as a secondary single-character escape for backward compatibility.

Note this cannot be implemented under the current transpile-to-Go-layout architecture —
see **I-04** and **A-01**.

**Alternatives rejected.** Backslash alone (unusable in practice: seven escapes to
write one word); no quoting at all (abandons `http`, `longdate`, and most
human-readable formats).

**Cost.** Additive if the apostrophe is currently always literal — verify against
existing format corpora before adopting.

**Resolution:** Resolved in 2.0 (2026-10-29). Bracketed literals with `[[`/`]]` escapes (contents/2.nites/03.literals.md).

---

## N-06 · Repetition changes *field*, not width

**Severity:** High · **Status:** Open
**Location:** [contents/2.nites/1.date-specifiers.md](contents/2.nites/1.date-specifiers.md), [contents/2.nites/3.week-specifiers.md](contents/2.nites/3.week-specifiers.md)

- `d` / `dd` are day-of-month, but `ddd` is **day-of-year**.
- `w` / `ww` are week-of-year, but `www` / `wwww` are **weekday names**.

**Problem.** One extra keystroke silently changes which field is rendered. That is the
same class of error as `%m` vs `%M` — the error the Background section is built on
condemning — merely relocated from case to repetition count. A reader who has learned
`dd` cannot predict `ddd`, so the memorability claim fails precisely where the spec
claims strength. Contrast `mmm`/`mmmm`, which change the *rendering* of the same field:
that is the correct pattern.

**Recommendation.** Establish the invariant **letter = field, repetition = width,
suffix = variant**, and never violate it. Give day-of-year its own letter; give weekday
names their own letter distinct from week numbers.

**Alternatives rejected.** Documenting the exception more loudly — the thesis is that
memorability prevents bugs, and a rule with exceptions is not memorable.

**Cost.** Breaking for `ddd`. `www`/`wwww` can be retained as deprecated aliases while
`w`/`ww` are reassigned. Batch with N-07..N-11.

**Resolution:** Resolved in 2.0 (2026-10-29). One letter per unit (A3): weekday is `w`, day-of-year is `j`, `ddd` is an error.

---

## N-07 · `hh` defaults to 12-hour — a lossy, unrecoverable rendering

**Severity:** High · **Status:** Open

`hh:ii:ss` renders 14:30:45 as `02:30:45`, with no AM/PM marker, so the information is
unrecoverable from the output.

**Problem.** `hh:ii:ss` is the form every developer writes first. gotime's own
documentation gets it wrong — `docs/core-concepts/nites.md` claims this layout yields
`14:30:45` (see **I-05**) — which is strong evidence that the default is a trap rather
than a preference. ISO 8601, RFC 3339, SQL, and every common log format use 24-hour
time.

**Recommendation.** `hh` = 24-hour. Provide `h12` / `hh12` for the 12-hour clock.

**Alternatives rejected.** A second letter (`gg`, `kk`) — with case non-semantic, any
second letter is unmnemonic, and `g` collides with the week-year and with LDML's era
token. Explicit `h12` is more verbose but unmistakable, and 12-hour output is rare
enough that the verbosity is affordable.

**Fallback if the break is unacceptable.** Make bare `hh` a hard error requiring an
explicit `hh12` / `hh24`. Worse ergonomics, same safety.

**Cost.** Genuinely breaking. Batch with N-06, N-08..N-11 behind one version bump.

**Resolution:** Resolved in 2.0 (2026-10-29). `hh` stays 12-hour for migration; `hu` is the 24-hour clock; `hh:ii` rejects 13–23 on input so the lossy case cannot pass silently.

---

## N-08 · Fractional seconds use digits `0`/`9`

**Severity:** Medium · **Status:** Open

**Problem.** Three distinct issues:

1. Digits violate the one rule the spec states (letter = field, repetition = width), so
   the convention section does not cover the spec's own fraction syntax.
2. The spec table defines bare `0` as a specifier with no required decimal point,
   making any literal digit in a format string ambiguous at the spec level. gotime is
   only accidentally safe here because Go requires the leading dot — and gotime's docs
   write `.0`/`.9` while the spec writes `0`/`9` (see **I-07**).
3. Counting zeros cannot cleanly express milliseconds vs microseconds vs nanoseconds,
   which the named layouts already demand (see **N-18**).

**Recommendation.** Adopt `f` … `fffffffff` (1–9 digits). Preserve the genuinely useful
pad-vs-trim distinction that `0`/`9` encode — as an explicit suffix, e.g. `fff`
(zero-padded) vs a trimmed variant.

**Note.** The *notation* `0`/`9` is inherited from Go's reference-time layout, but the
pad/trim *semantics* are worth keeping. Do not drop them along with the notation.

**Cost.** Breaking; mitigate by accepting `0`/`9` as deprecated aliases for one major
version.

**Resolution:** Resolved in 2.0 (2026-10-29). Fractions are `f` repeated, with the `c` modifier; every digit is literal.

---

## N-09 · The stated design convention has more exceptions than instances

**Severity:** Medium · **Status:** Open
**Location:** [contents/2.nites/5.conventions.md](contents/2.nites/5.conventions.md)

The conventions section claims: one character = unpadded; doubled = zero-padded; `b`
suffix = blank-padded. (The `t` = ordinal rule is never stated at all; the list ends on
a dangling bullet.) Measured against the spec's own tables, the rule holds for `m`, `d`,
`i`, `s` at lengths 1–2 and nowhere else:

| Violation | What doubling actually does |
|---|---|
| `mmm` / `mmmm` | switches to names |
| `ddd` | switches field (day-of-year) |
| `www` / `wwww` | switches field (weekday name) |
| `hhh` | switches clock system |
| `a` / `aa` | switches letter case |
| `z` / `zz` | switches representation |
| `o` / `oo` / `ooo` | switches representation |

**Problem.** A design principle with more exceptions than instances is not a principle.
This section is the spec's argument for why NITES is memorable, and it does not survive
contact with the tables on the facing page.

**Recommendation.** Rewrite around the invariant from N-06 (**letter = field,
repetition = width, suffix = variant**), then make the tables conform. Add the missing
`t` = ordinal rule. Where a variant genuinely cannot be expressed as width, use an
explicit suffix rather than overloading repetition.

**Cost.** Editorial once N-06..N-08 are settled. Sequence it after them.

**Resolution:** Resolved in 2.0 (2026-10-29). One ladder with three labelled exceptions (contents/2.nites/01.axioms.md).

---

## N-10 · Grid-filler specifiers with no use case

**Severity:** Medium · **Status:** Open

`y` (last digit of the year), `yb` (blank-padded year), `yt` ("6th year"), `it` ("4th
minute"), `st`, `wt`.

**Problem.** `y` renders 2016 and 2026 identically — a data-loss field with no
counterpart in any mainstream format language. The rest exist because the convention
grid implies a cell, not because anyone needs them. Every specifier is permanent
surface area: parsed, documented, tested, versioned, kept collision-free forever.

**Supporting evidence.** None of these are implemented in gotime and no bug has been
filed. The market has already voted.

**Recommendation.** Delete them.

**Cost.** Effectively zero — they do not work today (see **I-03**).

**Resolution:** Resolved in 2.0 (2026-10-29). `y`, `yb`, `yt`, `it`, `st`, `wt` removed; each is a loud error naming the rule.

---

## N-11 · `ww` offered without a week-year companion

**Severity:** Medium · **Status:** Open

**Problem.** Pairing a calendar year with an ISO week number is a well-known annual
production bug. 2024-12-30 is a Monday in ISO week 1 **of 2025**; `yyyy` + `ww` renders
`2024-W01`, a syntactically valid date pointing at the wrong week. It recurs every late
December — precisely when nobody is available to fix it. Java shipped `YYYY` for
week-year and the `YYYY`/`yyyy` confusion remains among the most common date bugs in the
JVM ecosystem.

**Recommendation.** If `ww` is offered at all: specify it explicitly as **ISO-8601**
week numbering, add a week-year specifier, document the two as an inseparable pair, and
have implementations emit a diagnostic when a calendar year and a week number appear in
the same layout.

**Alternative worth considering.** Drop week numbers entirely. They are rare, and this
is strictly safer.

**Cost.** Additive if `ww` stays; a small deletion otherwise.

**Resolution:** Resolved in 2.0 (2026-10-29). Week-of-year removed; only the `isoweekdate` named layout, which carries its week-year (A5).

---

## N-12 · `i` for minutes — keep it, but fix the claim

**Severity:** Low · **Status:** Open

**Correction to an earlier draft of this review**, which called `i` "indefensible" and
recommended `n`. That was wrong on the facts and wrong on the call.

`i` is not arbitrary: it is PHP's `date()` convention for minutes, so it has as much
precedent as `n` does in Pascal/Delphi and Oracle's `MI`. With case non-semantic, some
letter must lose the `m` collision, and `m` is more valuable for month than minute
because months appear in more format strings. `n` is not measurably more memorable, and
switching would break every existing gotime user for a coin-flip gain.

**Recommendation.** Keep `i`. Cite the PHP precedent in the spec. Drop the claim that it
is *intuitive* — it is a **consistent** choice forced by a deliberate trade, and saying
so plainly is more credible than defending it as natural. See **E-04**.

**Cost.** Editorial only.

**Resolution:** Resolved in 2.0 (2026-10-29). `i` kept; the claim is restated as hackable-from-one-example, not guessable (contents/2.nites/00.claims.md).

---

## N-13 · Two-digit year century window undefined

**Severity:** High · **Status:** Open · **Blocked by:** A-01

Measured current behavior: `69` → 1969, `70` → 1970, `25` → 2025. The spec says nothing.

**Problem.** POSIX `strptime`, Java, .NET and Go each pick a *different* window. An
unpinned window guarantees that the same string parses to different years in different
languages — exactly the failure mode NITES exists to eliminate. NITES currently
inherits Go's window by accident; a Python implementation would inherit Python's.

**Recommendation.** Pin it normatively: `00`–`68` → 20xx, `69`–`99` → 19xx. This matches
both current behavior and POSIX. State that implementations **MUST NOT** make it
configurable — a configurable window reintroduces the divergence.

**Cost.** None. It documents what already happens.

**Resolution:** Resolved in 2.0 (2026-10-29). Century window pinned to 00–68 / 69–99 and MUST NOT be configurable.

---

## N-14 · Adjacent variable-width field ambiguity undefined

**Severity:** Medium · **Status:** Open · **Blocked by:** A-01

Measured: `md` parsing `"712"` fails with `month out of range`. The spec says nothing
about how a parser splits adjacent variable-width fields.

**Recommendation.** Make adjacent variable-width fields an error at **layout-compile
time** rather than a parse-time surprise. The layout is unambiguously defective; failing
early names the real problem instead of reporting a misleading range error.

**Cost.** One new compile-time check.

**Resolution:** Resolved in 2.0 (2026-10-29). Adjacent variable-width fields are a compile-time error (error 7).

---

## N-15 · Strict vs lenient parse validation undefined

**Severity:** Medium · **Status:** Open · **Blocked by:** A-01

Measured: `2025-02-30` and `2025-13-45` are both rejected. Inherited from Go, not
specified. Whitespace flexibility is likewise unspecified (currently: none).

**Recommendation.** Specify strict validation as the default and say so normatively. If
a lenient mode is ever wanted it must be opt-in and separately named.

**Cost.** None. It documents what already happens.

**Resolution:** Resolved in 2.0 (2026-10-29). Strict only; leap seconds rejected; no lenient mode.

---

## N-16 · Format-only specifier list incomplete

**Severity:** Low · **Status:** Open

`mt` and `dt` are flagged "(not for parsing)". `yt`, `ht`, `it`, `st` and `wt` are not,
though they are equally unparseable. `zz` is also unparseable in practice (see N-03).

**Recommendation.** Add a normative table of format-only specifiers. Assuming N-10, the
surviving list is `mt`, `dt`, `zz`.

**Resolution:** Resolved in 2.0 (2026-10-29). `t`-modified tokens and `v` are format-only; using them in a parsing layout is error 8.

---

## N-17 · Round-trip guarantee never stated

**Severity:** Medium · **Status:** Open

**Problem.** Round-tripping is the property users actually rely on, and it is nowhere
stated — which is why **N-01** went unnoticed.

**Recommendation.** State normatively: *for any layout composed solely of
round-trippable specifiers, parsing the result of formatting an instant MUST yield that
same instant.* This turns N-01 from an oversight into a detectable conformance failure,
and gives the test vectors (D-07) their primary assertion.

**Cost.** Editorial, but it requires N-01 and N-02 to be fixed first — otherwise the
spec would state a guarantee it violates.

**Resolution:** Resolved in 2.0 (2026-10-29). Round trip is a normative guarantee; `yy` is conditionally round-trippable (contents/2.nites/05.parsing.md).

---

## N-18 · Named layouts reference fields the syntax cannot express

**Severity:** Medium · **Status:** Open

[contents/2.nites/6.named-layouts.md](contents/2.nites/6.named-layouts.md) references
`quarter`, `millisecond`, `nanosecond` and `weekdate`. None are expressible: there is no
quarter specifier, no era specifier, and only a microsecond family.

**Recommendation.** Either add the missing specifiers (quarter at minimum; ms/ns fall
out of N-08's `f` family) or remove the layouts. Every named layout must be expressible
as a NITES string — see **D-01** and **E-02**.

**Resolution:** Resolved in 2.0 (2026-10-29). Every named layout is a valid NITES string or marked intrinsic (contents/2.nites/07.named-layouts.md).

---

## N-19 · Calendar system, year range and BC years undefined

**Severity:** Low · **Status:** Open

Proleptic Gregorian is assumed throughout but never stated. Years beyond 9999, negative
years, and eras are undefined.

**Recommendation.** State proleptic Gregorian explicitly. Define the supported year
range and the behavior for years outside it. This matters for any date before 1582.

**Resolution:** Resolved in 2.0 (2026-10-29). Proleptic Gregorian, astronomical numbering; `e` reserved for an era specifier.

---

## N-20 · Ordinal suffixes are English-only

**Severity:** Medium · **Status:** Open · **Related:** D-03

`1st` / `2nd` / `4th` are deeply English-specific, as are month names, weekday names and
AM/PM. The Background section raises internationalization as a motivating problem.

**Recommendation.** Resolve alongside **D-03** — decide whether NITES has a locale
contract or is explicitly an en-US layout language, and apply that decision uniformly to
all name-valued specifiers.

**Resolution:** Resolved in 2.0 (2026-10-29). en-US in v1; language packs carry an ordinal rule, not a suffix list (contents/2.nites/06.locale.md).

---

# I — Implementation drift (gotime v2)

These are defects in `maniartech/gotime` v2 relative to this specification, or in
gotime's own documentation. They belong in the gotime issue tracker; they are recorded
here because several of them are the evidence for the N-series findings.

---

## I-01 · Case-insensitivity is completely broken

**Severity:** Critical · **Status:** Open
**Location:** `internal/nites/convert.go`, the layout-matching loop

Case-insensitivity is asserted in the abstract, the Scope section, the NITES
introduction, and gotime's own docs. It does not work:

```
"yyyy-mm-dd"  =>  "2025-07-07"
"YYYY-MM-DD"  =>  "YYYY-MM-DD"    <-- returned unchanged
"Yyyy-Mm-Dd"  =>  "Y25y-M7-D7"
"YyYy-mM-DD"  =>  "YyYy-7M-DD"
```

**Cause.** The current character is lowercased for the conversion-map lookup, but the
subsequent substring comparison still runs against the *original* casing. Lowercase keys
therefore never match uppercase input. Mixed case partially matches, producing the
corruption seen above.

**Why it matters.** This is the spec's flagship claim, false in the only implementation,
and trivially reproducible. Fix before any external review of the paper.

**Resolution:**

---

## I-02 · Spec says `hhh` = 24-hour; implementation uses `hhhh`

**Severity:** High · **Status:** Open

Spec: `hhh` → `15`. Implementation: `hhh` → `"022"` (garbage); `hhhh` → `15`.

Pick one and make both sides agree. Note that **N-07** proposes changing this to `hh`
= 24-hour anyway — sequence this fix after that decision rather than doing it twice.

**Resolution:**

---

## I-03 · Fourteen specifiers unimplemented; they emit corrupted output silently

**Severity:** High · **Status:** Open

| Spec defines | gotime produces |
|---|---|
| `y`, `yb`, `yt` | `"y"`, `"yb"`, `"yt"` — echoed verbatim |
| `w`, `ww`, `wb`, `wt` | echoed verbatim — the entire week-number family is missing |
| `mb` → `" 1"` | `"7b"` |
| `ht`, `it`, `st`, `sb`, `ib` | `"2t"`, `"30t"`, `"45t"`, `"45b"`, `"30b"` |

Roughly 14 of ~40 specifiers do not exist, and none of them fail — they emit corrupted
output.

**Recommendation.** Resolve together with **N-10** (delete the grid-filler specifiers)
and **N-04** (error on unrecognized tokens). After those two, this reduces to
implementing `mb` and the week family, or deleting them from the spec.

**Resolution:**

---

## I-04 · The backslash escape is a no-op

**Severity:** High · **Status:** Open

```
"\J\a\n\u\a\r\y dd"  =>  "July 07"      (expected: "January 07")
```

**Cause.** The escape strips the backslashes and writes the bare characters into the
*Go layout string*, where `January` is itself a token meaning "full month name."

**Why it matters.** This is structural, not a typo. Any transpile-to-host-layout
implementation is incapable of emitting arbitrary literal text, because the host layout
language also treats letters as tokens and has no escape of its own. See **A-01**.

**Resolution:**

---

## I-05 · gotime docs' primary example is wrong

**Severity:** Medium · **Status:** Open
**Location:** `docs/core-concepts/nites.md`

The docs show `Format(dt, "yyyy-mm-dd hh:ii:ss")` yielding `2025-07-07 14:30:45`. It
actually yields `02:30:45`, because `hh` is 12-hour. This is the most prominent example
in the NITES documentation.

**Resolution:**

---

## I-06 · gotime docs document `y`, which is unimplemented

**Severity:** Low · **Status:** Open

The docs table lists `y` → `6` ("1-digit year, last digit"). There is no `y` mapping in
the conversion table; it is echoed as a literal. Resolve with **N-10** (delete `y`).

**Resolution:**

---

## I-07 · Spec writes `0`/`9`; gotime docs write `.0`/`.9`

**Severity:** Low · **Status:** Open

The spec's time table defines bare `0` and `9`. gotime's docs table writes `.0` and `.9`
with a required leading dot. These are different languages. Resolve with **N-08**.

**Resolution:**

---

# D — Document quality

What is missing for this to function as a specification rather than a design note.

---

## D-01 · Named Layouts is an unedited draft

**Severity:** High · **Status:** Open
**Location:** [contents/2.nites/6.named-layouts.md](contents/2.nites/6.named-layouts.md)

The section contains headings literally titled "Other", "Other 1", "Other 2", "Other 3".
Within it:

- `date` is defined twice, contradictorily: `MM/DD/YY` and `YYYY-MM-DD`.
- `time12` is `hh:ii:ss aa` in one list and `hh:ii aa` in another.
- `month` and `yearday` each appear twice.
- Typo: `shrottime12`.
- Entries with no plausible use: `minutehour (MM:HH)`, `secondminute (SS:MM)`,
  `millisecondsecond (SSS:SS)`, `nanosecondmicrosecond`.
- The prose uses `MM` for both month and minute — reproducing, inside the spec, the
  exact ambiguity the paper exists to eliminate.
- A verbatim pasted block of Go stdlib constants.
- A leftover conversational artifact: *"Absolutely, here are some human-friendly and
  hackable names…"*.

**Recommendation.** Cut to a single normative registry of roughly 20 layouts. Each entry
gets exactly one definition, written as a **NITES string** rather than prose, plus
expected output against the reference instant (**D-06**). Delete everything else. See
**E-02** — this section is the most valuable part of the proposal and currently the
least finished.

**Resolution:** Resolved (2026-10-29). Named layouts have one definition each, checked against the vectors.

---

## D-02 · No prior-art analysis

**Severity:** High · **Status:** Open

The paper claims novelty without mentioning **LDML / Unicode TR-35 / CLDR** — the actual
existing cross-language standard, implemented in ICU, Java, .NET and JS `Intl`. Also
absent: POSIX `strftime`, RFC 3339, ISO 8601-2, Moment/day.js tokens, Excel format codes.

`yyyy-mm-dd hh:ii:ss` sits squarely in the PHP `date()` / Excel / Moment lineage; `i`
for minutes is PHP's; `0`/`9` fractions are Go's. None is attributed.

**Recommendation.** Add a related-work section that engages LDML directly and states
what NITES does differently and why. A universality claim that ignores the incumbent
standard will not survive review by the audience it needs. See **E-03** for the
positioning that makes this section easy to write.

**Resolution:** Resolved (2026-10-29). Background chapter compares the four notation families; references chapter cites LDML, strftime, Go, Java, .NET, Moment.

---

## D-03 · i18n raised as motivation, then abandoned

**Severity:** High · **Status:** Open
**Location:** [contents/1.intro/3.background.md](contents/1.intro/3.background.md)

The Background lists "Internationalization Challenges" as a core justification. The spec
then hardcodes English month names, English weekday names, English ordinal suffixes and
Latin AM/PM, with no locale concept anywhere. This is the largest unkept promise in the
document.

**Recommendation — pick one and say so loudly:**

- **(a)** Define a locale-resolution contract with `en-US` as default, delegating names
  to CLDR.
- **(b)** Scope i18n out explicitly and cut the motivation from the Background.

**Recommended: (b) for v1.** Option (a) means depending on CLDR, which reintroduces the
complexity NITES is reacting against; "thin ergonomic layer" and "locale engine" are
different products. Being explicit that NITES is an en-US layout language is honest and
does not block (a) later. Whichever is chosen, apply it to **N-20** as well.

**Resolution:** Resolved (2026-10-29). Locale chapter defines what a language pack contains and the rules that bind it.

---

## D-04 · No RFC 2119 normative language

**Severity:** High · **Status:** Open

The document says "will" and "aims to" throughout, so nothing is testable. Without
MUST/SHOULD/MAY an implementer cannot distinguish required behavior from aspiration —
which is a direct cause of the fourteen unimplemented specifiers in **I-03**.

**Recommendation.** Adopt RFC 2119/8174 keywords and add the standard boilerplate
paragraph. Then audit every table row and assign one.

**Resolution:** Resolved (2026-10-29). RFC 2119 keywords adopted (purpose chapter) and used throughout.

---

## D-05 · No formal grammar

**Severity:** High · **Status:** Open

Prose tables cannot express precedence. The longest-match rule that makes `mmmm` beat
`mm` beat `m` exists only in gotime's source; a second implementer would likely get it
wrong. The `mb` → `"7b"` corruption is exactly what partial-match ambiguity produces.

gotime's docs already promise "formal grammar definitions" in the forthcoming paper.

**Recommendation.** Add an EBNF grammar for the token language, including the
longest-match rule and the quoting syntax from **N-05**.

**Resolution:** Resolved (2026-10-29). EBNF grammar in contents/2.nites/04.grammar.md.

---

## D-06 · No canonical reference instant or conformance table

**Severity:** High · **Status:** Open

**Recommendation.** Define one reference instant whose field values are all distinct —
for example `2006-01-02T15:04:05.123456789-07:00`, which is a Monday, day-of-year 002,
ISO week 01 — and publish the expected output for **every** specifier against it.

That single table *is* the conformance suite. It is also the artifact that would have
caught every drift item in the I-series at review time.

**Note the irony worth acknowledging in the paper:** this is Go's reference-time trick.
It is a poor *authoring* interface, which is what NITES rightly criticizes, but an
excellent *testing* one. Saying so explicitly strengthens the paper rather than
weakening it.

**Resolution:** Resolved (2026-10-29). Two normative reference instants with full tables (contents/3.conformance/00.conformance.md).

---

## D-07 · No machine-readable test vectors

**Severity:** High · **Status:** Open

A table in a PDF cannot run in CI. A JSON file can — and it is what makes **P-02**
mechanical rather than a matter of discipline.

**Recommendation.** Ship the D-06 table as JSON alongside the spec: layout, expected
output, and a round-trip flag (see **N-17**). Version it with the spec.

**Resolution:** Resolved (2026-10-29). conformance/vectors.json, produced by conformance/generate.go.

---

## D-08 · "Backward Compatibility" goal is undefined

**Severity:** Medium · **Status:** Open
**Location:** [contents/1.intro/2.scope.md](contents/1.intro/2.scope.md), Scope item 7

As stated, it is undefined and arguably impossible — a new syntax has nothing to be
backward-compatible with.

**Recommendation.** Restate it as **migration**: normative conversion tables between
strftime, Go layouts, LDML and NITES. That is a genuine and valuable feature, and it is
the single strongest adoption lever available — it lets someone port an existing format
string without learning the system first. See **E-01**.

**Resolution:** Resolved (2026-10-29). Scope states the relationship to 1.0; migration chapter defines the four classes of change.

---

## D-09 · No conformance levels

**Severity:** Medium · **Status:** Open

**Recommendation.** Define Core (format only), Full (format + parse), and Extended
(locale). This lets an implementation claim something precise. gotime today would
honestly be "Core, partial" — and a level system makes that a normal published status
rather than an embarrassing discrepancy.

**Resolution:** Resolved (2026-10-29). Conformance levels section: `vv` on input is the one optional feature, and an implementation without it must reject such layouts at compile time.

---

## D-10 · No versioning or reserved extension namespace

**Severity:** Medium · **Status:** Open

**Recommendation.** Define a spec version, a compatibility policy, and a reserved
namespace for vendor extensions. Every letter not reserved now is a letter a future
version cannot use without breaking someone's extension. Cheap now, impossible later.

**Resolution:** Resolved (2026-10-29). Unused letters are reserved; version 2.0 in front matter.

---

## D-11 · No Security Considerations section

**Severity:** Medium · **Status:** Open

Not ceremony: **N-01 is a data-integrity defect**, which is itself the argument that the
section is needed. Other items worth a paragraph each:

- Untrusted format strings as an output-amplification vector (a long repeated
  fraction or name specifier).
- Locale-dependent parsing of untrusted input (if **D-03** option (a) is chosen).
- Two-digit year windows in expiry-checking code (**N-13**).
- Silent-passthrough of unrecognized tokens as a correctness hazard (**N-04**).

**Resolution:** Resolved (2026-10-29). Security considerations section in the parsing chapter.

---

## D-12 · Missing front matter and terminology section

**Severity:** Medium · **Status:** Open

Missing: abstract and keywords; status and changelog; license; author contact; and a
Terminology section. The document currently uses "format", "specifier", "layout" and
"format string" interchangeably for at least three distinct concepts.

**Recommendation.** Define the terms once — *specifier* (a single token), *layout* (a
complete format string), *field* (the temporal quantity), *named layout* (a registry
entry) — and use them consistently throughout.

**Resolution:** Resolved (2026-10-29). Front matter carries title, subtitle, version, author, date; a Terms section is in the purpose chapter.

---

## D-13 · Citations broken and uncited; typos; stub section

**Severity:** Low · **Status:** Open

- [contents/3.finalization/refs.md](contents/3.finalization/refs.md) has two references,
  one with a broken URL (a stray trailing character on the cplusplus.com link), and
  neither is cited anywhere in the body.
- Section 3 is named "finalization" and contains only those references.
- Typos: "Shoter" (date table), "consicutively" (conventions), "shrottime12" (named
  layouts).
- Dangling empty bullets at the end of the conventions and Date-layout lists.

**Resolution:** Resolved (2026-10-29). References chapter rewritten with working links; stub section removed.

---

---

## D-14 · The JavaScript claim is factually false

**Severity:** High · **Status:** Open
**Location:** [contents/1.intro/0.intro.md](contents/1.intro/0.intro.md), opening paragraph

> *"Some of the languages like JavaScript does not have built-in date formatting
> functions, requiring developers to rely on external libraries or custom solutions."*

JavaScript has had built-in date formatting since ES5.1 / ECMA-402 (2012):
`Date.prototype.toISOString`, `toLocaleDateString`, `toLocaleTimeString`, and the full
`Intl.DateTimeFormat` API.

**Problem.** This is the most easily checked factual claim in the paper, it is in the
first paragraph, and it is wrong. A reviewer who catches it will discount everything
after it. (Also a subject–verb disagreement: *"languages … does not"*.)

**Recommendation.** Replace with the accurate and *stronger* claim: JavaScript has no
**pattern-based** formatting API — no format string — only locale- and options-based
formatting via `Intl.DateTimeFormat`. That is precisely why `moment`, `day.js` and
`date-fns` exist, and it supports the paper's thesis far better than the false version
does. See **E-03**.

**Resolution:** Resolved (2026-10-29). Claim removed from the abstract and background.

---

## D-15 · The Scope section uses `hh:mm:ss`, which is invalid NITES

**Severity:** High · **Status:** Open
**Location:** [contents/1.intro/2.scope.md](contents/1.intro/2.scope.md), item 4

> *"Formats such as `yyyy-mm-dd` for dates and `hh:mm:ss` for times will be
> emphasized to enhance readability and usability."*

In NITES, `mm` is **month**. The minute specifier is `i`. The correct string is
`hh:ii:ss`; `hh:mm:ss` would render the month twice.

**Problem.** The document commits, in its own Scope statement, the exact `mm`-means-two-
things error that the Background section is written to condemn. It is also evidence for
**N-12**: even the spec's author reaches for `mm` when writing minutes, which is the
strongest available argument that `i` is unintuitive and must be justified rather than
asserted.

**Recommendation.** Fix to `hh:ii:ss`. Then audit every format string appearing in prose
throughout the document — the Named Layouts section has the same defect at scale
(**D-01**).

**Resolution:** Resolved (2026-10-29). Scope rewritten; every example in the paper is a valid 2.0 layout.

---

## D-16 · `hhh` is described as unpadded but renders zero-padded

**Severity:** Medium · **Status:** Open
**Location:** [contents/2.nites/2.time-specifiers.md](contents/2.nites/2.time-specifiers.md)

The table gives `hhh` → output `15`, description *"Hour in 24-hour format **without
leading zero**"*. The two disagree: the underlying rendering zero-pads, so 3 a.m. yields
`03`, not `3`. gotime's own docs describe the same specifier as *"with leading zero"* —
the opposite.

**Problem.** There is currently **no way to express an unpadded 24-hour hour**, and the
table claims otherwise.

**Recommendation.** Correct the description. Decide whether an unpadded 24-hour form is
needed at all, and if so give it a form under the N-06 invariant. Resolve together with
**N-07** and **I-02**, which are all about the same specifier.

**Resolution:** Resolved (2026-10-29). `hhh` no longer exists; `hu` is defined with its exact output.

---

## D-17 · The offset claim is unsupported by the spec's own table

**Severity:** Medium · **Status:** Open
**Location:** [contents/2.nites/0.intro.md](contents/2.nites/0.intro.md)

> *"Additionally, NITES supports timezone offsets with or without leading zeros and
> colons."*

The timezone table has no offset form without leading zeros. All three (`o`, `oo`, `ooo`)
are explicitly described as *"with leading zero"*.

**Recommendation.** Delete the claim, or add the forms. Deleting is correct — a
zero-suppressed offset is not a real-world format.

**Resolution:** Resolved (2026-10-29). Claim removed; offsets have exactly two spellings, `+05:30` and `+0530`.

---

## D-18 · "Hackable" is load-bearing and never defined

**Severity:** Low · **Status:** Open

The word appears in the abstract, Purpose, Scope, and gotime's documentation, always as
a selling point, and is never defined. It is doing real argumentative work with no
meaning attached.

**Answered in [DESIGN.md](DESIGN.md) §3.** "Hackable" is now a defined, load-bearing
property rather than an adjective: *one worked example plus one rule yields the rest of
the language.* It is the URL sense of the word — chop `mmmm` to `mmm` to `mm` and you
move down a ladder of the same field, the way chopping a URL segment lands you on the
parent page.

Crucially the definition also fixes what 1.0 got wrong about it: a hackable system does
not need every cell of the grid to exist, but a failed hack **MUST** 404 rather than
return plausible wrong output. 1.0 returned the equivalent of HTTP 200 with the wrong
page (`mb` → `7b`, `ddd` → a different field), which is what made the rules untrustworthy
and the language unhackable in practice.

This also reframes **E-04**: hackability, not guessability, is what makes the
non-guessable specifiers (`i`, `g`, `j`, `v`) acceptable — see the correction noted
there.

**Resolution:**

---

## D-19 · Promotional register undercuts the technical argument

**Severity:** Medium · **Status:** Open

- *"proposes a **revolutionary** approach"* (abstract)
- *"aims to **drastically** reduce"* (abstract)
- *"This inclusivity supports broader participation in programming and software
  development"* (Purpose item 4) — an unsupported social claim, unrelated to the
  technical contribution.
- *"This paper outlines the development and implementation of NITES"* — it does neither;
  there is no implementation section.

**Problem.** Standards documents and papers do not self-describe as revolutionary.
Reviewers discount confident claims that are not backed in the body, and the last item
promises content the document does not contain.

**Recommendation.** Neutral register throughout. Replace each claim with the specific,
falsifiable version — see **E-04**, which is a much stronger pitch than "revolutionary"
precisely because it can be checked.

**Resolution:** Resolved (2026-10-29). Paper rewritten in a plain technical register; every claim is defined and testable.

---

## D-20 · Purpose and Scope substantially duplicate each other

**Severity:** Low · **Status:** Open

Purpose lists five objectives; Scope lists seven aspects. Standardization,
Consistency/Simplicity and Interoperability appear in both, in nearly the same words.

**Recommendation.** Merge into one section, or give each a distinct job: Purpose = *why
this exists*; Scope = *what is in and, importantly, what is out*. Scope currently states
no exclusions at all, which is the more serious omission — see **D-03**.

**Resolution:** Resolved (2026-10-29). Purpose (goals, terms, audience) and Scope (in/out, relationship to 1.0) no longer overlap.

---

## D-21 · `strftime` / `strptime` attribution is imprecise

**Severity:** Low · **Status:** Open

> *"**C and Python** use the `strftime` and `strptime` functions"*

`strftime` is ISO C. `strptime` is POSIX, not standard C, and is absent from MSVC.
Python's are methods on `datetime`, not the C functions.

**Recommendation.** State it precisely. A specification is judged partly on whether it
describes the prior art accurately — see **D-02**.

**Resolution:** Resolved (2026-10-29). Background attributes `strftime`/`strptime` to C and names the languages that inherited them.

---

## D-22 · `created:` is a build timestamp mislabelled as a creation date

**Severity:** Low · **Status:** Open
**Location:** [misc/metadata.md](misc/metadata.md) · **Related:** B-01

Both build scripts rewrite the `created:` field with the current time on every run:

```
sed -i "s/created:.*/created: $current_datetime/" $metadata
```

So the field is a *build* date, it changes on every build, and it produces a spurious
git diff each time — which is why `misc/metadata.md` shows as modified in a clean tree.

**Recommendation.** Rename the field to `built:` and add a genuine, static `created:`.
Better still, do not write build timestamps into a tracked file at all — inject them at
pandoc invocation time so the working tree stays clean.

**Resolution:** Resolved (2026-10-29). Front-matter key is now `date`, set by the build to the build date.

---

## D-23 · Fractional-second terminology is inconsistent

**Severity:** Low · **Status:** Open

The abstract and Scope say *microseconds*; the specifier table says *microsecond digit*;
the Named Layouts section promises *milliseconds*, *microseconds* and *nanoseconds*; and
the underlying implementation is nanosecond-precision.

**Recommendation.** Use *fractional seconds* as the field name throughout, with digit
count determining precision. Falls out naturally from **N-08**.

**Resolution:** Resolved (2026-10-29). The paper says "fractional second" throughout.

# P — Process

---

## P-01 · Four tracked copies of the specifier tables, already divergent

**Severity:** High · **Status:** Open · **Related:** B-01

The repo tracks four copies of the same material: [contents/2.nites/](contents/2.nites/),
[misc/other/6.formats.md](misc/other/6.formats.md), `misc/other/nites copy.md`, and
`README.md` — which is generated output committed as source (**B-01**).

They have **already diverged**. `y` is described as "Shoter year without leading zero"
in `contents/` and "Year without century with leading zero" in `misc/` — two different,
both inaccurate, descriptions of the same specifier. The `misc/` copies also still carry
week specifiers inside the date table, which `contents/` has since split out.

**This is the root cause of the entire I-series.**

**Recommendation.** Delete the `misc/other/` copies and make `contents/` the single
source of truth; if the drafts have historical value, they are already in git history.
Resolve `README.md` under **B-01** at the same time.

**Resolution:** Resolved (2026-10-29). `misc/other/*` deleted; README.md hand-written; DESIGN.md bannered as a design record. `contents/` is the one normative copy.

---

## P-02 · No CI check binding spec to implementation

**Severity:** High · **Status:** Open

**Recommendation.** Add a CI job that extracts the specifier tables from `contents/` and
asserts them against gotime's conformance suite, using the test vectors from **D-07**.
Fail the build on divergence.

Without this, every fix in this tracker drifts back within a release or two — which is
precisely what happened between the spec and gotime v2.

**Resolution:**

---

## P-03 · `.env` tracked; `--toc` stray artifact

**Severity:** Low · **Status:** Open

`.env` is tracked. It holds build configuration rather than secrets, so this is
tidiness, not a security issue — but it is the kind of file that accumulates secrets
later.

`--toc` is a stray binary in the working tree: a pandoc flag consumed as an output
filename. It is gitignored, so untracked; delete it.

**Resolution:** Resolved in part (2026-10-29). Stray `--toc` file deleted. `.env` stays tracked deliberately: it holds build configuration, not secrets.

---

---

# B — Build and document production

The toolchain that turns `contents/` into the published `.docx` and `.pdf`. These matter
because the published artifacts are what reviewers will read, and several steps silently
do nothing.

---

## B-01 · README.md is a generated artifact whose generator is disabled

**Severity:** High · **Status:** Open · **Related:** P-01

`README.md` is byte-identical to `build/temp_combined.md`, so it is generated output, not
source. But in [scripts/build.sh](scripts/build.sh) the step that produces it is
commented out:

```
update_build_date
prepare_master_file
generate_doc
# convert_to_pdf
# update_readme
```

[scripts/build.ps1](scripts/build.ps1) *does* still copy it. So whether `README.md` is
refreshed depends on which script you happen to run.

**Problem.** A generated file is committed as though it were source, with no header
saying so, and its generator is disabled in one of the two build paths. It will drift
from `contents/` silently — and since GitHub renders `README.md` as the repo's front
page, the drifted copy is the version most people will actually read. This compounds
**P-01**: counting `README.md`, there are **four** copies of the specifier tables in the
repo.

**Recommendation.** Either regenerate `README.md` in both scripts and add a
"generated — do not edit" banner, or stop committing it and make the front page a short
hand-written index that links into `contents/`. The second is cleaner.

**Resolution:** Resolved (2026-10-29). README.md is hand-written; both build scripts no longer touch it.

---

## B-02 · The two build scripts have diverged and produce different output

**Severity:** High · **Status:** Open

| Step | `build.sh` | `build.ps1` |
|---|---|---|
| LaTeX → docx | yes | yes |
| Copy docx to repo root | no | yes |
| Generate PDF | commented out | yes |
| Update `README.md` | commented out | yes |
| Reference-doc fallback (`.odt` → `.dotx`) | no | yes |

**Problem.** Two scripts named as equivalents produce materially different results. The
committed root-level `.docx` and `.pdf` can only have come from `build.ps1`, so
`build.sh` is effectively dead — but it is the one a CI runner would reach for.

**Recommendation.** Pick one as canonical and delete the other, or reduce one to a thin
wrapper. Given **P-02** proposes CI, the portable path is a single `build.sh` — which
requires replacing the Word COM dependency in **B-07**.

**Resolution:**

---

## B-03 · Page breaks are silently dropped by the pipeline

**Severity:** Medium · **Status:** Open

Two mechanisms attempt page breaks, and neither survives:

1. [filters/add-page-breaks.lua](filters/add-page-breaks.lua) emits
   `pandoc.RawBlock('openxml', …)`. The pipeline is markdown → **LaTeX** → docx, and a
   raw *openxml* block is discarded when the target is LaTeX.
2. The content files carry literal `<div style='page-break-after: always;'></div>`. Raw
   HTML is likewise dropped on the LaTeX path.

**Problem.** Both are no-ops, and both fail silently, so the published document has none
of its intended pagination. The HTML divs additionally appear as visible noise in
`README.md`.

**Recommendation.** Emit `pandoc.RawBlock('latex', '\\clearpage')` in the filter — the
filter already runs on the markdown → LaTeX step, which is the right place — and delete
the HTML divs from the content files.

**Resolution:**

---

## B-04 · `add-cover-page.lua` is an unreferenced stub containing placeholder text

**Severity:** Medium · **Status:** Open

[filters/add-cover-page.lua](filters/add-cover-page.lua) is tracked but referenced by
neither build script. Its contents are placeholders:

```lua
pandoc.Para(pandoc.Strong('Your Document Title')),
pandoc.Para('Your Name'),
pandoc.Para('2023-01-01')
```

**Problem.** If it is ever wired in, it stamps "Your Document Title / Your Name /
2023-01-01" onto the cover of the published specification. It also inserts at
`doc.blocks[1]`, which would land *before* the pandoc title block rather than replacing
it.

**Recommendation.** Delete it, or finish it and drive it from `misc/metadata.md` so
there is one source of title, author and date.

**Resolution:** Resolved (2026-10-29). `add-cover-page.lua` deleted.

---

## B-05 · The stray `--toc` file: an empty output variable swallowed the next flag

**Severity:** Medium · **Status:** Open · **Related:** P-03

The stray `--toc` in the working tree is a **.docx** (it begins with a ZIP header and
contains `word/document.xml`). It was produced by an invocation shaped like:

```
pandoc "$temp_markdown" -o $output_doc --toc …
```

where `$output_doc` expanded to empty, so `-o` consumed `--toc` as its filename and
pandoc wrote a Word document there.

**Problem.** The variable was empty and nothing caught it: the build produced a
plausible-looking document at a nonsense path and reported success.

**Recommendation.** Add `set -euo pipefail` (see **B-06**) so an unset variable aborts
the build, and quote every expansion — `-o "$output_doc"`. Then delete the stray file.

**Resolution:** Resolved (2026-10-29). Stray `--toc` file deleted; `build.sh` run on 2026-10-29 produced `build/NITES_Specification_2.0.0.tex` and `.docx` with no stray output.

---

## B-06 · `build.sh` is not defensively written

**Severity:** Medium · **Status:** Open

- No `set -euo pipefail`. Every pandoc failure is ignored and the build reports success
  regardless — this is what allowed **B-05** to pass unnoticed.
- Unquoted expansions throughout (`$temp_markdown`, `$build_dir`, `$modules_dir`,
  `mkdir $build_dir`). Any path containing a space breaks the build.
- `for module in $(ls $modules_dir)` parses `ls` output — fails on spaces and is
  unnecessary; a glob does the job safely.
- Module ordering relies on `ls` sorting `1.intro`, `2.nites`, `3.finalization`
  lexically. It breaks as soon as a tenth module exists, because `10.x` sorts before
  `2.x`. The chapter loop already uses `sort -V`; the module loop does not.
- `intro="$module_dir/0-intro.md"` never matches: the files are named `0.intro.md`
  (dot, not hyphen). The branch is dead code. It happens to be harmless only because the
  general chapter loop picks the file up anyway.
- `temp_markdown="$build_dir/temp_combined.md"` where `build_dir` already ends in `/`,
  yielding a doubled slash. Same for `metadata`.

**Recommendation.** Add the strict-mode header, quote all expansions, replace `ls`
parsing with globs, use `sort -V` for modules too, and delete the dead intro branch.

**Resolution:**

---

## B-07 · `generate-pdf.ps1` leaks a Word process on failure

**Severity:** Medium · **Status:** Open

[scripts/generate-pdf.ps1](scripts/generate-pdf.ps1) drives Microsoft Word over COM:

- No `try`/`finally`. If `Documents.Open` or `SaveAs` throws, `$word.Quit()` never runs
  and a headless `WINWORD.EXE` is left running. Repeated failed builds accumulate
  orphaned processes that hold file locks.
- The closing `Write-Host "PDF file generated at $pdfOutputPath"` sits outside the
  `if (Test-Path …)` block, so on the not-found path it reports success against an empty
  variable.
- Requires a licensed desktop Word on Windows, which makes PDF generation impossible in
  CI and unreproducible for any other contributor.

**Recommendation.** Wrap the COM work in `try`/`finally` and move the success message
inside the success branch. For reproducibility, generate the PDF from the LaTeX
intermediate that the build already produces, via a TeX engine — which also removes the
Windows-only constraint blocking **B-02** and **P-02**.

**Resolution:**

---

## B-08 · The version is defined twice, and the two disagree

**Severity:** Medium · **Status:** Open

| Source | Value |
|---|---|
| [.env](.env) `PROJECT_VERSION` | `1.0.0` |
| [misc/metadata.md](misc/metadata.md) `version:` | `1.0` |

The output filename uses `1.0.0` (`NITES_Specification_1.0.0.docx`) while the title page
inside that file says `1.0`.

**Recommendation.** Single source of truth: keep it in `.env` and have the build inject
it into the metadata block, rather than maintaining both. Fold into **D-10**, which needs
a version policy anyway.

**Resolution:** Resolved (2026-10-29). Version is 2.0 in `misc/metadata.md` and 2.0.0 in `.env`; the former is the display form of the latter.

---

## B-09 · `adjust-headings.lua` removes all H3+ from the document structure

**Severity:** Low · **Status:** Open

[filters/adjust-headings.lua](filters/adjust-headings.lua) converts every heading at
level 3 or deeper into bold `Plain` text.

**Consequences.** Those headings disappear from the table of contents, from the docx
navigation pane, from PDF bookmarks, and from the accessibility tree — a bold paragraph
is not a heading to a screen reader. Since `--toc-depth=2` already limits the TOC, the
filter's only remaining effect is the loss of semantic structure.

The filter also keeps traversal state in a module-level mutable (`keep_headings_level`),
which is correct only while pandoc walks `Header` elements in document order. That is
an undocumented assumption worth a comment at minimum.

**Recommendation.** Reconsider whether the demotion is wanted. If it is purely visual,
achieve it with the reference document's heading styles and keep the real heading
elements.

**Resolution:** Resolved by convention (2026-10-29). The paper uses only `#` and `##`, so the filter never fires; it is kept for safety.

---

## B-10 · Build scripts depend on the working directory despite computing absolute paths

**Severity:** Low · **Status:** Open

`build.ps1` carefully resolves everything from `$PSScriptRoot` — then passes
`--lua-filter=./filters/…`, which is relative to the caller's working directory. It
therefore works only when invoked from the repo root, despite appearing not to care.
`build.sh` has the same issue plus `if [ -f .env ]`, which also assumes the root, and
`ps_script=".\\scripts\\generate-pdf.ps1"`, a Windows path hardcoded in a bash script.

**Recommendation.** Resolve the filter paths from the script root like everything else,
and document the required invocation directory in [scripts/README.md](scripts/) if one
is genuinely required.

**Resolution:**

# A — Architecture decisions

---

## A-01 · Token-stream compilation vs transpile-to-host-layout

**Status:** Open · **Blocks:** N-04, N-05, N-13, N-14, N-15

**The problem.** gotime implements NITES by rewriting a NITES layout into a Go layout
string, then delegating to `time.Format` / `time.Parse`. Under that model:

- Literals cannot be escaped, because the Go layout language also treats letters as
  tokens and has no escape of its own (**I-04**).
- Unrecognized tokens cannot be reliably rejected, because anything unmatched is just
  passed to the host (**N-04**).
- Parse semantics — century window, strictness, whitespace, adjacent-field handling —
  are inherited from the host and therefore differ per language (**N-13**, **N-14**,
  **N-15**).

**Option 1 — compile to a token stream.** Parse a NITES layout into a sequence such as
`[Field(year,4), Literal("-"), Field(month,2)]` and render fields directly.

- Literals become trivially safe.
- Error-on-unknown-token comes for free.
- Parse semantics stop being inherited, so they can be specified once and hold across
  languages — which is the entire premise of the spec.
- Cost: loses the host's optimized format path. Mitigable by compiling each layout once
  and caching, which gotime already does.

**Option 2 — escape into the host's own escape mechanism.** Only works where the host
has one. Go does not. Therefore this cannot be the normative answer for a spec that
claims cross-language portability.

**Recommendation: Option 1, stated as the normative implementation model in the spec.**
It resolves five findings at once and is the only model that works in every host
language. Implementations MAY transpile as an optimization where the host layout
language can express the required semantics, but conformance is defined against the
token-stream behavior.

**Decision:**

**Resolution:** Decided (2026-10-29). Token-stream compilation: `Compile`/`MustCompile` with compile-time errors (contents/2.nites/04.grammar.md).

---

# E — Enhancements and positioning

Not defects. These are the arguments that make the work worth publishing, recorded so
the framing does not get lost between sessions.

---

## E-01 · Normative migration tables

**Status:** Open · **Supersedes:** D-08

Publish conversion tables: strftime ↔ Go ↔ LDML ↔ NITES. This is the strongest adoption
lever available, because it lets a developer port an existing format string without
first learning NITES, and it is the page people will link to.

---

## E-02 · Promote the named-layout registry to the normative core

**Status:** Open · **Related:** D-01, N-18

`Format(t, ISO)` beats any format string, and most real usage is a named layout. A
rigorously defined, versioned registry of roughly 20 layouts with exact expansions and
test vectors is:

- more portable than a token language — escaping and tokenization conventions differ per
  host, but a name does not;
- independently testable and conformance-checkable;
- adoptable incrementally, without anyone abandoning ICU.

**Recommendation.** Ship the registry as the normative core and the token language as
the extension, rather than the reverse.

**Resolution:** Adopted (2026-10-29). Named layouts are normative and checked against the vectors.

---

## E-03 · Reposition as an ergonomic surface layer, not an LDML competitor

**Status:** Open · **Related:** D-02

Do not claim to be a universal standard competing with LDML — that is a losing fight and
it is not what makes NITES interesting.

Position NITES as an **ergonomic surface that compiles to the host's native layout**,
which is precisely what gotime already does. This framing is honest, implementable as a
thin shim in any language in a day, requires nobody to abandon ICU, and makes **E-01**
the centrepiece rather than an afterthought.

The defensible thesis: *incumbent format languages optimize for expressive completeness
(LDML ~40 fields, strftime ~40 conversions) and pay for it in writability-from-memory.
Real-world format strings draw from a small subset. There is an unserved need for a
legible surface over the common case with a defined escape hatch to the full thing.*

That is not speculation — it is the observed market. Moment, day.js and date-fns tokens
won over `Intl.DateTimeFormat` in practice despite being strictly less capable, for
exactly this reason.

**Resolution:** Adopted (2026-10-29). Purpose chapter: NITES is deliberately smaller than LDML and does not try to out-express it.

---

## E-04 · Reframe case-insensitivity as "case is never semantic"

**Status:** Open · **Related:** N-12

**Correction (2026-09-12).** An earlier draft of this entry said the provable framing was
"a far stronger pitch than *NITES is intuitive*". That was a bad compression and read as
though intuitiveness should be dropped as a goal. It should not — it is the thesis and
half the acronym. The point is narrower: *intuitiveness is the goal, but "it is intuitive"
is not an argument*, because every predecessor claimed it too. Go's authors believed the
reference date was intuitive; Java's believed `MM`/`mm` was. Name the **mechanism**
instead and let the reader conclude intuitiveness themselves. See [DESIGN.md](DESIGN.md)
§3, which splits the claim into natural / intuitive / hackable and defines each.

Do not claim "case does not matter." Claim: **case is never semantic.**

That is narrow, provable, and valuable. It eliminates a documented bug class: Java's
`mm`/`MM`, `dd`/`DD`, `hh`/`HH` confusion, and the week-year `YYYY` bug that breaks
production systems every late December. *"NITES eliminates an entire category of silent
date bugs"* is a far stronger pitch than *"NITES is intuitive"*, and it is falsifiable.

State the cost honestly: halving the alphabet means fewer letters for more fields, which
forces multi-letter tokens and oddities like `i` for minutes. A spec that names its own
trade-offs reads as engineering; one that does not reads as marketing.

Depends on **I-01** actually being true.

---

## E-05 · Name pictorial isomorphism as the organizing axiom

**Status:** Open

**The format string is a picture of its output.** `yyyy-mm-dd` looks like `2025-07-07`.
`%Y-%m-%d` does not. `2006-01-02` does, but only via an arbitrary memorized instant.

This property is why Excel's format codes have survived forty years among
non-programmers, and it is teachable in one sentence. Name it, make it the axiom, and
judge every design decision against it.

Applied honestly it condemns `hhh`/`hhhh`, `0`/`9`, `y` = last digit, and `ddd` =
day-of-year — which are independently the weakest parts of the design. That convergence
is evidence the axiom is the right one.

**Resolution:** Adopted (2026-10-29). A1, pictorial isomorphism, is the first axiom and parsing is defined as shape-matching against it.

---

# Appendix A — Evidence

Every empirical claim above was measured against `maniartech/gotime` v2 at commit
`2781a4d`, on 2026-09-12, using the reference instant
`2025-07-07 14:30:45.123456789 UTC` unless otherwise noted.

The probe is at [review/evidence/nites_probe_test.go](review/evidence/nites_probe_test.go).
To reproduce, copy it into the root of a gotime checkout and run:

```
go test -run TestNitesProbe -v ./
```

Note that `gotime.Parse` takes `(layout, value)` in that order.

## A.1 Formatting

```
"yyyy-mm-dd hh:ii:ss"    => "2025-07-07 02:30:45"     <- hh is 12-hour (N-07, I-05)
"yyyy-mm-dd hhhh:ii:ss"  => "2025-07-07 14:30:45"
"y"                      => "y"                       <- unimplemented (I-03)
"yb"                     => "yb"
"yt"                     => "yt"
"mb"                     => "7b"                      <- partial match corruption
"w" / "ww" / "wb" / "wt" => "w" / "ww" / "wb" / "wt"  <- week family absent
"hhh"                    => "022"                     <- spec says 15 (I-02)
"ht" / "it" / "st"       => "2t" / "30t" / "45t"
"sb" / "ib"              => "45b" / "30b"
"Day"                    => "Dpmy"                    <- literals destroyed (N-05)
"January"                => "Jpmnupmry"
"Monday, dd mmmm yyyy"   => "M+00n7pmy, 07 July 2025"
"dt mmmm yyyy"           => "7th July 2025"           <- works
```

## A.2 Case-insensitivity (I-01)

```
"yyyy-mm-dd"  => "2025-07-07"
"YYYY-MM-DD"  => "YYYY-MM-DD"
"Yyyy-Mm-Dd"  => "Y25y-M7-D7"
"YyYy-mM-DD"  => "YyYy-7M-DD"
```

## A.3 Timezones (N-01, N-02)

```
UTC    z => "Z"   zz => "UTC"   o => "+00"   oo => "+0000"   ooo => "+00:00"
+05:30 z => "Z"   zz => "IST"   o => "+05"   oo => "+0530"   ooo => "+05:30"
+05:45 z => "Z"   zz => "NPT"   o => "+05"   oo => "+0545"   ooo => "+05:45"
-07:00 z => "Z"   zz => "MST"   o => "-07"   oo => "-0700"   ooo => "-07:00"

"yyyy-mm-ddThhhh:ii:ssz" at +05:30 => "2025-07-07T14:30:45Z"
   true instant: 2025-07-07T09:00:45Z — output is wrong by 5.5 hours
```

## A.4 Parsing (N-13, N-14, N-15)

```
"yy-mm-dd" <- "69-01-02"  => 1969-01-02
"yy-mm-dd" <- "70-01-02"  => 1970-01-02
"yy-mm-dd" <- "25-01-02"  => 2025-01-02
"md"       <- "712"       => ERR: month out of range
"mdyyyy"   <- "7122025"   => ERR: month out of range
"yyyy-mm-dd" <- "2025-13-45" => ERR: month out of range
"yyyy-mm-dd" <- "2025-02-30" => ERR: day out of range
"yyyy-mm-ddThhhh:ii:sso"   <- "2025-07-07T14:30:45+05:30" => ERR: extra text ":30"
"yyyy-mm-ddThhhh:ii:ssooo" <- "2025-07-07T14:30:45+05:30" => OK
```

## A.5 Escaping (I-04, N-05)

```
"\J\a\n\u\a\r\y dd"  =>  "July 07"      (expected "January 07")
```
