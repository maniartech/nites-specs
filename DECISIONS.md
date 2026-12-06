# NITES 2.0 — Decision Record

Every design decision taken for NITES 2.0, with the reasoning and the alternatives that
were rejected. This is the *why*; [DESIGN.md](DESIGN.md) is the *what*.

**Status:** all decisions below are **finalised** unless marked otherwise. Superseded
decisions are kept in place and marked, never deleted — the reversal history is the most
useful part of this file. Open questions are collected in §Open at the end.

**Last reconciled with DESIGN.md:** 2026-09-27.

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
minutes are `i` and the 24-hour clock is `hu` rather than cased variants. DEC-04 is what
makes that cost bearable.

---

## Tokenization

### DEC-07 · A run of one letter is always a single token — never split

An unused rung is an error. The run is never re-read as a combination of shorter tokens.

**Why.** Without this, a backtracking tokenizer emits `hhh` → `"055"`, `sss` → `"2626"`,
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

> **Amended** by DEC-29 (modifiers replace the last character) and DEC-34 (three
> exceptions, not two). The ladder itself stands.

| Rung | Meaning |
|---|---|
| 1 | the number, unpadded |
| 2 | the number, zero-padded to 2 |
| 3 | the **short name** (3 letters), where the unit has one |
| 4 | the **full name**, where the unit has one |

Three m's give the three-letter month; three w's give the three-letter weekday. Each unit
declares which rungs it uses; unused rungs are errors (DEC-07).

**Why.** This is the rule the grid is hacked along (DEC-04). It is also the most
universally recognised convention in the field — Java, C#, LDML, Excel, Moment and day.js
all share the name rungs.

**Three deliberate exceptions,** all conventional, so a hacker who trips on one lands where
every other language they have used would put them:

1. Rungs 3–4 select *names* rather than widths.
2. `yy` truncates instead of padding — the only truncating specifier.
3. `t` ordinals are width-agnostic — `dt` is two characters and emits `14th`.

Stated generally: **the rung selects which form of the unit you get.** For most units the
forms are widths; for units with names, rungs 3 and 4 are the names.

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

> **SUPERSEDED by DEC-28** (2026-09-13). Kept for the record — the reasoning below is why it
> was first chosen, and DEC-28 records why it changed.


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

> **SUPERSEDED by DEC-27** (2026-09-13). Kept for the record — the reasoning below is why it
> was first chosen, and DEC-27 records why it changed.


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

**Preserved:** the pad-vs-trim distinction `0`/`9` encoded is useful and is retained by the
`c` modifier (DEC-31).

**Bonus.** All digits are now literal — which 1.0 could not say.

Resolves **N-08**.

---

### DEC-16 · Day-of-year is `j`/`jjj`

**Why.** It is a genuinely different unit from the day of month, so it needs its own
letter. Precedent: strftime's `%j`.

---

### DEC-17 · Modifiers are `b`, `t`, `u`; unused letters are reserved

> **SUPERSEDED in part** (2026-09-13). *How* modifiers attach is replaced by DEC-29 —
> they replace the last character rather than trailing. The set gains `c` (DEC-31).
> `w` is now assigned (DEC-28) and `g` is now unassigned (DEC-27). The reservation
> principle below stands unchanged.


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
   the Moment family anyway — `yyyy-mm-dd` tokens, `www`/`wwww` weekday names.
3. **It removes an awkward corner.** A possessive is `wwww['s]` rather than LDML's
   `wwww'''s'`, because the apostrophe is a non-letter and needs no escaping.

**Known clash:** Java's `DateTimeFormatterBuilder` uses `[...]` for optional sections.
NITES has none, so there is no internal ambiguity — but it belongs in the migration notes.

Resolves **N-05**.

---

### DEC-19 · Brackets are escaped by doubling; there is no second escape mechanism

`[[` is a literal `[`; `]]` is a literal `]`. The common case is the bracketed timestamp
most log lines use: `[[yyyy-mm-dd hu:ii:ss]]` → `[2026-03-14 17:09:26]`.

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
- **Derived fields** (`q`, `w`, the name rungs, a marker beside `hu`) validate on input but
  cannot determine the date. `j` can — `yyyy-jjj` is the ISO ordinal date.
- **Round-trip is guaranteed** for layouts of round-trippable specifiers. `yy` is
  conditionally round-trippable — only inside the century window.
- **Absent fields** default to year 1, month 1, day 1, `00:00:00.000000000`, UTC.
- **Leap seconds are rejected** — `:60` is not a valid second.

Extended by DEC-33 (locality), DEC-34 (shape matching), DEC-35 (12-hour without a marker)
and DEC-36 (names read in any case).

**Why.** Unpinned defaults are how the same string comes to mean different instants in
different languages — the precise failure NITES exists to prevent. A configurable window
reintroduces the divergence, so it is forbidden rather than merely discouraged.

Resolves **N-13**, **N-14**, **N-15**, **N-16**, **N-17**.

---

### DEC-23 · en-US core, with a defined locale extension point

> **Amended** by DEC-37, which locks the approach and says what a language pack contains.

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

### DEC-24 · Conformance is anchored on reference instants

> **Amended** (2026-09-13): there are now **two** instants — see the end of this entry.

```
2026-03-14T17:09:26.535897932+05:30     zone: Asia/Kolkata
```

Chosen so **every numeric field has a distinct value** — year 2026, quarter 1, month 3,
day 14, day-of-year 73, hour-24 17, hour-12 5, minute 9, second 26 — so a field-swap bug
cannot hide. It is a Saturday, it is not UTC, its offset is a half-hour offset, its hour
is in the afternoon, and its minute is a single digit so padding is exercised.

The zone **MUST** be the IANA zone, not a bare `+05:30` offset: a fixed-offset zone
carries no identifier, so `vv` would be unproducible and the suite untestable.

**A second instant was added** once the 12- and 24-hour clocks became separate tokens:

```
2026-02-05T06:07:08+05:30     zone: Asia/Kolkata
```

Every field is a single digit, so padding is observable everywhere. **Neither instant alone
is sufficient:** the primary separates the clocks (`h`→`5`, `hu`→`17`) but cannot show
single-digit padding; the secondary shows padding (`hh`→`06`, `h`→`6`) but cannot separate
the clocks, since both read `6` in the morning.

Resolves **D-06**.

---

### DEC-25 · Expected values are computed, never hand-written

[conformance/vectors.json](conformance/vectors.json) is generated by
[conformance/generate.go](conformance/generate.go) — 52 specifiers, 16 named layouts,
7 escaping, 6 fraction and 26 padding examples across the two instants. Every value in
DESIGN.md is checked against it.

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

`http` converts to UTC before formatting per RFC 7231. That conversion is not expressible
in its definition string, so `http` is marked intrinsic (DEC-39, DI-29).

Resolves **D-01**, **N-18**.

---

## Decided after the first draft

Everything below was settled after DECISIONS.md was first written (2026-09-12). Four of the
six changes to the grid share one reason, worth stating once:

> **Preserving a 1.0 spelling turns a migration hazard into a non-event.** A token that
> keeps its 1.0 meaning cannot surprise anyone; a token that changes meaning *while staying
> valid* surprises silently, which no error can catch. So wherever a 1.0 spelling could be
> kept, it was — `hh`, `www`/`wwww`, `aa` — and where one had to go, it was made an error
> rather than given a new meaning — `ddd`, `a`.

That is a stronger reason than familiarity, and it is why only one silently-changing layout
remains between 1.0 and 2.0 (`.000`, DEC-38).

---

### DEC-27 · Hours: `h`/`hh` are the 12-hour clock, `hu` is the 24-hour clock

Supersedes DEC-13.

```
h   -> 5      12-hour, unpadded
hh  -> 05     12-hour, padded
hu  -> 17     24-hour
```

**Why.** `hh` meant the 12-hour clock in 1.0; keeping it removes a silent migration trap
(see above). The 24-hour clock then needed a short spelling: `hhh`/`hhhh` made the
commonest machine format the most verbose token in the language, and `yyyymmddhhhhiiss` is
hard to read. `hu` is two characters for two digits, so the width mnemonic holds, and
`compact` becomes `yyyymmddhuiiss`. `g` is gone.

**Rejected:** `k`/`kk` for the 24-hour clock (LDML precedent, keeps `u` single-meaning,
allows `kb`). The author preferred one letter per unit.

**Accepted cost:** no blank-padded 24-hour form — `hu` has spent the modifier slot. Rare in
practice.

Resolves **N-07**, **I-02**, **DI-06**.

---

### DEC-28 · The `w` family is the weekday; `d` is day of month only

Supersedes DEC-12.

```
w -> 6    ww -> 06    www -> Sat    wwww -> Saturday
```

`ddd` and `dddd` are errors.

**Why.** `www`/`wwww` meant the weekday in 1.0; keeping them removes a silent migration
trap. And `ddd` meant day-of-*year* in 1.0 — giving it a new valid meaning would have been
a silent change, whereas making it an error makes the migration loud, with a message that
names both replacements. `w` is also cleaner than in 1.0, which overloaded it with
week-of-year; with week fields gone (DEC-21), `w` is one unit with a full ladder.

Resolves **N-06**.

---

### DEC-29 · A modifier replaces the last character; a token's length is its rung

Supersedes DEC-17's attachment rule.

```
mmm  -> Mar      mmu   -> MAR      (both rung 3)
mmmm -> March    mmmu  -> MARCH    (both rung 4)
dd   -> 05       db    -> " 5"     (both rung 2)
```

**Why.** Appending would make `mmmu` four characters but rung 3, breaking the rule that the
token's length is its rung. Replacing keeps the rule for every token, modified or not, and
recovers 1.0's own spellings for blank-pad and ordinals (`db`, `dt`, `mt`).

**Accepted cost:** a rung-1 token cannot carry a modifier — the modifier needs a character
to replace.

---

### DEC-30 · `aa` writes `PM`, exactly as 1.0; no `au`, no lowercase modifier

```
aa -> PM    (reads PM, pm, Pm)
```

Rung 1 (`a`) is **reserved** and an error. `au` is an error — `aa` is already uppercase.

**Why.** `aa` = `PM` is 1.0's spelling, so it cannot surprise anyone. `a` meant `pm` in 1.0;
giving it any other meaning would be silent, so it errors instead. A lowercase `pm` would
need a new modifier (`l`); it was left out to keep v1 small and can be added later without
breaking anything.

**Reversal path:** this went `a`=`pm` → `aa`=`pm`/`au`=`PM` → `a`=`p` narrow → `aa`=`PM`.
Each step fixed one problem; the last is the only one with no silent-migration cost.

Resolves **DI-22**.

---

### DEC-31 · `c` is the compact-fraction modifier

```
ffc        -> 12          for .120   (up to 3 digits, trailing zeros dropped)
ffffffffc  -> 5           for .500   (up to 9 digits)
ffffffffc  -> 0           for .000   (never below one digit)
```

**Why.** RFC 3339 allows any number of fractional digits, and NITES is a general-purpose
format, so it must be able to produce them. Never trimming below one digit matches RFC
3339's `1*DIGIT` and means `.fffc` can never leave a dangling decimal point.

Read the token's *length*, not its f's: `ffc` is three characters, so three digits.

---

### DEC-32 · Blank-pad wherever the value can be narrower than the rung

`qb`, `mb`, `db`, `wb`, `hb`, `ib`, `sb`, `jjb` are all legal.

**Why.** Symmetry: wherever there is a zero-padded form, there is a space-padded one. The
rule gives principled exclusions rather than arbitrary ones — `yb` is an error because
`yy` is always exactly two digits; fractions and zone forms are fixed-width; names are not
numbers; `hu` has no modifier slot left (DEC-27).

Resolves **DI-15**.

---

### DEC-33 · Tokens are local (axiom A6)

Every token reads or writes only its own field. No token inspects another, and no token's
meaning depends on what else the layout contains. Fields are combined once, at resolution.

**Why.** A hackability property first: if `hh` meant something different depending on
whether `aa` appeared later, you would have to read a whole layout to know what any part of
it did. It also has teeth — it forbids rules of the form *"X requires Y elsewhere"*, and it
is why an earlier draft's "12-hour requires a marker" error was deleted rather than
refined. Derived fields turn out to be the same mechanism.

**Open edge:** A6 governs token *meaning*, not compile-time *well-formedness* — the
adjacency check is still allowed. DESIGN.md A6 now says so (DEC-39, DI-31).

---

### DEC-34 · A layout is a shape template; there are no optional sections

`hh:ii` matches `12:05` and does **not** match `12:05 AM`; `hh:ii aa` matches `12:05 AM`
and does not match `12:05`.

**Why.** It is axiom A1 run backwards. A layout is a picture of its output, so it is equally
a picture of its input, and parsing is matching against that picture. Optional sections
fall out rather than being separately forbidden: a picture with optional parts is not a
picture of anything in particular.

---

### DEC-35 · A 12-hour layout without a marker: nothing is guessed, nothing is transformed

| Layout | Accepts | `12:05` gives |
|---|---|---|
| `hh:ii` | hours 1–12 | `12:05` — no marker, so no transformation |
| `hh:ii aa` | hours 1–12 | `00:05` for `12:05 AM` |
| `hu:ii` | hours 0–23 | `12:05` |

**Why.** Follows directly from DEC-33 and DEC-34: the hour token contributes its hour; a
marker, if the layout has one, contributes a meridiem; resolution combines what is there.
`hh:ii` still does real work — it rejects `17:09`, because 17 is not a 12-hour reading.

**Reversal path:** the author first said "assume AM" (silently wrong half the time); the
reviewer then proposed a compile error, misreading *"when the user doesn't write it, ignore
it"* — which meant ignore the **marker**, not require one.

Resolves **DI-04**.

---

### DEC-36 · Names are read in any case and written in canonical case

Reading: month, weekday and quarter names and the am/pm marker match case-insensitively —
`MAR`, `Mar`, `mar` are the same. Writing: always the canonical form (`Mar`, `Saturday`,
`PM`). Names are read by **longest match** against that rung's set.

**Why.** Real input has inconsistent casing; strict matching would make `12:05 pm` fail
against a layout that writes `PM`. Case modifiers therefore affect writing only.

In v1 every name is English, so this is plain ASCII case-insensitivity — no Unicode
dependency.

Resolves **DI-30**.

---

### DEC-37 · English only in v1; other languages are added later, only additively

Locks DEC-23.

A language pack will contain: the name lists, an **ordinal rule** (not a suffix list), and a
case-insensitive matching rule — recommended as Unicode default case folding after NFC, with
no Turkish tailoring unless the pack asks for it. Every pack must obey two rules: **accents
are never ignored** (`Marz` is not `März`), and **names within a rung stay distinct** once
case is ignored.

Three needs are recorded for later, none affecting v1: ordinals follow a rule rather than a
suffix (`14th`, `14.`, `14e`); short names are not always three letters (`janv.`); some
languages change a month's form inside a date (Russian `март` / `14 марта`).

**Why.** The layout never changes; only the words do. Anything that keeps that true is
additive and can wait.

---

### DEC-38 · Migration is a written guide for gotime users, not a tool

**Why.** After DEC-27, DEC-28 and DEC-30, exactly **one** 1.0 layout changes meaning while
staying valid: digit runs like `.000`, which were fractional seconds in 1.0 and are literal
digits in 2.0. Everything else is either unchanged or now an error that names its
replacement. One silent change is well served by one prominent warning in a guide; a tool
would be disproportionate.

The guide is written when gotime syncs to 2.0 (DEC-02). gotime is already on v2, so that
release will most likely be gotime v3.

Resolves **DI-05**.

---

### DEC-39 · Small gaps closed by default (2026-10-29)

Seven loose ends, settled with the recommended defaults.

1. **Rung table is normative** (DI-14). DESIGN.md §4 now tabulates unit × rung → form or
   error, so `yyy`, `ddd`, `jj`, `hhhhh` and `qqqqq` behave identically everywhere.
2. **Era stays reserved** (DI-07). BC dates are rare; `e` costs nothing to hold.
3. **`qqqq` stays `1st quarter`** (DI-08, DI-13). It matches LDML's en-US value, so a later
   move to CLDR names changes nothing. The ordinal rule living in two places is noted for
   the locale hook, not fixed.
4. **`yyyb` is an error** (DI-28). `yyyy` always zero-pads to four digits (`0999`), so
   blank-padding can never apply — the same reason `yb` is an error. No third reference
   instant is needed and no year range is declared out of scope.
5. **`http` is intrinsic** (DI-29). Its UTC conversion cannot be written in a layout
   string, so the registry honestly has two kinds of entry.
6. **A6 governs token semantics, not layout well-formedness** (DI-31). Compile-time checks
   such as ambiguous adjacency may inspect the whole layout; nothing at format or parse
   time may.
7. **`qqu` is an error.** `Q1` is already uppercase, so `u` there would change nothing —
   the same reasoning that makes `au` an error.


### DEC-40 · Decisions on the independent review (2026-12-06)

The independent review of the paper (REVIEW-2.0.md, 78 findings) needed eleven author
decisions. Each is recorded there in full, with the options and the reasoning; this is the
summary.

1. **P-1, NITES never interferes** (R-13). The paper fixes what a layout means. Whether a
   library formats only, parses too, or is tolerant of derived fields is the library's
   choice; the value never differs. Conformance classes: formatter, parser, both.
2. **The paper is NITES 1.0** (R-19). Released first as "NITES 1.0, Draft, December 2026";
   the earlier text is "the 2024 draft". The changes appendix is informative.
3. **Pasted patterns are owned, not forbidden** (R-10). `yyyy-MM-dd HH:mm:ss` compiles; the
   porting chapter opens with the warning and a porting table.
4. **Zone tokens** (R-11). `z` `+0530`, `zz` `+05:30`, both `Z` at UTC; `o` `+0530`, `oo`
   `+05:30`, never `Z`. No hours-only form.
5. **ISO week family** (R-11). `k`/`kk` the ISO week, `kkkk` the week-year; mixing a `k`
   token with `y`, `q`, `m`, `d` or `j` is error E7. `w` is the ISO weekday in either.
6. **Derived fields parse** (R-12, R-29). Weekday beside a date, quarter beside a month,
   `aa` beside `hg`: tolerant or strict is implementation-defined. A lone quarter sets the
   month. Two tokens for one field must agree.
7. **Named layouts** (R-14). Used on their own, never inside a layout; names unique and
   case-insensitive, aliases included.
8. **`rfc3339` is intrinsic** (R-15). Writes what `iso` writes; reads the full RFC 3339
   grammar.
9. **Adjacency** (R-16). A variable-width number may not be followed by another number
   (E6); `[]` does not separate.
10. **24-hour clock is `hg`** (R-17). `g`, "greater range", is a modifier legal only on `h`.
11. **`kitchen` becomes `shorttime`** (R-18), `5:09 PM`; gotime may keep `kitchen` as a
    library name.
12. **Natural and intuitive are design goals** (R-20); hackable is argued. The
    guess-the-output study is future work.
13. **Literals are case-insensitive on input** (R-35), like names.

---

## Open

Nothing awaits the author. Remaining items are implementation-side and tracked in
DESIGN-ISSUES.md:

| # | Item | Notes |
|---|---|---|
| 1 | **`vv` parsing needs tzdata** (DI-24) | Becomes a conformance level above Core. |
| 2 | **Java bracket clash** | `[...]` means optional sections in `DateTimeFormatterBuilder`. Belongs in the migration guide. |
| 3 | **Making intuitiveness measurable** (R-20, deferred by DEC-40) | Predict/produce tests without documentation, scored against strftime, Go and LDML. Would turn the acronym's central word from an assertion into a result. |
| 4 | **Vectors in CI; duplicate tables** (DI-26, DI-27) | Done in the later spec-correction phase. |

Settled since the first draft and removed from this list: `g` (gone — DEC-27), `j` (kept),
`v`/`vv` (kept), trimmed fractions (DEC-31), era, `qqqq`, `yyyb` and `http` (DEC-39).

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
| `hh` = 24-hour, `g` = 12-hour | `hh` = 12-hour, `hu` = 24-hour (DEC-27) | Keeping 1.0's `hh` removes a silent trap; `hu` keeps the common case short. |
| `ddd`/`dddd` = weekday | `w` family = weekday; `ddd` an error (DEC-28) | Keeping 1.0's `www`/`wwww` removes a silent trap, and an error on `ddd` makes the day-of-year migration loud. |
| Modifiers append (`mmmu`) | Modifiers replace the last character (`mmu`) (DEC-29) | Keeps "a token's length is its rung" true for every token. |
| `a` = `pm`, then `aa` = `pm` / `au` = `PM` | `aa` = `PM`, as in 1.0 (DEC-30) | The only choice with no silent-migration cost. |
| 12-hour without a marker: assume AM, then a compile error | Nothing is transformed (DEC-35) | Assuming is silently wrong; the error rested on a misreading. Locality (DEC-33) gives the answer directly. |
| A migration linter is required | A written guide (DEC-38) | With one silent change left, a guide is proportionate. |
