# NITES 2.0 — Language Design

**Status:** Draft for review. Supersedes the specifier design in `contents/2.nites/`.
**Decisions taken:** clean-slate redesign (1.0 compatibility is not a constraint);
en-US core with a defined locale extension point; `hh` is the 24-hour clock.
**Companion:** [REVIEW.md](REVIEW.md) — this document is the design answer to the
findings logged there. Section 13 maps each one.

---

## 1. What this is for

NITES 2.0 is a date/time layout language built on three claims, each defined and
testable in §3:

- **Natural** — the notation is a picture of its output, not a code to translate.
- **Intuitive** — an untrained first guess is accepted.
- **Hackable** — one worked example plus one rule yields the rest of the language,
  and a wrong guess is answered with an error naming the rule rather than with
  plausible-looking wrong output.

Hackability is the load-bearing one. Guessability reaches only the conventional handful
of specifiers; hackability reaches the whole grid, which is what lets a developer become
fluent without ever opening the reference.

It is not trying to out-express LDML. LDML has roughly forty fields and wins on
completeness. NITES wins by being writable without documentation and by refusing to
compile the layouts that cause production incidents.

---

## 2. The problems it solves

Each is a real, recurring developer failure. Each maps to one design decision, and each
is verifiable against the conformance table in §11.

| The problem developers actually hit | How NITES 2.0 removes it |
|---|---|
| *"Is it `MM` or `mm`? `HH` or `hh`?"* — the single most common date bug in Java and C# | **Case is never semantic.** `YYYY-MM-DD` and `yyyy-mm-dd` are the same layout. There is no case-based distinction to get wrong. |
| *"I wrote `hh:mm` and got 2:30 instead of 14:30"* | **`hh` is the 24-hour clock.** 12-hour is `gg` and must be asked for explicitly. |
| *"Our December 30th report was filed under the wrong year"* — the ISO week-year trap | **Week number and week-year are not expressible as loose specifiers.** The only way to emit an ISO week is the `isoweekdate` named layout, which always carries its own year. The bug cannot be written. |
| *"How do I put the word `Day` in a format string?"* | **Single-quote literals.** `'Day,' dd mmm yyyy`. |
| *"I typo'd the layout and it silently produced garbage"* | **Every unrecognized letter is a compile-time error.** Nothing is ever passed through as a literal by accident. |
| *"Is this timestamp UTC or not?"* | **`z` never lies.** It emits `Z` only when the offset really is zero, otherwise the real offset. |
| *"Our Indian timestamps lost 30 minutes"* | **Offsets always carry minutes.** There is no hours-only offset form. |
| *"Which format do I use — ISO? RFC 3339? SQL?"* | **A named-layout registry** with exact definitions, so most code never writes a layout string at all. |
| *"It formatted fine but wouldn't parse back"* | **Round-trip is a normative guarantee**, and the specifiers that cannot round-trip are explicitly marked. |
| *"`25` parsed as 1925 in one service and 2025 in another"* | **The century window is pinned** and implementations MUST NOT make it configurable. |
| *"I can never remember the specifiers"* | **Repetition is width.** `d`→`14`, `dd`→`14`, `jjj`→`073`, `ffffff`→6 digits. One rule covers the whole language. |

---

## 3. What NITES claims: natural, intuitive, hackable

Three distinct properties. NITES 1.0 conflated them and asserted all three without
defining any — "hackable" in particular appears in the abstract, the Purpose and the
Scope as a selling point and is never given a meaning. Separating them is what turns the
acronym from a slogan into something a reviewer can check.

### Natural — there is no translation layer

`yyyy-mm-dd` is what a developer already writes on a whiteboard when describing a date
format. Nothing is encoded.

- `%Y-%m-%d` is a **code**: you translate it.
- `2006-01-02` is a **reference**: you recall it.
- `yyyy-mm-dd` is a **picture**: you read it.

Natural is a property of the *notation*: what you write resembles what you mean. This is
what gets a newcomer to write their first layout at all.

### Intuitive — an untrained first guess is accepted

You try `YYYY-MM-DD`; it works, because case is never semantic. You double a letter
expecting padding; it pads. You try `mmmm` expecting a fuller month; it gives you one.

Intuitive is a property of *first contact*: the naive attempt succeeds rather than
failing on a rule you had no way to know. Case-insensitivity serves this directly — it
widens the set of first guesses that are accepted.

### Hackable — the rest is derivable by rule

This is the load-bearing property, and it is the one the name has always implied without
saying.

A hackable URL lets you chop `/2026/03/14/` back to `/2026/03/` and land somewhere
sensible, or swap `03` for `04` and get April — with no link to click and no
documentation. You operate on the *rule*, not on memory.

NITES layouts hack the same way, on two axes:

```
mmmm  ->  March          chop a letter: same field, less detail
mmm   ->  Mar
mm    ->  03
m     ->  3

hh:ii:ss  ->  17:09:26   chop a segment
hh:ii     ->  17:09
```

**Vertical** movement is repetition — how much detail of the *same* field.
**Horizontal** movement is the letter — *which* field.
**Suffix** movement is the modifier — which *variant* of the rendering.

It is a grid, and a grid is hackable because once you know where you are standing you can
move in any direction and predict where you land.

### Why hackability carries the most weight

Guessability only ever reaches the conventional handful — `yyyy`, `mm`, `dd`, `hh`, `ss`,
`mmm`. Hackability reaches the whole language.

`i` for minute is not guessable; nobody derives it cold. But see `hh:ii:ss` **once** and
the entire minute family — `i`, `ii`, `iib` — follows from a rule you already know.
Hackability is what makes the non-guessable specifiers acceptable, and it is why the
honest claim is not "every specifier is obvious" but "**one example plus one rule yields
the rest**."

### Hackability requires a 404

A hackable URL scheme does not require every URL to exist. It requires that hacking your
way to one that does not exist returns **404 — not HTTP 200 with the wrong page**.

NITES 1.0 returned 200 with the wrong page: `mb` produced `7b`, `hhh` produced `022`,
`ddd` silently switched from day-of-month to day-of-year. The hack did not fail; it
*lied*. That is worse than being unguessable, because it teaches the reader that the
rules cannot be trusted — destroying the property that justifies the language.

So A4 below is not a safety rule sitting beside hackability. **It is a precondition of
it.** Loud, rule-naming errors are what make experimentation safe, and safe
experimentation is how the grid gets learned without documentation:

```
ddd   ->  ERROR: day of month is `d` or `dd`. Day of year is `jjj`.
yt    ->  ERROR: ordinals apply to day, month and quarter.
```

One such message teaches more than a page of reference table.

### Grid predictability, not grid completeness

1.0 offered `yt` ("6th year"), `it` ("4th minute"), `st` and `wt`. These were the grid
instinct — which is the *right* instinct — applied without a stopping rule.

The correct requirement is that every cell you try must either work or fail loudly naming
the rule. It is **not** that every cell must exist. A 404 is a legitimate answer. So
those specifiers are still removed (§13), and what replaces them is the error message,
not the feature.

---

## 3a. The axioms

Five mechanisms that deliver the three properties above.

| Axiom | Serves |
|---|---|
| A1 Pictorial isomorphism | Natural |
| A2 Case is never semantic | Intuitive |
| A3 Letter = field, repetition = width, suffix = variant | Hackable |
| A4 Silence is forbidden | Hackable (precondition) |
| A5 Dangerous things are unrepresentable | protects all three |

**A1 — Pictorial isomorphism.** The layout looks like its output. `yyyy-mm-dd hh:ii:ss`
resembles `2026-03-14 17:09:26`. This is why Excel's format codes have outlived every
competitor among non-programmers.

**A2 — Case is never semantic.** Layouts are folded to lower case before tokenizing.
This eliminates a documented bug class — Java's `MM`/`mm` and `HH`/`hh` — and widens the
set of naive first guesses that succeed. Its cost is stated honestly: a case-insensitive
alphabet has half the symbols, which is why minutes are `i` and the 12-hour clock is `g`
rather than cased variants of `m` and `h`. Hackability is what makes that cost bearable.

**A3 — Letter = field, repetition = width, suffix = variant.** A letter never changes
which field it refers to. This is the rule the whole grid is hacked along; breaking it
anywhere poisons every hack elsewhere.

**A4 — Silence is forbidden.** An unrecognized letter, an impossible width, a misapplied
modifier or an ambiguous layout is an error raised when the layout is compiled, naming
the rule that was broken.

**A5 — Dangerous things are unrepresentable, not merely discouraged.** Where a feature
exists mainly to be misused — loose ISO week numbers, hours-only offsets, an
unconditional `Z` — it is removed rather than shipped with a warning.

### The two deliberate exceptions to A3

1. **Widths 3 and 4 select names** on fields that have names (`mmm`→`Mar`,
   `mmmm`→`March`, `ddd`→`Sat`, `dddd`→`Saturday`, `qqq`→`Q1`). A three-digit month is
   meaningless, so no hack is lost, and this is the most universally recognised
   convention in the field — Java, C#, LDML, Excel, Moment and day.js all share it.
   Breaking it to satisfy a rule would cost more than the rule is worth.
2. **`yy` truncates instead of padding.** Year 2026 at width 2 is `26`, not `2026`. Every
   format language does this. It is the only truncating specifier in NITES and is
   labelled as such wherever it appears.

Both exceptions are *conventional*, meaning a hacker who trips on them lands on the
answer they expected from every other language they have used.

---

## 4. Specifiers

Case-insensitive. The ladder is uniform:

| Repetition | Meaning |
|---|---|
| 1 | the number, unpadded |
| 2 | the number, zero-padded to 2 |
| 3 | the **short name** (3 letters), where the unit has one |
| 4 | the **full name**, where the unit has one |

Three m's give the three-letter month. Three d's give the three-letter day. That is the
whole rule, and it is the rule the grid is hacked along (§3).

Each unit declares which rungs it uses. Unused rungs are errors — never silently split
into smaller tokens (§6). Values below are for the reference instant of §11,
**2026-03-14T17:09:26.535897932+05:30**: a Saturday, day 73, Q1.

### Date

| Token | Output | Unit | Notes |
|---|---|---|---|
| `yy` | `26` | year | 2 digits — **the only truncating specifier** |
| `yyyy` | `2026` | year | 4 digits |
| `q` | `1` | quarter | |
| `qq` | `01` | quarter | |
| `qqq` | `Q1` | quarter | short name |
| `qqqq` | `1st quarter` | quarter | full name |
| `m` | `3` | month | |
| `mm` | `03` | month | |
| `mmm` | `Mar` | month | short name |
| `mmmm` | `March` | month | full name |
| `d` | `14` | day | day of month |
| `dd` | `14` | day | day of month |
| `ddd` | `Sat` | day | **short name — the weekday** |
| `dddd` | `Saturday` | day | full name — the weekday |
| `j` | `73` | day of year | |
| `jjj` | `073` | day of year | padded to 3 |

**The year has no rungs 1 and 3.** A one-digit year is the useless "last digit of the
year" that 1.0 shipped; a three-digit year is never correct. Both are errors. The year's
two rungs are the two widths that exist in the world, and the repetition count equals the
output width exactly — `yy` is 2 characters, `yyyy` is 4.

**`ddd`/`dddd` are the weekday**, because the weekday is the day's *name*: the 14th of
March 2026 *is* Saturday, exactly as month 3 *is* March. This is the C#, Excel, VBA and
Moment convention, so it is already in most developers' fingers, and it is why there is
no separate weekday letter — a unit gets one letter, and its name lives on rungs 3 and 4.

Note the distinction from 1.0. Rendering a unit as a **name** instead of a number is a
rendering change, and is fine. 1.0's `ddd` switched from day-of-month to day-of-*year* —
a different unit, with no signal. That is what A3 forbids.

Day-of-year keeps its own letter precisely because it is a different unit, not a
rendering of the day.

### Time

| Token | Output | Unit | Notes |
|---|---|---|---|
| `h` | `17` | hour | **24-hour clock** |
| `hh` | `17` | hour | 24-hour clock, padded |
| `g` | `5` | hour | 12-hour clock |
| `gg` | `05` | hour | 12-hour clock, padded |
| `i` | `9` | minute | |
| `ii` | `09` | minute | |
| `s` | `26` | second | |
| `ss` | `26` | second | |
| `f` … `fffffffff` | `5` … `535897932` | fractional second | width = digit count, 1–9 |
| `a` | `pm` | am/pm | `au` gives `PM` |

Time units have no names, so they use rungs 1 and 2 only — except the fraction, which is
purely a width and runs to 9.

The decimal point is written by the author: `hh:ii:ss.fff`. It is a literal, not part of
the specifier.

### Zone

Three representations, three letters, two rungs each.

| Token | Output | Meaning |
|---|---|---|
| `z` | `+05:30` | ISO designator, extended — emits `Z` **only** when the offset is exactly zero |
| `zz` | `+0530` | ISO designator, basic |
| `o` | `+05:30` | numeric offset, extended — never emits `Z` |
| `oo` | `+0530` | numeric offset, basic |
| `v` | `IST` | zone abbreviation — **format-only**, ambiguous on input |
| `vv` | `Asia/Kolkata` | IANA identifier — the only unambiguous, round-trippable zone form |

There is deliberately **no hours-only offset form.** It is lossy for India, Nepal, Iran,
Newfoundland, Chatham and parts of Australia, and it cannot round-trip.

### Modifiers

A field token may carry exactly one trailing modifier letter.

| Modifier | Effect | Valid on | Example |
|---|---|---|---|
| `b` | blank-pad instead of zero-pad | numeric tokens, width ≥ 2 | `iib` → `" 9"` |
| `t` | ordinal | numeric tokens, width 1 | `dt` → `14th`, `mt` → `3rd` |
| `u` | uppercase | name-producing tokens only | `mmmu` → `MAR`, `ddddu` → `SATURDAY`, `au` → `PM` |

Modifiers bind greedily, so `au` is the uppercase am/pm marker. To write a literal `u`
after `a`, bracket it: `a[u]`.

`t` is format-only and en-US in v1 (§10).

### Reserved

`b`, `t` and `u` are modifier letters only: valid immediately after a field token, an
error anywhere else. `c`, `e`, `k`, `l`, `n`, `p`, `r`, `w`, `x` and every other ASCII
letter are unassigned; using one where a specifier is expected is an error (A4). To emit
any letter as text, bracket it (§5).

Reserving the unused letters now means a future version can assign them without breaking
anyone — the mistake 1.0 made by leaving the alphabet open.

**There is no standalone weekday number.** It survives inside `isoweekdate`
(`2026-W11-6`), the only context where it is unambiguous.

---

## 5. Literals and escaping

One mechanism, and a lighter burden than it first appears.

1. **Every non-letter is already literal.** Digits, `-`, `/`, `:`, `.`, `,`, `'`, space
   and the rest need no escaping at all.
2. **Letters meant as text go in square brackets.** `[T]`, `[GMT]`, `[Week]`.
3. **To emit a bracket as text, double it.** `[[` is `[`, `]]` is `]`.
4. **An unterminated `[`, or an unmatched `]`, is an error.**

There is no backslash escape and no quote escape. 1.0 had backslashes; they were unusable
for anything longer than one character (seven escapes to write one word) and
architecturally broken besides. Two escaping mechanisms would mean two rules to learn and
an interaction to get wrong.

Because of rule 1, you bracket letters and only when they are text:

```
yyyy-mm-dd[T]hh:ii:ssz            ->  2026-03-14T17:09:26+05:30
dddd, d mmmm yyyy                 ->  Saturday, 14 March 2026
ddd, dd mmm yyyy hh:ii:ss [GMT]   ->  Sat, 14 Mar 2026 11:39:26 GMT
hh[h] ii[m]                       ->  17h 09m
dddd['s]                          ->  Saturday's
```

The commas and spaces need no brackets. Only `GMT`, the `T`, and the trailing letters do.
The apostrophe in the last line is a non-letter, so it needs nothing either.

**All digits are literal**, which 1.0 could not say — it had spent `0` and `9` on
fractional seconds. So `20yy` is `2026`, and `hh:ii` needs no escaping anywhere.

### Escaping the brackets themselves

Double it. That is the whole rule, and it reads the way you would guess:

```
[[yyyy-mm-dd hh:ii:ss]]   ->  [2026-03-14 17:09:26]
[[]]                      ->  []
```

The first is the shape most people actually need — a bracketed timestamp, which is how
most log lines are written.

Precisely, the rule is positional, which is what keeps it unambiguous:

| | `[` | `]` |
|---|---|---|
| **outside** a run | `[[` is a literal `[`; a single `[` opens a run | `]]` is a literal `]`; a single `]` is an **error** — nothing to close |
| **inside** a run | literal, always — runs do not nest, so no escaping needed | `]]` is a literal `]`; a single `]` closes the run |

```
[a[b]    ->  a[b      inside a run, [ needs no escaping
[a]]b]   ->  a]b      inside a run, ]] is a literal ]
```

A single character of lookahead decides every case, so the scanner stays one forward
pass with no backtracking — the same property that makes runs unsplittable (§6).

An unmatched `]` is an error rather than a literal for the reason in A4: brackets
essentially never appear as text in a date format, so strictness costs nothing real and
catches `[GMT]]` written by mistake.

### Why brackets rather than quotes

Single quotes are the LDML, Java `DateTimeFormatter`, ICU and C# convention, and that was
the earlier proposal here. Brackets win on two grounds.

**Host-language collision.** `'`, `"` and the backtick are all string delimiters in some
host language — JavaScript, Python, PHP, Ruby, Go raw strings. A layout is written as a
string constant, so a quote delimiter forces a second layer of escaping in exactly the
languages NITES most wants to reach. `[` and `]` are string delimiters nowhere.

**Prior art that is actually closer.** Moment.js and day.js use `[...]` for literals, and
NITES 2.0 has converged on the Moment family anyway — `yyyy-mm-dd` tokens, `ddd`/`dddd`
for the weekday. Brackets make the language consistent with its nearest relative rather
than novel.

They also remove a genuinely awkward corner. Under quote escaping, a possessive is
`dddd'''s'` — the weekday, a doubled quote for the apostrophe, then a quoted `s` because
bare `s` is the seconds specifier. With brackets it is `dddd['s]`.

The one cost: Java's `DateTimeFormatterBuilder` uses `[...]` for *optional sections*, so a
Java developer may read brackets as optionality. NITES has no optional sections, so there
is no ambiguity inside the language, but it is worth a line in the migration notes.

---

## 6. Grammar

Input is folded to lower case before tokenizing.

```ebnf
layout        = { token } ;
token         = field | bracketed | literal ;

field         = run [ modifier ] ;
run           = field-letter { same-field-letter } ;
modifier      = "b" | "t" | "u" ;

field-letter  = "y" | "q" | "m" | "d" | "j"
              | "h" | "g" | "i" | "s" | "f" | "a"
              | "z" | "o" | "v" ;

bracketed     = "[" { char - "]" | "]]" } "]" ;
literal       = char - letter - "[" - "]"
              | "[[" | "]]" ;
```

`[[` and `]]` are literal brackets wherever they appear; a lone `]` outside a bracketed
run is an error (§5).

### A run is never split

**A maximal run of one letter is always a single token.** If that letter does not use
that rung (§4), it is an error — the run is *never* re-read as a combination of shorter
tokens.

This rule exists because the alternative silently corrupts. Without it, a tokenizer that
backtracks to the longest *defined* prefix produces:

```
hhh    ->  hh + h      ->  "1717"
sss    ->  ss + s      ->  "2626"
iii    ->  ii + i      ->  "099"
mmmmm  ->  mmmm + m    ->  "March3"
```

`"1717"` reads as a plausible time and would pass code review. This is not hypothetical:
it is the exact mechanism behind 1.0's `hhh` → `"022"`, which was `hh`→`"02"` plus
`h`→`"2"` concatenated (REVIEW.md **I-02**).

It also makes the tokenizer *simpler*, not more complex. Taking a run of identical
characters is a single forward scan with no dictionary; longest-defined-prefix matching
requires backtracking against the width table while scanning. No-split is both safer and
cheaper.

Gaps in a ladder are therefore harmless. The year uses only rungs 2 and 4 (§4), and `yyy`
is simply an error rather than a mis-read.

---

## 7. Compile-time errors

A layout is compiled once and cached, so these are detected then — not per call, and
never at format time.

These are the 404s of the grid (§3). Each exists because a reader hacked a layout in a
reasonable direction and landed on a rung that does not exist, so each **MUST** name the
offending token and **SHOULD** name the rule or the rung they wanted.

1. **Unused rung.** `hhh`. *"Hour is `h` or `hh` (24-hour clock). For the 12-hour clock
   use `g`/`gg`. NITES 1.0 used `hhhh` for 24-hour."* This is the likeliest typo in the
   language — everyone arrives from `HH` or from 1.0 — so it earns a bespoke message that
   names the migration.
2. **Unused rung, no name form.** `yyy`. *"Year is `yy` or `yyyy`."*
3. **Unknown letter.** `p` where a specifier is expected. *"Unknown specifier 'p'. To
   emit it as text, bracket it: `[p]`."*
4. **Rung exists but the unit has no name.** `sss`. *"Second is `s` or `ss`; seconds have
   no name form."*
5. **Misapplied modifier.** `mmu` (uppercase on a numeric), `ddt` (ordinal on width 2),
   `aa` (*"Did you mean `au`?"*).
6. **Unterminated `[`, or unmatched `]`.** *"Unclosed literal. To emit a bracket as text, double it: `[[` or `]]`."*
7. **Ambiguous adjacency.** Two variable-width numeric fields with nothing between them —
   `md` cannot be parsed, since `712` could be 7/12 or 71/2. This is an error even in
   format-only use, so a layout never formats correctly but fails to parse. Fixed-width
   runs are unaffected: `yyyymmdd` is legal.
8. **Format-only specifier in a parsing layout.** `t`-modified tokens and `v`.

Error messages are part of the specification, not an implementation nicety. A hackable
system is only hackable if failed hacks teach; *"invalid format"* leaves the reader no
better off than the silent corruption it replaced.

### Where the error surfaces

Rejecting bad layouts requires an error channel, which a bare `Format(t, layout) string`
does not have. The idiomatic shape already exists and needs no invention:

```
Compile(layout) (Layout, error)     // checked
MustCompile(layout) Layout          // panics — for constants
```

This is `regexp`, and it matches what implementations already do: layouts are compiled
once and cached, so `Compile` is the honest name for a step that is happening anyway.
Panicking on an invalid *constant* is correct behaviour — it fails on first call in
development rather than silently in production with wrong data.

---

## 8. What is deliberately not expressible

**ISO week number and week-year.** There are no `week` or `week-year` specifiers. The
only correct use of an ISO week number is inside a complete ISO week date, always paired
with its own week-year — and pairing it with the *calendar* year (`yyyy` + a week
number) is a bug that recurs every late December. Rather than ship the footgun with a
warning, NITES ships only the safe whole: the `isoweekdate` named layout, which emits
`2026-W11-6`. Code that genuinely needs the number alone can compute it directly.

This is A5 in action. The same reasoning removes the hours-only offset and the
unconditional `Z`.

---

## 9. Parse semantics

All pinned normatively, because unpinned defaults are how the same string comes to mean
different instants in different languages.

- **Century window.** `00`–`68` → 2000–2068; `69`–`99` → 1969–1999. Implementations
  **MUST NOT** make this configurable.
- **Strict validation.** `2026-02-30` and `2026-13-01` are rejected. There is no lenient
  mode.
- **No implicit whitespace flexibility.** A space in the layout matches exactly one
  space.
- **Derived fields.** `q`, the name forms of `d` (the weekday) and the name forms of `m`
  are *derived*: on input they are
  validated for consistency but cannot themselves determine the date. `j` (day of year)
  **can** — `yyyy-jjj` is the ISO ordinal date and parses fully.
- **Round-trip guarantee.** For any layout composed solely of round-trippable
  specifiers, parsing the result of formatting an instant MUST yield that same instant.
  Round-trippable means: not `t`-modified, not `v`, and carrying enough fields to
  identify the instant.

---

## 10. Locale

v1 defines exact **en-US** output for every name-producing specifier — month names,
weekday names, `am`/`pm`, quarter names and ordinal suffixes — so conformance is fully
testable without a locale database.

The extension point is defined now so it can be filled later without a breaking change:
an implementation MAY accept a locale alongside the layout, which substitutes the name
tables and the ordinal rule. Absent a locale, en-US is used. Nothing else in the language
is locale-dependent: digits, padding, separators and field order come from the layout,
never from the locale.

This is the honest position. Delegating names to CLDR on day one would reintroduce
exactly the complexity NITES exists to avoid, and "thin ergonomic layer" and "locale
engine" are different products.

---

## 11. Conformance

### Reference instant

```
2026-03-14T17:09:26.535897932+05:30      zone: Asia/Kolkata
```

The zone MUST be the IANA zone `Asia/Kolkata`, not a bare +05:30 offset — a fixed-offset
zone carries no identifier, so `vv` would be unproducible and the table untestable.

Chosen so that **every numeric field has a distinct value** — year 2026, quarter 1,
month 3, day 14, day-of-year 73, ISO weekday 6, hour-24 17, hour-12 5, minute 9,
second 26. A field-swap bug therefore cannot hide. It is a Saturday, it is not UTC, its
offset is a half-hour offset, its hour is in the afternoon, and its minute is a single
digit so padding is exercised.

Its UTC equivalent is `2026-03-14T11:39:26.535897932Z`; `unix` is `1773488366`.

### Expected output, every specifier

All values below were computed, not hand-derived — see
[conformance/vectors.json](conformance/vectors.json) and its generator.

| Token | Expected | Token | Expected |
|---|---|---|---|
| `yy` | `26` | `g` | `5` |
| `yyyy` | `2026` | `gg` | `05` |
| `q` | `1` | `i` | `9` |
| `qq` | `01` | `ii` | `09` |
| `qqq` | `Q1` | `s` | `26` |
| `qqqq` | `1st quarter` | `ss` | `26` |
| `m` | `3` | `a` | `pm` |
| `mm` | `03` | `z` | `+05:30` |
| `mmm` | `Mar` | `zz` | `+0530` |
| `mmmm` | `March` | `o` | `+05:30` |
| `d` | `14` | `oo` | `+0530` |
| `dd` | `14` | `v` | `IST` |
| `j` | `73` | `vv` | `Asia/Kolkata` |
| `jjj` | `073` | `f` | `5` |
| `ddd` | `Sat` | `ff` | `53` |
| `dddd` | `Saturday` | `fff` | `535` |
| `h` | `17` | `ffffff` | `535897` |
| `hh` | `17` | `fffffffff` | `535897932` |

Modifiers:

| Token | Expected | Note |
|---|---|---|
| `iib` | ` 9` | blank-pad modifier |
| `dt` | `14th` | ordinal modifier, en-US |
| `mt` | `3rd` | ordinal modifier, en-US |
| `mmmu` | `MAR` | uppercase modifier |
| `ddddu` | `SATURDAY` | uppercase modifier |
| `au` | `PM` | uppercase modifier |

### Literals and escaping

| Layout | Expected | Note |
|---|---|---|
| `[[yyyy-mm-dd hh:ii:ss]]` | `[2026-03-14 17:09:26]` | doubled brackets emit literal brackets -- the common log-timestamp shape |
| `[[]]` | `[]` | doubled brackets with nothing between them |
| `dddd['s]` | `Saturday's` | apostrophe is a non-letter, so it needs no escaping inside the run |
| `hh[h] ii[m]` | `17h 09m` | single letters as text |
| `20yy` | `2026` | digits are always literal |
| `[a]]b]` | `a]b` | inside a run, ]] is a literal ] and a lone ] closes |
| `[a[b]` | `a[b` | inside a run, [ needs no escaping -- runs do not nest |

A conforming implementation MUST reproduce this table exactly, and MUST reject every
error case in §7.

---

## 12. Named layouts

Most code should never write a layout string. Each entry has exactly one definition,
written in NITES itself so it is checkable — not in prose.

| Name | Definition | Output at the reference instant |
|---|---|---|
| `iso` | `yyyy-mm-dd[T]hh:ii:ssz` | `2026-03-14T17:09:26+05:30` |
| `isodate` | `yyyy-mm-dd` | `2026-03-14` |
| `isotime` | `hh:ii:ss` | `17:09:26` |
| `isomilli` | `yyyy-mm-dd[T]hh:ii:ss.fffz` | `2026-03-14T17:09:26.535+05:30` |
| `isonano` | `yyyy-mm-dd[T]hh:ii:ss.fffffffffz` | `2026-03-14T17:09:26.535897932+05:30` |
| `sql` | `yyyy-mm-dd hh:ii:ss` | `2026-03-14 17:09:26` |
| `compact` | `yyyymmddhhiiss` | `20260314170926` |
| `http` | `ddd, dd mmm yyyy hh:ii:ss [GMT]` | `Sat, 14 Mar 2026 11:39:26 GMT` |
| `kitchen` | `g:ii a` | `5:09 pm` |
| `stamp` | `mmm ddb hh:ii:ss` | `Mar 14 17:09:26` |
| `longdate` | `mmmm d, yyyy` | `March 14, 2026` |
| `ordinaldate` | `yyyy-jjj` | `2026-073` |
| `monthyear` | `yyyy-mm` | `2026-03` |
| `isoweekdate` | *(intrinsic)* | `2026-W11-6` |
| `unix` | *(intrinsic)* | `1773488366` |
| `epochmilli` | *(intrinsic)* | `1773488366535` |

`http` converts to UTC before formatting, per RFC 7231. That is part of the layout's
definition, not a caller responsibility — note its output is `11:39:26`, not `17:09:26`.

`rfc3339` is an alias for `iso`; `datetime` is an alias for `sql`; `epoch` is an alias
for `unix`. No name is defined twice and no name is defined in prose — the defect that
made 1.0's registry unusable (REVIEW.md **D-01**).

---

## 13. What changed from 1.0, and why

| 1.0 | 2.0 | Finding |
|---|---|---|
| `z` = literal `Z` always | `z` = `Z` only when offset is zero | **N-01** — silently falsified every non-UTC timestamp |
| `o` = `±07` hours only | removed; offsets always carry minutes | **N-02** — lossy for ~1.5B people |
| no IANA zone form | `vv` = `Asia/Kolkata` | **N-03** |
| unknown token passed through | unknown letter is an error | **N-04** |
| no escaping | bracketed literals, `[T]` | **N-05** |
| `ddd` = day-of-year | `jjj` = day-of-year; `ddd`/`dddd` are the day's *name*, i.e. the weekday | **N-06** — repetition changes rendering, never unit |
| `hh` = 12-hour | `hh` = 24-hour; `gg` = 12-hour | **N-07** |
| `0`/`9` = fraction digits | `f`×n | **N-08** |
| convention with 7 exceptions | one ladder, two labelled exceptions | **N-09** |
| `y`=last digit, `yb`, `yt`, `it`, `st`, `wt` | removed | **N-10** |
| `ww` week-of-year, no week-year | week fields removed; `isoweekdate` layout | **N-11** |
| `i` = minute | unchanged, with the PHP precedent cited | **N-12** |
| century window unstated | pinned, non-configurable | **N-13** |
| adjacent variable-width undefined | compile-time error | **N-14** |
| strictness unstated | strict, normative | **N-15** |
| format-only list incomplete | `t`-modified and `v` marked | **N-16** |
| round-trip unstated | normative guarantee | **N-17** |
| layouts referenced inexpressible fields | every layout is a valid NITES string | **N-18** |
| calendar unstated | proleptic Gregorian, stated in §14 | **N-19** |
| ordinals English-only, unacknowledged | en-US core + locale hook | **N-20**, **D-03** |
| `hh:mm:ss` used in prose | prose uses real layouts | **D-15** |
| `hhh` described as unpadded | widths are exact | **D-16** |
| "offsets with or without leading zeros" | claim removed; it was never true | **D-17** |
| no grammar | §6 | **D-05** |
| no reference instant | §11 | **D-06** |
| alphabet left open | unused letters reserved | **D-10** |
| partial matches re-read as shorter tokens (`hhh`→`022`) | a run is never split; unused rungs are errors | **I-02**, **N-04** |
| `y` = last digit of year | year uses rungs 2 and 4 only; `y` and `yyy` are errors | **N-10** |
| separate `w` family for weekday | the day's name lives on `ddd`/`dddd`, matching C#/Excel/Moment | — |
| no error channel | `Compile` / `MustCompile`, as `regexp` | — |
| "hackable" asserted, never defined | defined in §3 as rule-based derivation, with loud failure as its precondition | **D-18** |
| "intuitive" asserted flat | split into natural / intuitive / hackable, each defined and scoped | **D-18**, **D-19** |

---

## 14. Calendar and range

Proleptic Gregorian, with astronomical year numbering: year 0 is 1 BC, year −1 is 2 BC.
Negative years format with a leading `-` and require `yyyy`. There is no era specifier
in v1; `e` is reserved for one.

---

## 15. Deliberately deferred

Named here so they are decisions rather than omissions.

- **Trailing-zero-trimmed fractions** (`.535` rather than `.535000000`). Available
  through `isonano`-style named layouts; not yet a loose modifier. If demand appears it
  becomes a modifier, which is why the modifier slot is extensible.
- **Era specifier** — `e` reserved.
- **Loose ISO week fields** — see §8. If ever added, they must come with a validation
  rule that rejects pairing a week number with a calendar year.
- **Non-Gregorian calendars** — out of scope; the letter space is reserved rather than
  spent.
- **Locale-resolved names** — extension point defined in §10, tables not yet written.

---

## 16. Open questions for review

1. **`g` for the 12-hour clock** takes PHP's precedent and is the weakest mnemonic in the
   language. The alternative was `h12`/`hh12`: unmistakable, but it puts digits into the
   token space, and digits are otherwise always literal (§5).
2. **`j` for day-of-year** follows no precedent except strftime's `%j`, which is probably
   enough.
3. **Dropping loose week fields** (§8) is the most opinionated call here. It is correct
   for the stated goals, but NITES cannot express `2026-W11` alone.
4. **`v`/`vv` for zone names** borrows LDML's letter. Confirm the split: abbreviation at
   rung 1, IANA identifier at rung 2.
5. **Brackets clash with Java's optional-section syntax** (§5). NITES has no optional
   sections so there is no internal ambiguity, but Java developers may read `[T]` as
   "optional T". Worth a line in the migration notes.
6. **`qqqq` = `1st quarter`** is the one full name that is not a proper noun, and it
   overlaps conceptually with the `t` ordinal modifier. An alternative is
   `qqqq` = `Quarter 1`.
