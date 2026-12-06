# NITES — Natural and Intuitive Time Expression Syntax

A small, case-insensitive layout language for formatting and parsing dates and times, where a layout looks like its output.

**Status: NITES 1.0, Draft, December 2026.** The language is complete and specified, with a cross-checked conformance suite. It becomes NITES 1.0 once the draft has been reviewed. Comments and objections are welcome as [issues](https://github.com/maniartech/nites-specs/issues).

**Read it:** [`NITES_Specification_1.0.0-draft.2026-12.pdf`](NITES_Specification_1.0.0-draft.2026-12.pdf) (also as [`.docx`](NITES_Specification_1.0.0-draft.2026-12.docx)).

## NITES at a glance

At 14 March 2026, 17:09:26.535 in Kolkata:

| Layout | Output |
|---|---|
| `yyyy-mm-dd` | `2026-03-14` |
| `dd/mm/yyyy` | `14/03/2026` |
| `hg:ii:ss` | `17:09:26` |
| `h:ii aa` | `5:09 PM` |
| `wwww, mmmm dt, yyyy` | `Saturday, March 14th, 2026` |
| `www, d mmm yyyy` | `Sat, 14 Mar 2026` |
| `yyyy-mm-dd[T]hg:ii:ss.fffzz` | `2026-03-14T17:09:26.535+05:30` |
| `kkkk-[W]kk-w` | `2026-W11-6` (ISO week date) |
| `qqq yyyy` | `Q1 2026` |
| `hg:ii vv` | `17:09 Asia/Kolkata` |

- **One letter per unit**: `y` year, `q` quarter, `m` month, `d` day, `w` weekday, `j` day of year, `k` ISO week, `h` hour, `i` minute, `s` second, `f` fraction, `a` am/pm, `z` `o` `v` zone.
- **Repeat a letter for a fuller form**: `m` → `3`, `mm` → `03`, `mmm` → `Mar`, `mmmm` → `March`.
- **Case never matters**: `YYYY-MM-DD` is the same layout as `yyyy-mm-dd`.
- **Letters meant as text go in brackets**: `[T]`, `[Week ]`. Every non-letter, including digits, is already text.
- **A wrong guess is an error, never wrong output**: `hhh` fails with *E1: Hour is `h` or `hh` (12-hour clock) or `hg` (24-hour clock).*
- **Common formats have names**: `iso`, `rfc3339`, `http`, `sql`, `unix` and more, so most code never writes a layout.

**Porting from another notation?** In NITES `mm` is the month and `ii` the minute. A pattern pasted from Java or .NET, such as `yyyy-MM-dd HH:mm:ss`, compiles but writes the month where the minute should be. The paper's porting chapter has a translation table.

## Why

Every mainstream date notation makes developers translate or memorise: `%Y-%m-%d` is a code, Go's `2006-01-02` is a reference date to recall, and in LDML `MM` and `mm` are different fields. NITES aims to be:

- **Natural**: a layout is a picture of its output.
- **Intuitive**: an untrained first guess compiles and is correct.
- **Hackable**: one example of a unit plus one rule give every form of it, and a wrong guess is a compile-time error with a code and a message.

The paper argues hackable; natural and intuitive are design goals with stated predictions, to be measured by a planned study.

## For implementers

The normative parts of the paper are enough to build a conforming implementation: the rung table, the grammar, the error codes, the parsing rules and the conformance vectors. An implementation may be a formatter, a parser or both, and its API is its own choice. Two conforming implementations never return different values for the same layout and input.

`conformance/vectors.json` holds the expected output, parse result or error code for every case, at three normative reference instants. The values are computed by `conformance/generate.go` from Go's `time` package and checked by `conformance/nites.py`, an independent Python implementation; `conformance/check.py` fails unless both agree on every vector and on every example in the paper.

```
cd conformance
go run .                       # regenerate vectors.json
python check.py                # cross-check vectors and paper
python -m unittest test_nites  # calendar arithmetic against the standard library
```

## Building the paper

The source is `contents/`, one part per folder:

| Part | Folder |
|---|---|
| 1 Abstract, purpose, scope, background | `contents/1.intro/` |
| 2 The language: properties, axioms, specifiers, what is not expressible, literals, grammar and errors, parsing, security, locale, named layouts | `contents/2.nites/` |
| 3 Using NITES: a worked example, a quick reference, porting from other notations | `contents/3.using/` |
| 4 Conformance | `contents/4.conformance/` |
| 5 References | `contents/5.finalization/` |
| 6 Appendix: glossary; changes from the 2024 draft | `contents/6.appendix/` |

Requires [pandoc](https://pandoc.org/).

```
scripts/build.ps1       # Windows: docx and PDF (PDF needs Microsoft Word), copied to the root
scripts/build.sh        # Linux, macOS, Git Bash: docx in build/
```

Chapter files are zero-padded (`00.`, `01.`, …) so both scripts put them in the same order.

## Repository

| Path | What it is |
|---|---|
| `NITES_Specification_1.0.0-draft.2026-12.*` | The current paper |
| `NITES_Specification_1.0.0.*` | The 2024 draft, kept for reference. Despite the file name, it is not NITES 1.0 |
| `REVIEW-2.0.md` | The independent review of the paper (78 findings) and every decision taken on it, with reasoning. Its **▶ RESUME HERE** anchor is the current state |
| `DECISIONS.md` | Design decisions, their reasoning and the alternatives rejected |
| `DESIGN.md`, `DESIGN-ISSUES.md` | The design record and issue tracker the paper was first written from; superseded by `contents/` |
| `REVIEW.md` | The audit of the 2024 draft (69 findings) |
| `review/evidence/` | A Go test demonstrating the 2024 draft's defects in gotime |
| `notes/`, `filters/`, `misc/`, `scripts/` | Build notes, pandoc filters, title page and templates, build scripts |

## Implementations

[gotime](https://github.com/maniartech/gotime) implements NITES in Go. It currently implements the 2024 draft; moving it to NITES 1.0 is the next step.

## Author

Mohamed Aamir Maniar, ManiarTech
