"""Cross-check vectors.json against the Python implementation, and the paper against both.

Run from the conformance directory, after `go run .`:

    python check.py

It fails (exit 1) when:
  * nites.py disagrees with any vector produced by generate.go (format, named layouts,
    parse, compile errors, format errors), or with the UTC value of any instant;
  * any example in ../contents disagrees with nites.py.

Examples in the paper are found in two places, evaluated at the primary instant unless a
`<!-- instant: NAME -->` comment (a name from vectors.json) precedes the block or table:
  * code-block lines of the form `layout  ->  output`, two or more spaces around the
    arrow; an output starting with ERROR must be a compile error; quoted outputs
    ("...") show leading or trailing blanks;
  * table rows whose first two cells are a backticked layout and a backticked output,
    in tables whose header starts with Token/Layout and Output/Expected; and the
    named-layout table (Name | Definition | Output).
A `<!-- check: skip -->` comment before a block or table excludes it.
"""

from __future__ import annotations

import json
import re
import sys
from pathlib import Path

import nites

HERE = Path(__file__).resolve().parent
CONTENTS = HERE.parent / "contents"
failures: list[str] = []
checked = 0


def fail(msg: str) -> None:
    failures.append(msg)


def expect_error(code: str, fn, what: str) -> None:
    try:
        got = fn()
    except nites.NitesError as e:
        if e.code != code:
            fail(f"{what}: expected {code}, got {e.code} ({e})")
        return
    fail(f"{what}: expected {code}, got {got!r}")


def check_vectors() -> dict[str, nites.Instant]:
    global checked
    data = json.loads((HERE / "vectors.json").read_text(encoding="utf-8"))
    instants: dict[str, nites.Instant] = {}
    for name, d in data["instants"].items():
        t = nites.make_instant(d["local"], d["zone"])
        instants[name] = t
        checked += 1
        if nites.stamp(t.to_utc()) != d["utc"]:
            fail(f"instant {name}: UTC {nites.stamp(t.to_utc())} != {d['utc']}")
    for v in data["format"]:
        checked += 1
        try:
            got = nites.compile_layout(v["layout"]).format(instants[v["instant"]])
        except nites.NitesError as e:
            got = f"<{e}>"
        if got != v["expected"]:
            fail(f"format {v['layout']!r} at {v['instant']}: {got!r} != {v['expected']!r}")
    for v in data["format_errors"]:
        checked += 1
        expect_error(v["code"], lambda v=v: nites.compile_layout(v["layout"]).format(instants[v["instant"]]),
                     f"format error {v['layout']!r}")
    for v in data["named_layouts"]:
        for inst, want in v["expected"].items():
            checked += 1
            got = nites.format_named(v["name"], instants[inst])
            if got != want:
                fail(f"named {v['name']} at {inst}: {got!r} != {want!r}")
            if v["definition"]:
                if v["intrinsic"]:
                    fail(f"named {v['name']}: intrinsic entries have no definition")
                defined = nites.compile_layout(v["definition"]).format(instants[inst])
                if defined != want:
                    fail(f"named {v['name']} definition at {inst}: {defined!r} != {want!r}")
            elif not v["intrinsic"]:
                fail(f"named {v['name']}: no definition and not intrinsic")
    for alias, target in data["aliases"].items():
        checked += 1
        if nites.lookup(alias) != target:
            fail(f"alias {alias} -> {nites.lookup(alias)}, want {target}")
    for v in data["parse"]:
        checked += 1
        what = f"parse {v.get('layout') or '<' + v['named'] + '>'!s} {v['input']!r}"

        def run(strict: bool, v=v):
            if v.get("named"):
                return nites.parse_named(v["named"], v["input"], strict)
            return nites.compile_layout(v["layout"]).parse(v["input"], strict)

        if v.get("optional"):
            expect_error("P1", lambda: run(False), what + " (optional, unsupported here)")
        elif v.get("error"):
            expect_error("parse", lambda: run(False), what)
        else:
            try:
                got = nites.stamp(run(False))
            except nites.NitesError as e:
                got = f"<{e}>"
            if got != v["expected"]:
                fail(f"{what}: {got} != {v['expected']}")
            if v.get("accept_or_error"):
                expect_error("parse", lambda: run(True), what + " (strict)")
    for v in data["compile_errors"]:
        checked += 1
        expect_error(v["code"], lambda v=v: nites.compile_layout(v["layout"]), f"compile {v['layout']!r}")
    for layout in data["compile_ok"]:
        checked += 1
        try:
            nites.compile_layout(layout)
        except nites.NitesError as e:
            fail(f"compile {layout!r} should succeed: {e}")
    return instants


ARROW = re.compile(r"^(\S(?:.*?\S)?)\s{2,}->\s{2,}(.+?)(?:\s{2,}.*)?$")
CELL = re.compile(r"^`([^`]+)`$")
MARK = re.compile(r"<!--\s*(instant|check):\s*([\w-]+)\s*-->")


def unquote(s: str) -> str:
    return s[1:-1] if len(s) >= 2 and s[0] == s[-1] == '"' else s


def check_example(layout: str, want: str, inst: nites.Instant, where: str) -> None:
    global checked
    checked += 1
    if want.startswith("ERROR"):
        try:
            nites.compile_layout(layout)
        except nites.NitesError:
            return
        fail(f"{where}: {layout!r} should be a compile error")
        return
    try:
        got = nites.compile_layout(layout).format(inst)
    except nites.NitesError as e:
        got = f"<{e}>"
    if got != unquote(want):
        fail(f"{where}: {layout!r} gives {got!r}, paper says {want!r}")


def check_paper(instants: dict[str, nites.Instant]) -> None:
    global checked
    for path in sorted(CONTENTS.rglob("*.md")):
        lines = path.read_text(encoding="utf-8").splitlines()
        rel = path.relative_to(CONTENTS.parent).as_posix()
        mark: dict[str, str] = {}
        in_code = skip = False
        header: list[str] | None = None
        inst = instants["primary"]
        for n, line in enumerate(lines, 1):
            where = f"{rel}:{n}"
            m = MARK.search(line)
            if m:
                mark[m.group(1)] = m.group(2)
                continue
            if line.startswith("```"):
                if not in_code:
                    inst = instants[mark.get("instant", "primary")]
                    skip = mark.get("check") == "skip"
                    mark = {}
                in_code = not in_code
                continue
            if in_code:
                a = ARROW.match(line)
                if a and not skip:
                    check_example(a.group(1), a.group(2), inst, where)
                continue
            if line.startswith("|"):
                cells = [c.strip() for c in line.strip().strip("|").split("|")]
                if header is None:
                    header = cells
                    inst = instants[mark.get("instant", "primary")]
                    skip = mark.get("check") == "skip"
                    mark = {}
                    continue
                if skip or set(cells[0]) <= set("-: "):
                    continue
                h0, h1 = header[0].lower(), (header[1].lower() if len(header) > 1 else "")
                if h0 == "name" and h1 == "definition" and len(cells) >= 3:
                    name, out = CELL.match(cells[0]), CELL.match(cells[2])
                    if name and out:
                        checked += 1
                        got = nites.format_named(name.group(1), inst)
                        if got != unquote(out.group(1)):
                            fail(f"{where}: named {name.group(1)} gives {got!r}, paper says {out.group(1)!r}")
                        d = CELL.match(cells[1])
                        if d:
                            check_example(d.group(1), out.group(1), inst, where + " (definition)")
                elif h0 in ("token", "layout") and h1 in ("output", "expected") and len(cells) >= 2:
                    for i in range(0, len(cells) - 1, 2):  # tables may repeat the pair across
                        a, b = CELL.match(cells[i]), CELL.match(cells[i + 1])
                        if a and b:
                            check_example(a.group(1), b.group(1), inst, where)
                continue
            header = None
            if line.strip():
                mark = {} if not MARK.search(line) else mark


def main() -> int:
    instants = check_vectors()
    vector_count = checked
    if CONTENTS.is_dir():
        check_paper(instants)
    for f in failures:
        print("FAIL", f)
    print(f"{vector_count} vector checks, {checked - vector_count} paper checks, {len(failures)} failures")
    return 1 if failures else 0


if __name__ == "__main__":
    sys.exit(main())
