# NITES 2.0 — Language Design

> **Superseded (2026-12-06).** This file is history. The specification is the paper in
> `contents/`, now **NITES 1.0, Draft, December 2026**, and the decisions taken after this
> file closed are in [REVIEW-2.0.md](REVIEW-2.0.md) (summary: DECISIONS.md DEC-40). Names
> used below that later changed: "1.0" here means the 2024 draft and "2.0" means NITES 1.0;
> `hu` is now `hg`; `kitchen` is now `shorttime`; `z`/`o` rungs, the `k` week family and
> error codes E1 to E8 are as in the paper.

**Status:** Design record, closed 2026-10-29. **The normative specification is the paper in
`contents/`**, which was written from this file; where the two differ, `contents/` wins and
this file should be corrected. This file is kept because it records how the design was
arrived at, with the 1.0 findings it answers.
**Companion documents:** [DECISIONS.md](DECISIONS.md) records why each choice was made,
including the reversals. [DESIGN-ISSUES.md](DESIGN-ISSUES.md) tracks what is still open.
[REVIEW.md](REVIEW.md) holds the 1.0 defects this design answers; §13 maps them.

---

## 1. What this is for

NITES 2.0 is a date/time layout language built on three claims, each defined and testable
in §3:

- **Natural** — the notation is a picture of its output, not a code to translate.
- **Intuitive** — an untrained first guess is accepted.
- **Hackable** — one worked example plus one rule yields the rest of the language, and a
  wrong guess is answered with an error naming the rule rather than with
  plausible-looking wrong output.

Hackability is the load-bearing one. Guessability reaches only the conventional handful of
specifiers; hackability reaches the whole grid, which is what lets a developer become
fluent without ever opening the reference.

It is not trying to out-express LDML. LDML has roughly forty fields and wins on
completeness. NITES wins by being writable without documentation and by refusing to
compile the layouts that cause production incidents.

---

## 2. The problems it solves

Each is a real, recurring developer failure, mapped to one design decision and verifiable
against §11.

| The problem developers hit | How NITES 2.0 removes it |
|---|---|
| *"Is it `MM` or `mm`? `HH` or `hh`?"* — the most common date bug in Java and C# | **Case is never semantic.** `YYYY-MM-DD` and `yyyy-mm-dd` are the same layout. |
| *"Our December 30th report was filed under the wrong year"* — the ISO week-year trap | **Week number and week-year are not expressible.** Only the `isoweekdate` layout, which carries its own year. The bug cannot be written. |
| *"How do I put the word `Day` in a format string?"* | **Bracketed literals.** `[Day], dd mmm yyyy`. |
| *"I typo'd the layout and it silently produced garbage"* | **Unrecognised letters, unused rungs and misapplied modifiers are all compile-time errors.** Nothing is passed through by accident. |
| *"Is this timestamp UTC or not?"* | **`z` never lies.** It emits `Z` only when the offset really is zero. |
| *"Our Indian timestamps lost 30 minutes"* | **Offsets always carry minutes.** There is no hours-only offset. |
| *"Which format do I use — ISO? RFC 3339? SQL?"* | **A named-layout registry**, so most code never writes a layout string. |
| *"It formatted fine but wouldn't parse back"* | **Round-trip is a normative guarantee**, and the specifiers that cannot round-trip are marked. |
| *"`25` parsed as 1925 in one service and 2025 in another"* | **The century window is pinned** and MUST NOT be configurable. |
| *"I can never remember the specifiers"* | **One ladder per unit**, learned once, with errors that teach it. |

---

## 3. What NITES claims: natural, intuitive, hackable

Three distinct properties. NITES 1.0 conflated them and asserted all three without
defining any — "hackable" in particular appears in the abstract, the Purpose and the Scope
as a selling point and is never given a meaning.

### Natural — there is no translation layer

`yyyy-mm-dd` is what a developer already writes on a whiteboard when describing a date
format.

- `%Y-%m-%d` is a **code**: you translate it.
- `2006-01-02` is a **reference**: you recall it.
- `yyyy-mm-dd` is a **picture**: you read it.

A property of the *notation*. It is what gets a newcomer to write their first layout.

### Intuitive — an untrained first guess is accepted

You try `YYYY-MM-DD`; it works, because case is never semantic. You double a letter
expecting padding; it pads. You try `mmmm` expecting a fuller month; you get one.

A property of *first contact*. Case-insensitivity serves it directly by widening the set
of first guesses that succeed.

### Hackable — the rest is derivable by rule

The load-bearing property, and the one the name has always implied without saying.

A hackable URL lets you chop `/2026/03/14/` back to `/2026/03/` and land somewhere
sensible, or swap `03` for `04` and get April — with no link to click and no documentation.
You operate on the *rule*, not on memory.

NITES layouts hack the same way, on two axes:

```
mmmm  ->  March          chop a letter: same unit, less detail
mmm   ->  Mar
mm    ->  03
m     ->  3

hu:ii:ss  ->  17:09:26   chop a segment
hu:ii     ->  17:09
```

**Vertical** movement is the rung — which form of the same unit.
**Horizontal** movement is the letter — which unit.
**The last character** may be replaced by a modifier — which variant of that form.

Once you know where you are standing you can move in any direction and predict where you
land.

### Why hackability carries the most weight

Guessability only ever reaches the conventional handful — `yyyy`, `mm`, `dd`, `hh`, `ss`,
`mmm`. Hackability reaches the whole grid.

`i` for minute is not guessable; nobody derives it cold. But see `hh:ii:ss` **once** and
the entire minute family — `i`, `ii`, `ib` — follows from a rule you already know. The same
is true of `hu` and `j`. Hackability is what makes the non-guessable specifiers acceptable,
and it is why the honest claim is not "every specifier is obvious" but **"one example plus
one rule yields the rest."**

### Hackability requires a 404

A hackable URL scheme does not require every URL to exist. It requires that hacking your
way to one that does not exist returns **404 — not HTTP 200 with the wrong page**.

NITES 1.0 returned 200 with the wrong page: `mb` produced `7b`, `hhh` produced `022`,
`ddd` silently switched from day-of-month to day-of-year. The hack did not fail; it
*lied*. That is worse than being unguessable, because it teaches the reader that the rules
cannot be trusted — destroying the property that justifies the language.

So A4 below is not a safety rule sitting beside hackability. **It is a precondition of
it.** Loud, rule-naming errors are how the grid gets learned without documentation:

```
hhh   ->  ERROR: hour is `h` or `hh` (12-hour) or `hu` (24-hour).
ddd   ->  ERROR: day is `d` or `dd`. The weekday is `www`/`wwww`.
yt    ->  ERROR: ordinals apply to day, month and quarter.
```

One such message teaches more than a page of reference table.

### Grid predictability, not grid completeness

1.0 offered `yt` ("6th year"), `it` ("4th minute"), `st` and `wt` — the grid instinct,
which is the right instinct, applied without a stopping rule.

The requirement is that every cell you try must either work or fail loudly naming the
rule. It is **not** that every cell must exist. A 404 is a legitimate answer, so those
specifiers are removed and the error message replaces them.

---

## 3a. The axioms

Six mechanisms delivering the three properties.

| Axiom | Serves |
|---|---|
| A1 Pictorial isomorphism | Natural |
| A2 Case is never semantic | Intuitive |
| A3 One letter per unit; the rung selects the form | Hackable |
| A4 Silence is forbidden | Hackable (precondition) |
| A5 Dangerous things are unrepresentable | protects all three |
| A6 Tokens are local | Hackable |

**A1 — Pictorial isomorphism.** The layout looks like its output. `yyyy-mm-dd hu:ii:ss`
resembles `2026-03-14 17:09:26`. This is why Excel's format codes have outlived every
competitor among non-programmers.

It runs in both directions, which is what makes parsing tractable: a layout is equally a
picture of the *input*, so parsing is shape-matching against that picture (§9). The
absence of optional sections follows from A1 rather than being a separate restriction — a
picture with optional parts is not a picture of anything in particular.

**A2 — Case is never semantic.** Layouts fold to lower case before tokenizing. This
eliminates a documented bug class — Java's `MM`/`mm` and `HH`/`hh` — and widens the set of
naive first guesses that succeed. Its cost is stated honestly: a case-insensitive alphabet
has half the symbols, which is why minutes are `i` and the 24-hour clock is `hu` rather
than cased variants. Hackability makes that cost bearable.

**A3 — One letter per unit; the rung selects the form; a modifier selects the variant.** A
letter never changes which unit it refers to. This is the rule the grid is hacked along;
breaking it anywhere poisons every hack elsewhere.

**A4 — Silence is forbidden.** An unrecognised letter, an unused rung, a misapplied
modifier or an ambiguous layout is an error raised when the layout is compiled, naming the
rule that was broken.

**A5 — Dangerous things are unrepresentable, not merely discouraged.** Where a feature
exists mainly to be misused — loose ISO week numbers, hours-only offsets, an unconditional
`Z` — it is removed rather than shipped with a warning.

**A6 — Tokens are local.** Every token reads or writes **only its own field**. No token
inspects any other token, and no token's meaning depends on what else the layout contains.
Fields are combined once, at resolution, after every token has contributed.

A6 governs token **semantics**, not layout well-formedness. Compile-time checks may inspect
the whole layout — rejecting ambiguous adjacency (§7) or a format-only token in a parsing
layout — because they decide whether a layout is accepted and never change what a token
means. Nothing at format or parse time may.

This is a hackability property before it is an implementation one: if `hh` meant something
different depending on whether `aa` appeared later in the layout, the grid could not be
hacked — you would have to read the whole layout to know what any part of it did. Locality
is what lets a reader reason about a token in isolation.

It also has teeth. It forbids rules of the form *"X requires Y elsewhere in the layout"*,
and an earlier draft of §9 had exactly such a rule for the 12-hour clock; A6 is why it was
removed rather than refined.

### The three deliberate exceptions to A3

Each is *conventional*, so a hacker who trips on one lands where every other language they
have used would put them.

1. **Rungs 3 and 4 select names** on units that have them (`mmm`→`Mar`, `mmmm`→`March`,
   `www`→`Sat`, `wwww`→`Saturday`, `qqq`→`Q1`). A three-digit month is meaningless, so no
   hack is lost, and Java, C#, LDML, Excel, Moment and day.js all share this convention.
2. **`yy` truncates instead of padding.** Year 2026 at rung 2 is `26`, not `2026`. Every
   format language does this. It is the only truncating specifier.
3. **`t` ordinals are width-agnostic.** `dt` is two characters and emits `14th` (four), or
   `1st` (three) on the 1st. Ordinals are variable-width by nature, so for them the rung is
   an identifier rather than a width.

---

## 4. Specifiers

Case-insensitive. **A unit's rung selects which form of that unit you get.** For most
units the forms are widths; for units with names, rungs 3 and 4 are the short and full
name.

| Rung | Usual meaning |
|---|---|
| 1 | the number, unpadded |
| 2 | the number, zero-padded to 2 |
| 3 | the **short name** (3 letters), where the unit has one |
| 4 | the **full name**, where the unit has one |

Three m's give the three-letter month. Three w's give the three-letter weekday. Each unit
declares which rungs it uses; unused rungs are errors, never silently split into smaller
tokens (§6).

### The rung table (normative)

This table is the single definition of which runs are valid. A cell is the form the rung
produces, or **error**. Every run longer than the last listed rung is an error, and
a modifier (below) never adds a rung — it replaces the last letter.

| Unit | Letter | 1 | 2 | 3 | 4 | longer |
|---|---|---|---|---|---|---|
| year | `y` | error | 2 digits, truncated | error | 4 digits | error |
| quarter | `q` | number | padded | `Q1` | `1st quarter` | error |
| month | `m` | number | padded | short name | full name | error |
| day of month | `d` | number | padded | error | error | error |
| weekday | `w` | number | padded | short name | full name | error |
| day of year | `j` | number | error | padded to 3 | error | error |
| hour, 12-hour | `h` | number | padded | error | error | error |
| hour, 24-hour | `h` + `u` | — | `hu` | error | error | error |
| minute | `i` | number | padded | error | error | error |
| second | `s` | number | padded | error | error | error |
| fraction | `f` | 1 digit | 2 digits | 3 digits | 4 digits | 5–9 digits; 10+ error |
| am/pm | `a` | **reserved (error)** | `PM` | error | error | error |
| zone, ISO | `z` | `+05:30` | `+0530` | error | error | error |
| zone, offset | `o` | `+05:30` | `+0530` | error | error | error |
| zone, name | `v` | `IST` | `Asia/Kolkata` | error | error | error |

Three notes on reading it. The fraction row is the only one with a free rung count: width
equals length, 1–9. The zone rows are *representations* rather than widths, so rung 1 and
2 are the two spellings of one representation. And `hu` appears twice because it is the
one token whose modifier letter is part of its identity (§3).

Anything the table calls **error** is the compile-time 404 of §7, and the message names the
unit and the rungs it does have.

Values below are for the **primary reference instant** of §11 —
`2026-03-14T17:09:26.535897932+05:30`, a Saturday, day 73, Q1. Where padding matters the
**secondary instant** `2026-02-05T06:07:08+05:30` is noted, since every one of its fields
is a single digit.

### Date

| Token | Output | Unit | Notes |
|---|---|---|---|
| `yy` | `26` | year | 2 digits — **the only truncating specifier** |
| `yyyy` | `2026` | year | 4 digits. Rungs 1 and 3 are errors |
| `q` | `1` | quarter | |
| `qq` | `01` | quarter | |
| `qqq` | `Q1` | quarter | short name |
| `qqqq` | `1st quarter` | quarter | full name |
| `m` | `3` | month | |
| `mm` | `03` | month | |
| `mmm` | `Mar` | month | short name |
| `mmmm` | `March` | month | full name |
| `d` | `14` | day of month | |
| `dd` | `14` | day of month | `05` at the secondary instant |
| `w` | `6` | weekday | **ISO numbering, 1 = Monday** |
| `ww` | `06` | weekday | |
| `www` | `Sat` | weekday | short name |
| `wwww` | `Saturday` | weekday | full name |
| `j` | `73` | day of year | |
| `jjj` | `073` | day of year | padded to 3 |

`ddd` and `dddd` are **errors**. The weekday is its own unit with its own letter; in 1.0
`ddd` was day-of-year, which is the unit switch A3 forbids. Day-of-year is `j`.

**The year has no rungs 1 and 3.** A one-digit year is the useless "last digit" 1.0
shipped, where 2016 and 2026 render identically; a three-digit year is never correct. The
year's two rungs are the two widths that exist in the world, and for them the repetition
count equals the output width exactly.

### Time

| Token | Output | Unit | Notes |
|---|---|---|---|
| `h` | `5` | hour | **12-hour clock**, unpadded |
| `hh` | `05` | hour | 12-hour clock, padded |
| `hu` | `17` | hour | **24-hour clock** |
| `i` | `9` | minute | |
| `ii` | `09` | minute | |
| `s` | `26` | second | |
| `ss` | `26` | second | `08` at the secondary instant |
| `f` … `fffffffff` | `5` … `535897932` | fractional second | width = token length, 1–9 |
| `aa` | `PM` | am/pm | uppercase, as in 1.0. Rung 1 is **reserved** |

`hhh` and `hhhh` are errors. The 24-hour clock is `hu` — two characters for two digits, so
the width mnemonic holds. `hu` is not guessable; it is learned once (§3).

Rung 1 of am/pm is reserved for a possible future narrow form (`p`). It is deliberately
**not** defined as `pm`, because 1.0's `a` meant `pm` and defining it differently would be
a silent migration change rather than a loud one.

`aa` writes `PM`/`AM`, exactly as 1.0 did. There is no lowercase or explicit-uppercase
variant in v1: `au` would be a no-op and `pm` is not offered. Both can be added later
without breaking anything.

The decimal point is written by the author: `hu:ii:ss.fff`. It is a literal, not part of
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

Three letters for one unit is the same pattern as the hour: these are *representations*,
not units.

### Modifiers

A token may replace its **last character** with one modifier letter. The token's length is
still its rung, so `mmu` is rung 3 and `mmmu` is rung 4.

| Modifier | Effect | Legal on | Example |
|---|---|---|---|
| `b` | blank-pad instead of zero-pad | numeric rungs whose value can be narrower than the rung | `ib` → `" 9"`; `db` → `" 5"` at the secondary instant |
| `t` | ordinal — **format-only**, en-US | day, month, quarter at rung 2 | `dt` → `14th`, `mt` → `3rd`, `qt` → `1st` |
| `u` | uppercase | name rungs whose output it changes — not `qqq` (`Q1` is already uppercase), so `qqu` is an error | `mmu` → `MAR`, `mmmu` → `MARCH`, `wwu` → `SAT`, `wwwu` → `SATURDAY` |
| `c` | compact fraction — drop trailing zeros, never below one digit | fractional seconds | `ffc` → `12` for `.120` |

**Blank-pad legality.** `b` is legal on a numeric rung whose value can be narrower than the
rung width. That excludes `yb` and `yyyb` (year rungs 2 and 4 are always exactly 2 and 4 digits — `yyyy` zero-pads, so year 999 is `0999` — and padding can never apply), fractions and zone forms (fixed width), and name rungs (not numeric).

Modifiers bind greedily, so `mmu` is the uppercase short month. To write a literal
letter after a field, bracket it: `mm[u]`.

**Case modifiers affect writing only.** On input every name-valued token matches in any
case (§9), so `mmm` and `mmu` read identically.

**Known asymmetry:** there is no blank-padded 24-hour form. `hu` has already spent the
modifier slot, and a token carries at most one modifier. Blank-padded hours are for column
alignment and are rare — Go's `Stamp` blank-pads the day, not the hour — so this is accepted
rather than worked around.

### Reserved

`b`, `t`, `u` and `c` are modifier letters only: legal immediately after a field letter, an
error anywhere else. `e`, `g`, `k`, `l`, `n`, `p`, `r`, `x` and every other ASCII letter
are unassigned; using one where a specifier is expected is an error (A4). To emit any
letter as text, bracket it (§5).

Reserving the unused letters means a future version can assign them without breaking anyone
— the mistake 1.0 made by leaving the alphabet open.

---

## 5. Literals and escaping

One mechanism, and a lighter burden than it first appears.

1. **Every non-letter is already literal.** Digits, `-`, `/`, `:`, `.`, `,`, `'`, space and
   the rest need no escaping at all.
2. **Letters meant as text go in square brackets.** `[T]`, `[GMT]`, `[Week]`.
3. **To emit a bracket as text, double it.** `[[` is `[`, `]]` is `]`.
4. **An unterminated `[`, or an unmatched `]`, is an error.**

There is no backslash escape and no quote escape. 1.0 had backslashes; they were unusable
beyond a single character (seven escapes to write one word) and architecturally broken
besides.

Because of rule 1, you bracket letters and only when they are text:

```
yyyy-mm-dd[T]hu:ii:ssz            ->  2026-03-14T17:09:26+05:30
wwww, d mmmm yyyy                 ->  Saturday, 14 March 2026
www, dd mmm yyyy hu:ii:ss [GMT]   ->  Sat, 14 Mar 2026 11:39:26 GMT
hh[h] ii[m]                       ->  17h 09m
wwww['s]                          ->  Saturday's
```

The commas and spaces need no brackets. Only `GMT`, the `T` and the trailing letters do.
The apostrophe in the last line is a non-letter, so it needs nothing either.

**All digits are literal**, which 1.0 could not say — it had spent `0` and `9` on
fractional seconds. So `20yy` is `2026`, and `hu:ii` needs no escaping anywhere.

### Escaping the brackets themselves

Double it. The first line is the shape most people need — a bracketed timestamp, which is
how most log lines are written:

```
[[yyyy-mm-dd hu:ii:ss]]   ->  [2026-03-14 17:09:26]
[[]]                      ->  []
```

Precisely, the rule is positional, which is what keeps it unambiguous:

| | `[` | `]` |
|---|---|---|
| **outside** a run | `[[` is a literal `[`; a single `[` opens a run | `]]` is a literal `]`; a single `]` is an **error** — nothing to close |
| **inside** a run | literal, always — runs do not nest, so no escaping needed | `]]` is a literal `]`; a single `]` closes the run |

```
[a[b]    ->  a[b      inside a run, [ needs no escaping
[a]]b]   ->  a]b      inside a run, ]] is a literal ]
```

A single character of lookahead decides every case, so the scanner stays one forward pass
with no backtracking — the same property that makes runs unsplittable (§6).

An unmatched `]` is an error rather than a literal per A4: brackets essentially never
appear as text in a date format, so strictness costs nothing real and catches `[GMT]]`
written by mistake.

### Why brackets rather than quotes

**Host-language collision.** `'`, `"` and the backtick are all string delimiters in some
host language — JavaScript, Python, PHP, Ruby, Go raw strings. A layout is written as a
string constant, so a quote delimiter forces a second layer of escaping in exactly the
languages NITES most wants to reach. `[` and `]` are string delimiters nowhere.

**Prior art that is actually closer.** Moment.js and day.js use `[...]` for literals, and
NITES 2.0 sits in the Moment family anyway — `yyyy-mm-dd` tokens, `www`/`wwww` weekday
names.

**It removes an awkward corner.** Under quote escaping a possessive is `wwww'''s'`; with
brackets it is `wwww['s]`, because the apostrophe is a non-letter.

The one cost: Java's `DateTimeFormatterBuilder` uses `[...]` for *optional sections*, so a
Java developer may read `[T]` as "optional T". NITES has no optional sections, so there is
no internal ambiguity, but it belongs in the migration notes.

### Empty brackets

`[]` is legal and emits nothing. It is the explicit separator for two runs of the same
letter, which no-split (§6) otherwise makes unwritable — `mm[]m` is the only way to place a
padded month immediately before an unpadded one.

---

## 6. Grammar

Input is folded to lower case before tokenizing. Only ASCII `a`–`z` are specifier letters;
every other character, **including non-ASCII letters**, is literal. So international
literal text needs no brackets.

```ebnf
layout        = { token } ;
token         = field | bracketed | literal ;

field         = run [ modifier ] ;
run           = field-letter { same-field-letter } ;
modifier      = "b" | "t" | "u" | "c" ;

field-letter  = "y" | "q" | "m" | "d" | "j" | "w"
              | "h" | "i" | "s" | "f" | "a"
              | "z" | "o" | "v" ;

bracketed     = "[" { char - "]" | "]]" } "]" ;
literal       = char - ascii-letter - "[" - "]"
              | "[[" | "]]" ;
```

A token's **rung** is its total length, modifier included. So `mm` is rung 2, `mmu` is rung
3, and `hu` is rung 2.

### A run is never split

**A maximal run of one letter is always a single token.** If that letter does not use that
rung (§4), it is an error — the run is *never* re-read as a combination of shorter tokens.

Without this rule, a tokenizer that backtracks to the longest *defined* prefix produces:

```
hhh    ->  hh + h      ->  "055"
sss    ->  ss + s      ->  "2626"
iii    ->  ii + i      ->  "099"
mmmmm  ->  mmmm + m    ->  "March3"
```

`"055"` reads as a plausible zero-padded number and would pass code review. This is not hypothetical: it
is the exact mechanism behind 1.0's `hhh` → `"022"`, which was `hh`→`"02"` plus `h`→`"2"`
concatenated (REVIEW.md **I-02**).

It also makes the tokenizer *simpler*. Taking a run of identical characters is a single
forward scan with no dictionary; longest-defined-prefix matching requires backtracking
against the rung table while scanning. No-split is both safer and cheaper.

Gaps in a ladder are therefore harmless, which is why the year can use only rungs 2 and 4.

---

## 7. Compile-time errors

A layout is compiled once and cached, so these are detected then — not per call, and never
at format time.

These are the 404s of the grid (§3). Each exists because a reader hacked a layout in a
reasonable direction and landed on a rung that does not exist, so each **MUST** name the
offending token and **SHOULD** name the rule or the rung they wanted.

1. **Unused rung.** `hhh`. *"Hour is `h` or `hh` (12-hour clock) or `hu` (24-hour clock).
   NITES 1.0 used `hhh`/`hhhh` for 24-hour."* The likeliest typo in the language, so it
   earns a bespoke message naming the migration.
2. **Unit switch attempted.** `ddd`. *"Day is `d` or `dd`. The weekday is `www`/`wwww`;
   day-of-year is `j`/`jjj`. NITES 1.0 used `ddd` for day-of-year."*
3. **Unused rung, no name form.** `yyy`. *"Year is `yy` or `yyyy`."*
4. **Unknown letter.** `p`. *"Unknown specifier 'p'. To emit it as text, bracket it:
   `[p]`."*
5. **Misapplied modifier.** `mmu` is legal; `mu` is not (uppercase on a numeric rung), nor
   are `yb` and `yyyb` (years are never blank-padded), nor `ddt` (ordinal at a name rung). `a` alone
   is an error — *"am/pm is `aa`."* `au` is an error too: `aa` is already uppercase.
6. **Unterminated `[`, or unmatched `]`.** *"Unclosed literal. To emit a bracket as text,
   double it: `[[` or `]]`."*
7. **Ambiguous adjacency.** Two variable-width numeric fields with nothing between them —
   `md` cannot be parsed, since `712` could be 7/12 or 71/2. An error even in format-only
   use, so a layout never formats correctly but fails to parse. Fixed-width runs are
   unaffected: `yyyymmdd` is legal.
8. **Format-only specifier in a parsing layout.** `t`-modified tokens and `v`.
Error messages are part of the specification, not an implementation nicety. A hackable
system is only hackable if failed hacks teach; *"invalid format"* leaves the reader no
better off than the silent corruption it replaced.

### Where the error surfaces

Rejecting bad layouts requires an error channel, which a bare `Format(t, layout) string`
does not have. The idiomatic shape already exists:

```
Compile(layout) (Layout, error)     // checked
MustCompile(layout) Layout          // panics — for constants
```

This is `regexp`, and it matches what implementations already do: layouts are compiled once
and cached, so `Compile` is the honest name for a step that is happening anyway. Panicking
on an invalid *constant* is correct — it fails on first call in development rather than
silently in production with wrong data.

---

## 8. What is deliberately not expressible

**ISO week number and week-year.** There are no week specifiers. The only correct use of an
ISO week number is inside a complete ISO week date, always paired with its own week-year —
and pairing it with the *calendar* year is a bug that recurs every late December, since
2024-12-30 falls in ISO week 1 of **2025**. Rather than ship the footgun with a warning,
NITES ships only the safe whole: the `isoweekdate` named layout, which emits `2026-W11-6`.

This is A5 in action. The same reasoning removes the hours-only offset and the
unconditional `Z`.

**Accepted cost:** NITES cannot express `2026-W11` alone. Code that needs the number can
compute it directly.

---

## 9. Parse semantics

All pinned normatively, because unpinned defaults are how the same string comes to mean
different instants in different languages.

- **A layout is a shape template, and the shape must match exactly.** There are no
  optional sections. `hh:ii` matches `12:05` and does **not** match `12:05 AM`; `hh:ii aa`
  matches `12:05 AM` and does **not** match `12:05`. A marker in the input requires a
  marker in the layout, and vice versa. This is the first thing to check when a parse
  fails.

- **Century window.** `00`–`68` → 2000–2068; `69`–`99` → 1969–1999. Implementations
  **MUST NOT** make this configurable.
- **Strict validation.** `2026-02-30` and `2026-13-01` are rejected. There is no lenient
  mode. **Leap seconds are rejected**: `:60` is not a valid second.
- **No implicit whitespace flexibility.** A space in the layout matches exactly one space.
- **Absent fields.** Fields not present in the layout default to year 1, month 1, day 1,
  `00:00:00.000000000`, UTC. Implementations MAY offer a parse-in-location variant.
- **Names are read in any case.** Month names, weekday names, quarter names and the am/pm
  marker match their input case-insensitively: `aa` reads `PM`, `pm` and `Pm` alike, and
  `mmm` reads `MAR`, `Mar` and `mar` alike. Writing is unaffected — output always uses the
  canonical form. In v1 all names are English, so this is plain ASCII case-insensitivity.
- **A name is read by longest match** against that rung's set of names. `mmm-dd` reading
  `March-14` matches `Mar`, then finds `c` where it expects `-`, and fails — correctly.

- **Tokens are local (A6).** Each token contributes only its own field. `hh` always
  contributes a 12-clock hour; `hu` a 24-clock hour; `aa` a meridiem; `w` a weekday. None
  of them looks at the others. Whatever fields were collected are reconciled once, at
  resolution.

  So the hour tokens do not "require" or "seek" a marker — there is simply a meridiem field
  or there is not:

  | Layout | Accepts | Fields collected | Result for `12:05` |
  |---|---|---|---|
  | `hh:ii` | hours **1–12** | 12-clock hour, minute | `12:05` — no meridiem, so no transformation |
  | `hh:ii aa` | hours **1–12** | 12-clock hour, minute, meridiem | `00:05` for `12:05 AM` |
  | `hu:ii` | hours **0–23** | 24-clock hour, minute | `12:05` |

  Nothing is guessed. An absent meridiem means no transformation, not an assumed AM — so
  `hh:ii` and `hu:ii` parse identically for hours 1–12 and differ only in what they
  **accept**. `hh:ii` rejects `17:09`, because 17 is not a 12-clock reading: choosing the
  12-hour layout asserts something about the input, and the parser checks it.

- **Derived fields** are the same mechanism. `q`, `w`, a meridiem alongside `hu`, and the
  name rungs of `m` are *derived*: on input they are
  validated for consistency but cannot themselves determine the date. `j` **can** —
  `yyyy-jjj` is the ISO ordinal date and parses fully.
- **Round-trip guarantee.** For any layout composed solely of round-trippable specifiers,
  parsing the result of formatting an instant MUST yield that same instant. Round-trippable
  means: not `t`-modified, not `v`, and carrying enough fields to identify the instant.
  **`yy` is conditionally round-trippable** — only within the century window above.

---

## 10. Locale

**v1 is English only.** Every name-producing specifier — month names, weekday names, the
am/pm marker, quarter names and ordinal suffixes — has exact en-US output, so conformance
is fully testable without a locale database.

**Other languages are added later, and only additively.** Nothing in v1 will need to change
to support them. The layout never changes; only the words it produces do:

```
dd mmmm yyyy    English  ->  14 March 2026
dd mmmm yyyy    German   ->  14 März 2026
```

Nothing else is locale-dependent — digits, padding, separators and field order always come
from the layout.

### What a language pack will contain

A language pack supplies:

1. **Name lists** — full and short month names, full and short weekday names, the am/pm
   words, quarter names.
2. **An ordinal rule** — English writes `14th`, German `14.`, French `14e`. This is a rule,
   not a word list.
3. **A case-insensitive matching rule** for reading its names. v1 uses plain ASCII. Other
   languages SHOULD use Unicode default case folding after NFC normalisation, without
   Turkish tailoring unless the pack asks for it.

Two rules bind every pack:

- **Accents are never ignored.** `Marz` does not read as `März`. Ignoring accents is a
  search feature, not a parsing one, and would silently accept wrong input.
- **Names must stay distinct.** Within one rung, no two names may be equal once case is
  ignored. Otherwise reading that rung is undefined. This is checkable when a pack is added.

### Known needs, recorded for later

Found while checking that v1 extends cleanly. None affects v1; each is additive.

| Need | Example |
|---|---|
| Ordinals follow a rule, not a suffix list | English `14th`, German `14.`, French `14e` |
| Short names are not always three letters | French `janv.`, `mars` — "three m's, three letters" is an English memory aid only |
| Some languages change a month's form inside a date | Russian `март` alone, but `14 марта` — such packs need two forms per month |

---

## 11. Conformance

### Two reference instants, both normative

```
primary     2026-03-14T17:09:26.535897932+05:30    zone: Asia/Kolkata
secondary   2026-02-05T06:07:08+05:30              zone: Asia/Kolkata
```

The zone MUST be the IANA zone `Asia/Kolkata`, not a bare `+05:30` offset — a fixed-offset
zone carries no identifier, so `vv` would be unproducible and the suite untestable.

**Neither instant alone is sufficient, which is why there are two.**

- The **primary** separates the clocks: `h`→`5` versus `hu`→`17`. Every numeric field has a
  distinct value — year 2026, quarter 1, month 3, day 14, day-of-year 73, weekday 6,
  hour-12 5, hour-24 17, minute 9, second 26 — so a field-swap bug cannot hide. It is a
  Saturday, it is not UTC, and its offset is a half-hour offset.
- The **secondary** separates padding: every one of its fields is a single digit, so
  `hh`→`06` versus `h`→`6`, and every blank-pad form is observable. A morning instant
  cannot separate the clocks (both read `6`); an afternoon one cannot show single-digit
  padding.

The primary instant in UTC is `2026-03-14T11:39:26.535897932Z`; `unix` is `1773488366`.

### Primary instant — every specifier

All values computed, not hand-derived — see
[conformance/vectors.json](conformance/vectors.json) and its generator.

| Token | Expected | Token | Expected |
|---|---|---|---|
| `yy` | `26` | `s` | `26` |
| `yyyy` | `2026` | `ss` | `26` |
| `q` | `1` | `aa` | `PM` |
| `qq` | `01` | `z` | `+05:30` |
| `qqq` | `Q1` | `zz` | `+0530` |
| `qqqq` | `1st quarter` | `o` | `+05:30` |
| `m` | `3` | `oo` | `+0530` |
| `mm` | `03` | `v` | `IST` |
| `mmm` | `Mar` | `vv` | `Asia/Kolkata` |
| `mmmm` | `March` | `qb` | `" 1"` |
| `d` | `14` | `mb` | `" 3"` |
| `dd` | `14` | `db` | `14` |
| `j` | `73` | `wb` | `" 6"` |
| `jjj` | `073` | `jjb` | `" 73"` |
| `w` | `6` | `hb` | `" 5"` |
| `ww` | `06` | `ib` | `" 9"` |
| `www` | `Sat` | `sb` | `26` |
| `wwww` | `Saturday` | `dt` | `14th` |
| `h` | `5` | `mt` | `3rd` |
| `hh` | `05` | `qt` | `1st` |
| `hu` | `17` | `mmu` | `MAR` |
| `i` | `9` | `mmmu` | `MARCH` |
| `ii` | `09` | `wwu` | `SAT` |
| `f` | `5` | `wwwu` | `SATURDAY` |
| `ff` | `53` | | |
| `fff` | `535` | `ffffff` | `535897` |
| `fffffffff` | `535897932` | | |

### Secondary instant — padding

| Token | Expected | Token | Expected | Token | Expected |
|---|---|---|---|---|---|
| `d` | `5` | `h` | `6` | `w` | `4` |
| `dd` | `05` | `hh` | `06` | `ww` | `04` |
| `db` | `" 5"` | `hb` | `" 6"` | `wb` | `" 4"` |
| `q` | `1` | `hu` | `06` | `j` | `36` |
| `qq` | `01` | `i` | `7` | `jjj` | `036` |
| `qb` | `" 1"` | `ii` | `07` | `jjb` | `" 36"` |
| `m` | `2` | `ib` | `" 7"` | `s` | `8` |
| `mm` | `02` | `aa` | `AM` | `ss` | `08` |
| `mb` | `" 2"` | | | `sb` | `" 8"` |

### Literals and escaping

| Layout | Expected | Note |
|---|---|---|
| `[[yyyy-mm-dd hu:ii:ss]]` | `[2026-03-14 17:09:26]` | doubled brackets emit literal brackets |
| `[[]]` | `[]` | doubled brackets with nothing between |
| `wwww['s]` | `Saturday's` | the apostrophe is a non-letter |
| `hh[h] ii[m]` | `17h 09m` | single letters as text |
| `20yy` | `2026` | digits are always literal |
| `[a]]b]` | `a]b` | inside a run, `]]` is a literal `]` |
| `[a[b]` | `a[b` | inside a run, `[` needs no escaping |

### Compact fractions

| Nanoseconds | Token | Expected | Note |
|---|---|---|---|
| `.535897932` | `ffffffffc` | `535897932` | nothing to trim |
| `.500000000` | `ffffffffc` | `5` | trims to a single digit |
| `.120000000` | `ffc` | `12` | trims within the requested width |
| `.120000000` | `fff` | `120` | without `c`, the width is exact |
| `.000000000` | `ffffffffc` | `0` | never trims below one digit — no dangling dot |
| `.000000000` | `fff` | `000` | without `c`, zeros are kept |

A conforming implementation MUST reproduce these tables exactly, and MUST reject every
error case in §7.

---

## 12. Named layouts

Most code should never write a layout string. Each entry has exactly one definition:
written in NITES itself so it is checkable, or marked *intrinsic* when it needs more than a
layout can say. Nothing is defined in prose alone.

| Name | Definition | Output at the primary instant |
|---|---|---|
| `iso` | `yyyy-mm-dd[T]hu:ii:ssz` | `2026-03-14T17:09:26+05:30` |
| `isodate` | `yyyy-mm-dd` | `2026-03-14` |
| `isotime` | `hu:ii:ss` | `17:09:26` |
| `isomilli` | `yyyy-mm-dd[T]hu:ii:ss.fffz` | `2026-03-14T17:09:26.535+05:30` |
| `isonano` | `yyyy-mm-dd[T]hu:ii:ss.fffffffffz` | `2026-03-14T17:09:26.535897932+05:30` |
| `sql` | `yyyy-mm-dd hu:ii:ss` | `2026-03-14 17:09:26` |
| `compact` | `yyyymmddhuiiss` | `20260314170926` |
| `http` | *(intrinsic — shape `www, dd mmm yyyy hu:ii:ss [GMT]`, rendered in UTC)* | `Sat, 14 Mar 2026 11:39:26 GMT` |
| `kitchen` | `h:ii aa` | `5:09 PM` |
| `stamp` | `mmm db hu:ii:ss` | `Mar 14 17:09:26` |
| `longdate` | `mmmm d, yyyy` | `March 14, 2026` |
| `ordinaldate` | `yyyy-jjj` | `2026-073` |
| `monthyear` | `yyyy-mm` | `2026-03` |
| `isoweekdate` | *(intrinsic — see §8)* | `2026-W11-6` |
| `unix` | *(intrinsic — integer seconds)* | `1773488366` |
| `epochmilli` | *(intrinsic — integer milliseconds)* | `1773488366535` |

`http` is **intrinsic**, like `isoweekdate`, `unix` and `epochmilli`: it converts the
instant to UTC (RFC 7231) before formatting, and no layout string can say that. The
definition column shows only its *shape*. Note its output is `11:39:26`, not `17:09:26`.
The registry therefore has two kinds of entry — those written in NITES and those that are
intrinsic — and only the first kind is checkable from its definition alone. Nobody needs to
vary `http`; it is a fixed wire format.

`rfc3339` is an alias for `iso`; `datetime` for `sql`; `epoch` for `unix`. No name is
defined twice and no name is defined in prose — the defect that made 1.0's registry
unusable (REVIEW.md **D-01**).

---

## 13. What changed from 1.0, and why

Tokens whose spelling is **unchanged** are listed first, because preserving them is what
keeps migration loud rather than silent (§15).

| 1.0 | 2.0 | Finding |
|---|---|---|
| `hh` = 12-hour | **unchanged** | — |
| `www`/`wwww` = weekday | **unchanged** | — |
| `mm`, `mmm`, `mmmm`, `dd`, `ii`, `ss`, `yy`, `yyyy` | **unchanged** | — |
| `mb`, `db`, `dt`, `mt` | **unchanged** | — |
| `z` = literal `Z` always | `z` = `Z` only when the offset is zero | **N-01** |
| `o` = `±07` hours only | removed; offsets always carry minutes | **N-02** |
| no IANA zone form | `vv` = `Asia/Kolkata` | **N-03** |
| unknown token passed through | unknown letter is an error | **N-04** |
| no escaping | bracketed literals, `[T]` | **N-05** |
| `ddd` = day-of-year | `j`/`jjj` = day-of-year; `ddd` is an error | **N-06** |
| `hhh`/`hhhh` = 24-hour | `hu` = 24-hour | **I-02** |
| `0`/`9` = fraction digits | `f`×n, plus the `c` modifier | **N-08** |
| convention with 7 exceptions | one ladder, three labelled exceptions | **N-09** |
| `y` = last digit; `yb`, `yt`, `it`, `st`, `wt` | removed | **N-10** |
| `w`/`ww` = week-of-year | removed; `isoweekdate` layout | **N-11** |
| `i` = minute | unchanged, with the PHP precedent cited | **N-12** |
| `a` = `pm`, `aa` = `PM` | `aa` = `PM` **unchanged**; `a` is an error | — |
| partial matches re-read as shorter tokens | a run is never split | **I-02**, **N-04** |
| century window unstated | pinned, non-configurable | **N-13** |
| adjacent variable-width undefined | compile-time error | **N-14** |
| strictness unstated | strict, normative; leap seconds rejected | **N-15** |
| format-only list incomplete | `t`-modified and `v` marked | **N-16** |
| round-trip unstated | normative guarantee, `yy` qualified | **N-17** |
| layouts referenced inexpressible fields | every layout is a valid NITES string | **N-18** |
| calendar unstated | proleptic Gregorian, §14 | **N-19** |
| ordinals English-only, unacknowledged | en-US core plus locale hook | **N-20**, **D-03** |
| `hh:mm:ss` used in prose | prose uses real layouts | **D-15** |
| "offsets with or without leading zeros" | claim removed; it was never true | **D-17** |
| no grammar | §6 | **D-05** |
| no reference instant | §11, two of them | **D-06** |
| alphabet left open | unused letters reserved | **D-10** |
| "hackable" asserted, never defined | defined in §3 | **D-18** |
| no error channel | `Compile` / `MustCompile` | — |

---

## 14. Calendar and range

Proleptic Gregorian, with astronomical year numbering: year 0 is 1 BC, year −1 is 2 BC.
Negative years format with a leading `-` and require `yyyy`. There is no era specifier in
v1; `e` is reserved for one, since BC dates are rare and the reservation costs nothing.

`yyyy` always zero-pads to four digits, so year 999 is `0999`; there is no blank-padded
year (`yyyb` is an error).

---

## 15. Migration from 1.0

Migration is supported by a **written guide for gotime users**, not a checking tool
(DI-05). The guide walks through the four classes below; the silent class gets the most
attention because nothing else will catch it.

Four classes, and only the third needs tooling.

**Unchanged.** `hh`, `www`/`wwww`, `mm`/`mmm`/`mmmm`, `dd`, `ii`, `ss`, `yy`, `yyyy`, `mb`,
`db`, `dt`, `mt`, `aa`. These were deliberately preserved — four of the five late design reversals
were made to keep them, because a preserved spelling turns a migration hazard into a
non-event.

**Changed loudly** — the layout no longer compiles, and the error names the migration:
`ddd`, `dddd`, `hhh`, `hhhh`, `y`, `yb`, `yt`, `it`, `st`, `wt`, `a`, and `w`/`ww` used as
week-of-year.

**Changed silently** — valid in both versions with different meanings. These cannot be
caught by the language, so the migration guide must call them out (DI-05):

| Layout | 1.0 | 2.0 |
|---|---|---|
| `.000`, `.999`, any digit run | fractional seconds | **literal digits** — the fraction is always zero |

That is the **only** silently-changing layout.

**Behaviour fixed, spelling kept.** `z` and `o` now emit correct values where 1.0 emitted
wrong ones, so existing layouts start producing right answers.

---

## 16. Open questions

None that need the author. Settled by default (DECISIONS.md, *Decided after the first
draft*): era stays reserved (DI-07); `qqqq` stays `1st quarter` (DI-08, DI-13); `yyyb` is
an error (DI-28). Remaining tracker items are implementation-side — tzdata for `vv`
(DI-24), vectors in CI (DI-26) and retiring duplicate tables (DI-27) — see
[DESIGN-ISSUES.md](DESIGN-ISSUES.md).
