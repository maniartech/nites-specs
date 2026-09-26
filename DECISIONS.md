# NITES 2.0 — Decision Record

Every design decision taken for NITES 2.0, with the reasoning and the alternatives that
were rejected. This is the *why*; [DESIGN.md](DESIGN.md) is the *what*.

**Status:** all decisions below are **finalised** unless marked otherwise.
Open questions are collected in §Open at the end.

IDs are stable (`DEC-nn`) and are referenced from commit messages. Do not renumber.
Findings in [REVIEW.md](REVIEW.md) are cross-referenced where a decision resolves one.

---

## Scope and process

### DEC-01 · Clean slate — 1.0 compatibility is not a constraint

NITES 1.0's specifier set may be broken freely. Old tokens are kept only as deprecated
aliases where that is free; nothing is preserved for its own sake.

**Why.** 1.0's defects are structural, not cosmetic — a lossy timezone family, a
convention with more exceptions than instances, and a tokenizer that silently corrupted.
Any of the individually "safe" fixes would have left the language incoherent. Repairing
it incrementally would have cost more than rebuilding and produced a worse result.

**Consequence.** The reference implementation needs a major version. That is accepted.

---

### DEC-02 · The specification leads; implementations follow

gotime is off the critical path. The spec is designed on its merits and implementations
sync afterwards.

**Why.** The alternative — designing around what one implementation already does — is how
1.0's accidents (Go's century window, Go's `0`/`9` fractions, Go's escaping limits) became
de-facto specification. A cross-language standard cannot inherit one host's quirks.

**Consequence.** The `I-` series in REVIEW.md is parked until the design settles.

---

## What the language claims

### DEC-03 · The claim is three separate properties, each defined

**Natural**, **intuitive** and **hackable** are distinct and are defined separately in
[DESIGN.md §3](DESIGN.md). 1.0 conflated them and asserted all three, which weakened each.

- **Natural** — no translation layer. `%Y-%m-%d` is a code you translate; `2006-01-02` is
  a reference you recall; `yyyy-mm-dd` is a picture you read. A property of the *notation*.
- **Intuitive** — an untrained first guess is accepted. A property of *first contact*.
- **Hackable** — one worked example plus one rule yields the rest. A property of the
  *rule system*.

**Why.** "It is intuitive" is unfalsifiable, and every predecessor claimed it sincerely —
Go's authors believed the reference date was intuitive; Java's believed `MM`/`mm` was.
The claim does no work. Naming the *mechanism* lets a reader verify it and conclude
intuitiveness themselves.

**This does not demote intuitiveness.** It is the thesis and half the acronym; it is
axiom A1. What changes is that it is now argued rather than asserted.

Resolves **D-18** (hackable was load-bearing and never defined), revises **E-04**.

---

### DEC-04 · Hackability is the load-bearing property

Where the three conflict, hackability wins.

**Why.** Guessability only ever reaches the conventional handful — `yyyy`, `mm`, `dd`,
`hh`, `ss`, `mmm`. Hackability reaches the whole grid. `i` for minute is not guessable,
but see `hh:ii:ss` once and the entire minute family follows from a rule already known.

**Hackability is what makes the non-guessable specifiers acceptable.** The honest claim is
not "every specifier is obvious" but "one example plus one rule yields the rest".

The model is the hackable URL: chop `/2026/03/14/` to `/2026/03/` and land somewhere
sensible. NITES hacks on two axes — repetition (detail of the same unit) and letter
(which unit), with modifiers as a third.

---

### DEC-05 · A failed hack must 404, never return the wrong page

Loud, rule-naming errors are a **precondition of hackability**, not a separate safety
concern.

**Why.** A hackable URL scheme does not require every URL to exist; it requires that
hacking to one that does not returns 404 rather than HTTP 200 with the wrong page. 1.0
returned 200 with the wrong page: `mb` → `7b`, `ddd` silently switched unit. The hack did
not fail, it *lied* — which teaches the reader the rules cannot be trusted, destroying
the property the language rests on.

**Consequence.** Grid **predictability**, not grid **completeness**. 1.0's `yt`, `it`,
`st`, `wt` came from the grid instinct, which is right, applied without a stopping rule.
Every cell tried must work or fail loudly; not every cell must exist.

---

### DEC-06 · Case is never semantic

Layouts fold to lower case before tokenizing.

**Why.** Eliminates a documented bug class (Java's `MM`/`mm`, `HH`/`hh`) and widens the
set of naive first guesses that succeed — it serves *intuitive* directly.

**Cost, stated openly.** A case-insensitive alphabet has half the symbols, which is why
minutes are `i` and the 12-hour clock is `g` rather than cased variants. DEC-04 is what
makes that cost bearable.

---

## Tokenization

### DEC-07 · A run of one letter is always a single token — never split

An unused rung is an error. The run is never re-read as a combination of shorter tokens.

**Why.** Without this, a backtracking tokenizer emits `hhh` → `"1717"`, `sss` → `"2626"`,
`iii` → `"099"` — plausible output that passes code review. Not hypothetical: it is the
mechanism behind 1.0's `hhh` → `"022"` (`hh`=`"02"` plus `h`=`"2"`), logged as **I-02**.

**It is also the simpler implementation.** Taking a run of identical characters is one
forward scan with no dictionary; longest-defined-prefix matching requires backtracking
against the width table. No-split is both safer and cheaper — there was no trade.

**Consequence.** Gaps in a ladder are harmless, so a unit may use only the rungs it needs
(DEC-11).

Resolves **N-04**, **I-02**.

---

### DEC-08 · Invalid layouts are compile-time errors, and the error names the rule

Unknown letter, unused rung, misapplied modifier, ambiguous adjacency, unmatched bracket
and format-only-token-in-a-parse-layout are all errors, raised once when the layout is
compiled.

Error text is part of the specification: an implementation **MUST** name the offending
token and **SHOULD** name the rule or the rung intended. `hhh` earns a bespoke message
naming the 1.0 migration, being the likeliest typo in the language.

**Why.** Per DEC-05, a failed hack must teach. *"Invalid format"* leaves the reader no
better off than the silent corruption it replaced.

**Rejected:** warn-and-continue — warnings are ignored in practice and would not have
prevented any drift documented in REVIEW.md.

---

### DEC-09 · Errors surface through `Compile` / `MustCompile`

```
Compile(layout) (Layout, error)     // checked
MustCompile(layout) Layout          // panics — for constants
```

**Why.** `Format(t, layout) string` has no error channel. This is `regexp`'s shape, which
every developer already knows, and it matches what implementations do anyway — layouts are
compiled once and cached, so `Compile` names a step that is already happening. Panicking
on an invalid *constant* is correct: it fails on first call in development rather than
silently in production with wrong data.

**This is the honest cost of DEC-08** and is recorded as such rather than discovered later.

---

## The specifier grid

### DEC-10 · One uniform ladder

| Rung | Meaning |
|---|---|
| 1 | the number, unpadded |
| 2 | the number, zero-padded to 2 |
| 3 | the **short name** (3 letters), where the unit has one |
| 4 | the **full name**, where the unit has one |

Three m's give the three-letter month; three d's give the three-letter day. Each unit
declares which rungs it uses; unused rungs are errors (DEC-07).

**Why.** This is the rule the grid is hacked along (DEC-04). It is also the most
universally recognised convention in the field — Java, C#, LDML, Excel, Moment and day.js
all share the name rungs.

**Two deliberate exceptions,** both conventional, so a hacker who trips on them lands
where every other language they have used would put them:

1. Rungs 3–4 select *names* rather than widths.
2. `yy` truncates instead of padding — the only truncating specifier.

Resolves **N-09**.

---

### DEC-11 · The year uses rungs 2 and 4 only

`yy` and `yyyy`. Both `y` and `yyy` are errors.

**Why.** A one-digit year is the useless "last digit" 1.0 shipped, where 2016 and 2026
render identically. A three-digit year is never correct. The year's two rungs are the two
widths that exist in the world, and the repetition count equals the output width exactly —
`yy` is 2 characters, `yyyy` is 4.

Safe only because of DEC-07: without it, `yyy` would silently become `yy`+`y` → `"262026"`.

Resolves **N-10**.

---

### DEC-12 · `ddd`/`dddd` are the weekday; there is no separate weekday letter

**Why.** The weekday is the day's *name*. The 14th of March 2026 *is* Saturday, exactly as
month 3 *is* March. A unit gets one letter and its name lives on rungs 3 and 4 — the same
shape as `mmm`/`mmmm`. This is the C#, Excel, VBA and Moment convention, already in most
developers' fingers.

**This sharpens what A3 forbids.** Rendering a unit as a name instead of a number is a
*rendering* change and is fine. 1.0's `ddd` switched from day-of-month to day-of-**year** —
a different *unit*, with no signal. That is the violation. Day-of-year keeps its own
letter (`j`) precisely because it is a different unit.

**Consequence.** No standalone weekday number; it survives inside `isoweekdate`.

Resolves **N-06**.

---

### DEC-13 · `hh` is the 24-hour clock; `g`/`gg` is the 12-hour clock

**Why.** `hh:ii:ss` is the form every developer writes first, and under 1.0 it rendered
14:30:45 as `02:30:45` with no AM/PM marker — unrecoverable. gotime's own documentation
got this wrong, which is strong evidence the old default was a trap rather than a
preference. ISO 8601, RFC 3339, SQL and every log format use 24-hour.

**Rejected:** a cased variant (dead under DEC-06); `h12`/`hh12`, which is unmistakable but
puts digits into the token space where digits are otherwise always literal (DEC-17).

`g` takes PHP's precedent. It remains the weakest mnemonic in the language — see §Open.

Resolves **N-07**, **D-16**.

---

### DEC-14 · `i` stays for minutes

**Why.** `i` is PHP's `date()` convention, so it has as much precedent as `n` has in
Pascal/Delphi and Oracle's `MI`. With case non-semantic, some letter must lose the `m`
collision, and `m` is worth more to month than to minute because months appear in more
layouts. `n` is not measurably more memorable.

**What changes is the claim, not the letter.** `i` is not *guessable* and the spec must
not say it is; it is *hackable* (DEC-04), which is sufficient.

Revises **N-12**, which earlier called `i` indefensible. That was wrong on the facts.

---

### DEC-15 · Fractional seconds are `f`…`fffffffff`

`0` and `9` are retired.

**Why.** Digits violated the one rule the language states. The spec defined bare `0` as a
specifier with no required decimal point, making any literal digit ambiguous. And counting
zeros cannot express milli/micro/nano distinctly, which the named layouts demand.

**Preserved:** the pad-vs-trim distinction `0`/`9` encoded is useful and is retained via
named layouts (see §Open for the loose form).

**Bonus.** All digits are now literal — which 1.0 could not say.

Resolves **N-08**.

---

### DEC-16 · Day-of-year is `j`/`jjj`

**Why.** It is a genuinely different unit from the day, so under DEC-12 it needs its own
letter. Precedent: strftime's `%j`.

---

### DEC-17 · Modifiers are `b`, `t`, `u`; unused letters are reserved

One trailing modifier per token: `b` blank-pad (numeric, width ≥ 2), `t` ordinal (numeric,
width 1, format-only), `u` uppercase (name-producing only).

`c`, `e`, `k`, `l`, `n`, `p`, `r`, `w`, `x` and every other letter are unassigned and
error on use.

**Why reserve.** Every letter not reserved now is one a future version cannot assign
without breaking someone's layout. Cheap now, impossible later — the mistake 1.0 made by
leaving the alphabet open.

Resolves **D-10**.

---

## Literals and escaping

### DEC-18 · Literals are square-bracketed

`[T]`, `[GMT]`, `[Week]`. Every non-letter is already literal and needs nothing.

**Why brackets rather than the LDML/Java single quote** — which was the earlier proposal
here and was reversed:

1. **Host-language collision.** `'`, `"` and the backtick are all string delimiters in
   some host language. A layout is written as a string constant, so a quote delimiter
   forces a second layer of escaping in exactly the languages NITES most wants to reach.
   `[` and `]` are string delimiters nowhere.
2. **Closer prior art.** Moment.js and day.js use `[...]`, and NITES 2.0 has converged on
   the Moment family anyway — `yyyy-mm-dd` tokens, `ddd`/`dddd` weekday (DEC-12).
3. **It removes an awkward corner.** A possessive is `dddd['s]` rather than LDML's
   `dddd'''s'`, because the apostrophe is a non-letter and needs no escaping.

**Known clash:** Java's `DateTimeFormatterBuilder` uses `[...]` for optional sections.
NITES has none, so there is no internal ambiguity — but it belongs in the migration notes.

Resolves **N-05**.

---

### DEC-19 · Brackets are escaped by doubling; there is no second escape mechanism

`[[` is a literal `[`; `]]` is a literal `]`. The common case is the bracketed timestamp
most log lines use: `[[yyyy-mm-dd hh:ii:ss]]` → `[2026-03-14 17:09:26]`.

Positionally:

| | `[` | `]` |
|---|---|---|
| outside a run | `[[` literal; single `[` opens | `]]` literal; single `]` is an **error** |
| inside a run | always literal — runs do not nest | `]]` literal; single `]` closes |

**Why doubling.** One character of lookahead decides every case, so the scanner stays a
single forward pass with no backtracking — the same property as DEC-07.

**Why an unmatched `]` errors** rather than being literal: per DEC-05, and because
brackets essentially never appear as text in a date format, so strictness costs nothing
real and catches `[GMT]]` written by mistake.

**No backslash escape.** 1.0 had one; it was unusable beyond a single character (seven
escapes to write one word) and architecturally broken besides. Two mechanisms would mean
two rules and an interaction to get wrong.

---

## Semantics

### DEC-20 · `z` never lies, and there is no hours-only offset

- `z`/`zz` — ISO designator, emitting `Z` **only** when the offset is exactly zero.
- `o`/`oo` — plain numeric offset, never `Z`.
- `v`/`vv` — zone abbreviation (format-only) and IANA identifier.

**Why.** 1.0's `z` was an unconditional literal `Z`, so every non-UTC timestamp claimed
UTC and parsed back cleanly — silent corruption of 5.5 hours for IST. 1.0's `o` truncated
sub-hour offsets, losing civil time for India, Nepal, Iran, Newfoundland, Chatham and
parts of Australia.

Hours-only offsets are removed rather than documented, per DEC-05.

Resolves **N-01**, **N-02**, **N-03**.

---

### DEC-21 · Loose ISO week fields do not exist

There is no week-number or week-year specifier. The only way to emit an ISO week is the
`isoweekdate` named layout, which carries its own year.

**Why.** The only correct use of a week number is inside a complete week date. Pairing one
with the *calendar* year is a bug that recurs every late December — 2024-12-30 is in ISO
week 1 of **2025**. Rather than ship the footgun with a warning, the bug is made
unrepresentable (DEC-05).

**Cost, accepted:** NITES cannot express `2026-W11` alone.

Resolves **N-11**.

---

### DEC-22 · Parse semantics are pinned normatively

- **Century window** `00`–`68` → 2000s, `69`–`99` → 1900s. Implementations **MUST NOT**
  make it configurable.
- **Strict validation.** `2026-02-30` is rejected. No lenient mode.
- **No implicit whitespace flexibility.**
- **Derived fields** (`q`, the name rungs) validate on input but cannot determine the
  date. `j` can — `yyyy-jjj` is the ISO ordinal date.
- **Round-trip is guaranteed** for layouts of round-trippable specifiers.

**Why.** Unpinned defaults are how the same string comes to mean different instants in
different languages — the precise failure NITES exists to prevent. A configurable window
reintroduces the divergence, so it is forbidden rather than merely discouraged.

Resolves **N-13**, **N-14**, **N-15**, **N-16**, **N-17**.

---

### DEC-23 · en-US core, with a defined locale extension point

v1 defines exact en-US output for every name-producing specifier, so conformance is fully
testable without a locale database. An implementation MAY accept a locale that substitutes
the name tables and the ordinal rule; absent one, en-US is used.

Nothing else is locale-dependent — digits, padding, separators and field order come from
the layout, never the locale.

**Why.** Delegating names to CLDR on day one reintroduces the complexity NITES exists to
avoid; "thin ergonomic layer" and "locale engine" are different products. Defining the
extension point now means adding locales later is not a breaking change.

Resolves **N-20**, **D-03**.

---

## Conformance

### DEC-24 · Conformance is anchored on one reference instant

```
2026-03-14T17:09:26.535897932+05:30     zone: Asia/Kolkata
```

Chosen so **every numeric field has a distinct value** — year 2026, quarter 1, month 3,
day 14, day-of-year 73, hour-24 17, hour-12 5, minute 9, second 26 — so a field-swap bug
cannot hide. It is a Saturday, it is not UTC, its offset is a half-hour offset, its hour
is in the afternoon, and its minute is a single digit so padding is exercised.

The zone **MUST** be the IANA zone, not a bare `+05:30` offset: a fixed-offset zone
carries no identifier, so `vv` would be unproducible and the suite untestable.

Resolves **D-06**.

---

### DEC-25 · Expected values are computed, never hand-written

[conformance/vectors.json](conformance/vectors.json) is generated by
[conformance/generate.go](conformance/generate.go) — 42 specifiers, 16 named layouts and
7 escaping examples. Every value in DESIGN.md is checked against it.

**Why.** A hand-typed conformance table drifts from arithmetic error, and a table in a PDF
cannot run in CI. This is the artefact that would have caught every drift item in
REVIEW.md's `I-` series at review time.

Resolves **D-07**.

---

### DEC-26 · Named layouts are the normative core, each defined once, in NITES

Each registry entry has exactly one definition, written as a NITES layout string rather
than prose, plus its expected output.

**Why.** Most real usage is a named layout, and a name is more portable across hosts than
a token language. 1.0's registry defined `date` two contradictory ways and described
layouts in prose using `MM` for both month and minute — reproducing, inside the spec, the
exact ambiguity the paper exists to eliminate.

`http` converts to UTC before formatting per RFC 7231; that is part of the definition, not
a caller responsibility.

Resolves **D-01**, **N-18**.

---

## Open

Not yet decided. Listed so they are visible rather than forgotten.

| # | Question | Notes |
|---|---|---|
| 1 | **`g` for the 12-hour clock** | PHP precedent, but the weakest mnemonic in the language. Alternative `hh12` is unmistakable but puts digits in the token space. |
| 2 | **`qqqq` = `1st quarter`** | The only full name that is not a proper noun, and it overlaps conceptually with the `t` ordinal modifier. Alternative: `Quarter 1`. |
| 3 | **`j` for day-of-year** | No precedent except strftime's `%j` — probably enough. |
| 4 | **`v`/`vv` split for zone names** | Confirm abbreviation at rung 1, IANA identifier at rung 2. |
| 5 | **Java bracket clash** | `[...]` is optional-sections in `DateTimeFormatterBuilder`. Needs a line in the migration notes. |
| 6 | **Trailing-zero-trimmed fractions** | Currently only via named layouts. Would become a modifier if demand appears. |
| 7 | **Era specifier** | `e` reserved; not defined in v1. |
| 8 | **Making intuitiveness measurable** | Predict/produce tests without documentation, scored head-to-head against strftime, Go and LDML. Would turn the acronym's central word from an assertion into a result, and would be novel — no comparative usability data on date-format languages appears to exist. |

---

## Decisions reversed during design

Recorded because the reasoning matters more than the outcome.

| Was | Became | Why it changed |
|---|---|---|
| Minutes should move from `i` to `n` | `i` stays (DEC-14) | `i` has PHP precedent; the switch was a coin-flip gain for a total break. The original claim that `i` is "indefensible" was wrong on the facts. |
| Single-quote literals, LDML style | Square brackets (DEC-18) | Quotes, double quotes and backticks are all host string delimiters; Moment's `[...]` is closer prior art and removes the apostrophe corner. |
| Intuitiveness should be replaced by a falsifiable claim | Intuitiveness is the goal; the *assertion* is what gets replaced by a mechanism (DEC-03) | The original phrasing implied dropping the thesis. It is half the acronym and axiom A1. |
| `ddd` must never be the weekday, because repetition must not change field | `ddd` is the weekday (DEC-12) | The real line is unit vs rendering. Name-of-the-unit is a rendering change; day-of-month → day-of-year is a unit change. |
| Run-splitting is a legitimate trade for a simpler tokenizer | Never split (DEC-07) | Splitting requires backtracking; no-split is a single forward scan. It is simpler *and* safer, so there was no trade. |
