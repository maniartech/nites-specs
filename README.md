# NITES — Natural and Intuitive Time Expression Syntax

A layout language for formatting and parsing dates and times.

- **Natural** — a layout is a picture of its output: `yyyy-mm-dd hg:ii:ss` → `2026-03-14 17:09:26`.
- **Intuitive** — case never matters, and repeating a letter selects a fuller form of the same unit.
- **Hackable** — one example of a unit plus one rule yield every form of it, and a wrong guess is a compile-time error with a code and a message, never wrong output.

Natural and intuitive are design goals with stated predictions, to be measured by a planned study; hackable is argued in the paper.

This repository holds the **NITES 1.0 specification, Draft, December 2026**, and its conformance suite. When the draft is finalized it becomes NITES 1.0. The earlier text is the 2024 draft.

## Read the specification

The paper is written in `contents/`, one part per folder, and built into `NITES_Specification_1.0.0-draft.2026-12.docx` at the repository root.

| Part | Folder |
|---|---|
| 1 Abstract, purpose, scope, background | `contents/1.intro/` |
| 2 The language: properties, axioms, specifiers, what is not expressible, literals, grammar and errors, parsing, security, locale, named layouts | `contents/2.nites/` |
| 3 Using NITES: a worked example, a quick reference, porting from other notations | `contents/3.using/` |
| 4 Conformance | `contents/4.conformance/` |
| 5 References | `contents/5.finalization/` |
| 6 Appendix: glossary; changes from the 2024 draft | `contents/6.appendix/` |

## Conformance suite

`conformance/vectors.json` holds the expected format output, parse result or error code for every vector: three normative reference instants, edge cases, parse cases and compile errors. `conformance/generate.go` computes them from Go's `time` package. `conformance/nites.py` is a second, independent implementation, and `conformance/check.py` fails unless the two agree on every vector and every example in the paper agrees with them.

```
cd conformance
go run .                       # regenerate vectors.json
python check.py                # cross-check vectors and paper
python -m unittest test_nites  # calendar arithmetic against the standard library
```

## Build the paper

Requires [pandoc](https://pandoc.org/). On Windows, `scripts/build.ps1` also converts to PDF through Word.

```
scripts/build.sh        # Linux, macOS, Git Bash
scripts/build.ps1       # Windows
```

Output goes to `build/`. Chapter files are zero-padded (`00.`, `01.`, …) so both scripts concatenate them in the same order.

## Companion documents

- `REVIEW-2.0.md` — the independent review of the paper (78 findings) and every decision taken on it, with reasoning. Its **▶ RESUME HERE** anchor is the current state.
- `DECISIONS.md` — design decisions, their reasoning and the alternatives rejected.
- `DESIGN.md` and `DESIGN-ISSUES.md` — the design record and issue tracker the paper was first written from; superseded by `contents/`.
- `REVIEW.md` — the audit of the 2024 draft (69 findings).

## Implementation

[gotime](https://github.com/maniartech/gotime) implements NITES in Go. It currently implements the 2024 draft; moving it to NITES 1.0 is the next step after this draft.

## Author

Mohamed Aamir Maniar, ManiarTech
