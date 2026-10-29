# NITES — Natural and Intuitive Time Expression Syntax

A layout language for formatting and parsing dates and times, built on three testable claims:

- **Natural** — a layout is a picture of its output: `yyyy-mm-dd hu:ii:ss` → `2026-03-14 17:09:26`.
- **Intuitive** — an untrained first guess is accepted: case never matters, repeating a letter widens the field.
- **Hackable** — one example plus one rule yields the rest, and a wrong guess is a compile-time error that names the rule, never wrong output.

This repository holds the **NITES 2.0 specification** and its conformance suite.

## Read the specification

The paper is written in `contents/`, one chapter per folder, and built into `NITES_Specification_2.0.0.docx` / `.pdf` at the repository root.

| Chapter | Folder |
|---|---|
| 1 Abstract, purpose, scope, background | `contents/1.intro/` |
| 2 The language — claims, axioms, specifiers and the rung table, literals, grammar and errors, parsing, locale, named layouts | `contents/2.nites/` |
| 3 Conformance, changes from 1.0, migration | `contents/3.conformance/` |
| 4 References | `contents/4.finalization/` |

## Conformance suite

`conformance/vectors.json` holds the expected output of every specifier and named layout at two normative reference instants. It is produced by `conformance/generate.go`; no value is hand-written. A conforming implementation reproduces every vector and rejects every error case in the grammar chapter.

```
cd conformance && go run generate.go
```

## Build the paper

Requires [pandoc](https://pandoc.org/). On Windows, `scripts/build.ps1` also converts to PDF through Word.

```
scripts/build.sh        # Linux, macOS, Git Bash
scripts/build.ps1       # Windows
```

Output goes to `build/`. The chapter files are zero-padded (`00.`, `01.`, …) so both scripts concatenate them in the same order.

## Companion documents

- `DESIGN.md` — the design record the paper was written from, with the 1.0 findings it answers.
- `DECISIONS.md` — every design decision, its reasoning and the alternatives rejected.
- `DESIGN-ISSUES.md` — the issue tracker, with a **▶ RESUME HERE** anchor.
- `REVIEW.md` — the audit of NITES 1.0 (69 findings).

## Implementation

[gotime](https://github.com/maniartech/gotime) is the reference implementation in Go. It currently implements NITES 1.0; the 2.0 sync, with a migration guide, is the next release.

## Author

Mohamed Aamir Maniar, ManiarTech®
