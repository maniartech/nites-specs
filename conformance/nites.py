"""NITES 1.0 reference implementation, used to cross-check the conformance vectors.

It is deliberately independent of generate.go: it has its own tokenizer, its own rung
table and its own civil-calendar arithmetic (no `datetime` arithmetic). The only shared
knowledge is the IANA time-zone database, read here through `zoneinfo`.

Public API:
    compile_layout(layout) -> Layout          raises NitesError(E1..E8)
    Layout.format(instant) -> str             raises NitesError(P2)
    Layout.parse(text, strict=False) -> Instant
    format_named(name, instant), parse_named(name, text, strict=False)
    make_instant(local, zone) -> Instant

Parsing ordinals (`t`) and zone abbreviations (`v`) is optional in NITES; this
implementation does not support it and raises P1 before reading any input.
"""

from __future__ import annotations

import re
import zoneinfo
from dataclasses import dataclass, field as dc_field
from datetime import datetime

# --- errors -----------------------------------------------------------------------------


class NitesError(Exception):
    """A NITES error. `code` is E1..E8 (compile), P1/P2 (post-compile) or "parse"."""

    def __init__(self, code: str, message: str, offset: int = -1):
        super().__init__(f"{code}: {message}" + (f" (at {offset})" if offset >= 0 else ""))
        self.code = code
        self.offset = offset


def _parse_error(message: str, offset: int) -> NitesError:
    return NitesError("parse", message, offset)


# --- civil calendar (proleptic Gregorian, astronomical years) ----------------------------


def is_leap(y: int) -> bool:
    return y % 4 == 0 and (y % 100 != 0 or y % 400 == 0)


def days_in_month(y: int, m: int) -> int:
    return [31, 29 if is_leap(y) else 28, 31, 30, 31, 30, 31, 31, 30, 31, 30, 31][m - 1]


def days_from_civil(y: int, m: int, d: int) -> int:
    """Days since 1970-01-01 (Howard Hinnant's algorithm)."""
    y -= m <= 2
    era = y // 400
    yoe = y - era * 400
    doy = (153 * (m + (-3 if m > 2 else 9)) + 2) // 5 + d - 1
    doe = yoe * 365 + yoe // 4 - yoe // 100 + doy
    return era * 146097 + doe - 719468


def civil_from_days(z: int) -> tuple[int, int, int]:
    z += 719468
    era = z // 146097
    doe = z - era * 146097
    yoe = (doe - doe // 1460 + doe // 36524 - doe // 146096) // 365
    y = yoe + era * 400
    doy = doe - (365 * yoe + yoe // 4 - yoe // 100)
    mp = (5 * doy + 2) // 153
    d = doy - (153 * mp + 2) // 5 + 1
    m = mp + (3 if mp < 10 else -9)
    return y + (m <= 2), m, d


def day_of_year(y: int, m: int, d: int) -> int:
    return days_from_civil(y, m, d) - days_from_civil(y, 1, 1) + 1


def iso_weekday(y: int, m: int, d: int) -> int:
    return (days_from_civil(y, m, d) + 3) % 7 + 1  # 1970-01-01 was a Thursday (4)


def iso_week(y: int, m: int, d: int) -> tuple[int, int]:
    """(week-year, week) of a date."""
    thursday = days_from_civil(y, m, d) - iso_weekday(y, m, d) + 4
    wy, _, _ = civil_from_days(thursday)
    return wy, (thursday - days_from_civil(wy, 1, 1)) // 7 + 1


def weeks_in_year(wy: int) -> int:
    return iso_week(wy, 12, 28)[1]


def date_from_iso_week(wy: int, wk: int, wd: int) -> tuple[int, int, int]:
    jan4 = days_from_civil(wy, 1, 4)
    monday1 = jan4 - (iso_weekday(wy, 1, 4) - 1)
    return civil_from_days(monday1 + (wk - 1) * 7 + (wd - 1))


# --- instants ---------------------------------------------------------------------------


@dataclass(frozen=True)
class Instant:
    """Local fields plus the offset (seconds east of UTC) and zone that produced them."""

    year: int
    month: int
    day: int
    hour: int = 0
    minute: int = 0
    second: int = 0
    nanos: int = 0
    offset: int = 0
    zone: str | None = "UTC"
    abbr: str | None = "UTC"

    def epoch_seconds(self) -> int:
        days = days_from_civil(self.year, self.month, self.day)
        return days * 86400 + self.hour * 3600 + self.minute * 60 + self.second - self.offset

    def to_utc(self) -> Instant:
        return from_epoch(self.epoch_seconds(), self.nanos)


def from_epoch(seconds: int, nanos: int = 0) -> Instant:
    days, rem = divmod(seconds, 86400)
    y, m, d = civil_from_days(days)
    return Instant(y, m, d, rem // 3600, rem % 3600 // 60, rem % 60, nanos)


_LOCAL = re.compile(r"^(-?\d{4,})-(\d\d)-(\d\d)T(\d\d):(\d\d):(\d\d)(?:\.(\d{1,9}))?$")


def _zone_offset(zone: str, fields: tuple[int, ...], fold: int = 0) -> tuple[int, str]:
    y, mo, d, h, mi, s = fields
    if not 1 <= y <= 9999:
        raise ValueError(f"zone {zone} needs a year in 1..9999, got {y}")
    dt = datetime(y, mo, d, h, mi, s, fold=fold, tzinfo=zoneinfo.ZoneInfo(zone))
    return int(dt.utcoffset().total_seconds()), dt.tzname()


def make_instant(local: str, zone: str) -> Instant:
    """An instant from local wall-clock fields and an IANA zone (or "UTC")."""
    m = _LOCAL.match(local)
    if not m:
        raise ValueError(f"bad local time {local!r}")
    y, mo, d, h, mi, s = (int(g) for g in m.groups()[:6])
    nanos = int((m.group(7) or "0").ljust(9, "0"))
    if zone == "UTC":
        return Instant(y, mo, d, h, mi, s, nanos)
    off, abbr = _zone_offset(zone, (y, mo, d, h, mi, s))
    return Instant(y, mo, d, h, mi, s, nanos, off, zone, abbr)


def year4(y: int) -> str:
    return f"-{-y:04d}" if y < 0 else f"{y:04d}"


def stamp(t: Instant) -> str:
    """RFC 3339 rendering used to compare instants: fraction trimmed, offset or Z."""
    frac = f".{t.nanos:09d}".rstrip("0") if t.nanos else ""
    return (f"{year4(t.year)}-{t.month:02d}-{t.day:02d}T{t.hour:02d}:{t.minute:02d}:"
            f"{t.second:02d}{frac}{_offset_text(t.offset, True, True)}")


# --- names ------------------------------------------------------------------------------

MONTHS = ["January", "February", "March", "April", "May", "June", "July", "August",
          "September", "October", "November", "December"]
WEEKDAYS = ["Monday", "Tuesday", "Wednesday", "Thursday", "Friday", "Saturday", "Sunday"]


def ordinal(n: int) -> str:
    if 11 <= n % 100 <= 13:
        return f"{n}th"
    return f"{n}" + {1: "st", 2: "nd", 3: "rd"}.get(n % 10, "th")


QUARTER_SHORT = [f"Q{q}" for q in range(1, 5)]
QUARTER_FULL = [f"{ordinal(q)} quarter" for q in range(1, 5)]

_ASCII_LOWER = str.maketrans("ABCDEFGHIJKLMNOPQRSTUVWXYZ", "abcdefghijklmnopqrstuvwxyz")


def ascii_lower(s: str) -> str:
    """Case folding in NITES is ASCII only; every other code point is left as it is."""
    return s.translate(_ASCII_LOWER)


# --- the rung table ---------------------------------------------------------------------

FIELD_LETTERS = "yqmdjwkhisfazov"
MODIFIERS = "btucg"
RUNGS = {
    "y": {2, 4}, "q": {1, 2, 3, 4}, "m": {1, 2, 3, 4}, "d": {1, 2}, "w": {1, 2, 3, 4},
    "j": {1, 3}, "k": {1, 2, 4}, "h": {1, 2}, "i": {1, 2}, "s": {1, 2},
    "f": set(range(1, 10)), "a": {2}, "z": {1, 2}, "o": {1, 2}, "v": {1, 2},
}
# (letter, rung) pairs where each modifier is legal. The rung includes the modifier.
LEGAL = {
    "b": {("q", 2), ("m", 2), ("d", 2), ("w", 2), ("k", 2), ("j", 3), ("h", 2), ("i", 2), ("s", 2)},
    "t": {("d", 2), ("m", 2), ("q", 2)},
    "u": {("m", 3), ("m", 4), ("w", 3), ("w", 4), ("q", 4)},
    "c": {("f", r) for r in range(2, 10)},
    "g": {("h", 2)},
}
UNIT_HELP = {
    "y": "Year is yy or yyyy.", "h": "Hour is h or hh (12-hour clock) or hg (24-hour clock).",
    "d": "Day is d or dd. The weekday is www/wwww; day-of-year is j/jjj.",
    "a": "am/pm is aa.", "j": "Day of year is j or jjj.", "k": "ISO week is k or kk; week-year is kkkk.",
    "f": "Fractions are f to fffffffff (1 to 9 digits).",
}
MAX_DIGITS = {"d": 2, "m": 2, "j": 3, "k": 2, "h": 2, "i": 2, "s": 2, "q": 1, "w": 1}
CALENDAR_LETTERS = set("ymdjq")


@dataclass(frozen=True)
class Field:
    letter: str
    run: int
    mod: str | None
    start: int

    @property
    def rung(self) -> int:
        return self.run + (1 if self.mod else 0)

    @property
    def variable(self) -> bool:
        """Variable width on input: a following number could not be told apart."""
        if self.mod in ("b", "c"):
            return True
        return self.mod is None and self.rung == 1 and self.letter in "dmjkhis"

    @property
    def numeric(self) -> bool:
        """Its input can start with a digit (or a blank, for b)."""
        if self.letter in "ydjkhisf":
            return True
        return self.letter in "qmw" and self.rung <= 2


@dataclass(frozen=True)
class Literal:
    text: str
    start: int


def _check_field(f: Field) -> None:
    if f.rung not in RUNGS[f.letter]:
        if f.letter == "d" and f.mod is None and f.rung in (3, 4):
            raise NitesError("E2", f"{'d' * f.run}: {UNIT_HELP['d']}", f.start)
        raise NitesError("E1", f"{f.letter * f.run}{f.mod or ''}: unused rung. "
                         f"{UNIT_HELP.get(f.letter, '')}".strip(), f.start)
    if f.mod and (f.letter, f.rung) not in LEGAL[f.mod]:
        raise NitesError("E4", f"modifier {f.mod!r} is not legal on this field", f.start)


def compile_layout(layout: str) -> Layout:
    tokens: list[Field | Literal] = []
    previous: Field | Literal | None = None  # last token that is not an empty literal
    i, n = 0, len(layout)

    def push(tok: Field | Literal) -> None:
        nonlocal previous
        if isinstance(tok, Field) and isinstance(previous, Field):
            if previous.variable and tok.numeric:
                raise NitesError("E6", "a variable-width field is followed by another number",
                                 previous.start)
        tokens.append(tok)
        if not (isinstance(tok, Literal) and tok.text == ""):
            previous = tok

    while i < n:
        c = layout[i]
        if c == "[":
            if layout.startswith("[[", i):
                push(Literal("[", i))
                i += 2
                continue
            j, buf = i + 1, []
            while True:
                if j >= n:
                    raise NitesError("E5", "unclosed literal; to emit [ as text, write [[", i)
                if layout[j] == "]":
                    if layout.startswith("]]", j):
                        buf.append("]")
                        j += 2
                        continue
                    j += 1
                    break
                buf.append(layout[j])
                j += 1
            push(Literal("".join(buf), i))
            i = j
        elif c == "]":
            if not layout.startswith("]]", i):
                raise NitesError("E5", "unmatched ]; to emit ] as text, write ]]", i)
            push(Literal("]", i))
            i += 2
        elif c.isascii() and c.isalpha():
            letter = c.lower()
            if letter in FIELD_LETTERS:
                j = i
                while j < n and layout[j].lower() == letter:
                    j += 1
                mod = None
                if j < n and layout[j].lower() in MODIFIERS:
                    mod = layout[j].lower()
                    j += 1
                    if j < n and layout[j].lower() in MODIFIERS:
                        raise NitesError("E4", "a field carries at most one modifier", i)
                f = Field(letter, j - i - (1 if mod else 0), mod, i)
                _check_field(f)
                push(f)
                i = j
            elif letter in MODIFIERS:
                raise NitesError("E3", f"{c!r} is a modifier and needs a field before it", i)
            else:
                raise NitesError("E3", f"unknown specifier {c!r}; to emit it as text, write [{c}]", i)
        else:
            push(Literal(c, i))
            i += 1

    fields = [t for t in tokens if isinstance(t, Field)]
    if not fields:
        raise NitesError("E8", "this layout has no fields; every character is literal", 0)
    if any(f.letter == "k" for f in fields) and any(f.letter in CALENDAR_LETTERS for f in fields):
        raise NitesError("E7", "ISO week fields (k) and calendar fields (y, q, m, d, j) "
                         "cannot share a layout; the week-year is kkkk", 0)
    return Layout(layout, tokens)


# --- formatting -------------------------------------------------------------------------


def _offset_text(off: int, extended: bool, iso_z: bool) -> str:
    if off == 0 and iso_z:
        return "Z"
    sign = "-" if off < 0 else "+"
    a = abs(off)
    h, m = a // 3600, a % 3600 // 60
    return f"{sign}{h:02d}:{m:02d}" if extended else f"{sign}{h:02d}{m:02d}"


def _render(f: Field, t: Instant) -> str:
    L, r, mod = f.letter, f.rung, f.mod
    hour12 = t.hour % 12 or 12
    wy, wk = iso_week(t.year, t.month, t.day)
    values = {
        "q": (t.month - 1) // 3 + 1, "m": t.month, "d": t.day, "w": iso_weekday(t.year, t.month, t.day),
        "j": day_of_year(t.year, t.month, t.day), "k": wk, "h": hour12, "i": t.minute, "s": t.second,
    }
    if L == "y":
        if r == 2:
            if t.year < 0:
                raise NitesError("P2", "yy cannot represent a negative year; use yyyy")
            return f"{t.year % 100:02d}"
        return year4(t.year)
    if L == "k" and r == 4:
        return year4(wy)
    if L == "h" and mod == "g":
        return f"{t.hour:02d}"
    if L == "f":
        digits = f"{t.nanos:09d}"[:r]
        return (digits.rstrip("0") or "0") if mod == "c" else digits
    if L == "a":
        return "AM" if t.hour < 12 else "PM"
    if L == "z":
        return _offset_text(t.offset, r == 2, True)
    if L == "o":
        return _offset_text(t.offset, r == 2, False)
    if L == "v":
        return (t.abbr or "") if r == 1 else (t.zone or "")
    v = values[L]
    if mod == "t":
        return ordinal(v)
    if mod == "b":
        return str(v).rjust(r)
    if r >= 3 and L in "mwq":
        if L == "m":
            name = MONTHS[v - 1][:3] if r == 3 else MONTHS[v - 1]
        elif L == "w":
            name = WEEKDAYS[v - 1][:3] if r == 3 else WEEKDAYS[v - 1]
        else:
            name = QUARTER_SHORT[v - 1] if r == 3 else QUARTER_FULL[v - 1]
        return name.upper() if mod == "u" else name
    if r == 1:
        return str(v)
    return str(v).zfill(r)  # rung 2 everywhere, rung 3 for jjj


# --- parsing ----------------------------------------------------------------------------

_ZONES: dict[str, str] | None = None


def _zone_names() -> dict[str, str]:
    global _ZONES
    if _ZONES is None:
        _ZONES = {ascii_lower(z): z for z in zoneinfo.available_timezones()}
        _ZONES["utc"] = "UTC"
    return _ZONES


@dataclass
class _Reader:
    text: str
    pos: int = 0
    values: dict[str, list[int | str]] = dc_field(default_factory=dict)

    def put(self, key: str, value: int | str) -> None:
        self.values.setdefault(key, []).append(value)

    def digits(self, lo: int, hi: int) -> int:
        j = self.pos
        while j < len(self.text) and j - self.pos < hi and self.text[j].isascii() and self.text[j].isdigit():
            j += 1
        if j - self.pos < lo:
            raise _parse_error(f"expected {lo}{'' if lo == hi else f' to {hi}'} digits", self.pos)
        v = int(self.text[self.pos:j])
        self.pos = j
        return v

    def signed_year(self) -> int:
        neg = self.text.startswith("-", self.pos)
        if neg:
            self.pos += 1
        y = self.digits(4, 4)
        return -y if neg else y

    def choice(self, names: list[str]) -> int:
        """Index of the longest name that matches here, ignoring ASCII case."""
        rest = ascii_lower(self.text[self.pos:])
        best = -1
        for idx, name in enumerate(names):
            if rest.startswith(ascii_lower(name)) and (best < 0 or len(name) > len(names[best])):
                best = idx
        if best < 0:
            raise _parse_error("no name matches", self.pos)
        self.pos += len(names[best])
        return best

    def offset(self, extended: bool, allow_z: bool) -> int:
        if allow_z and self.text[self.pos:self.pos + 1] in ("Z", "z"):
            self.pos += 1
            return 0
        sign = self.text[self.pos:self.pos + 1]
        if sign not in ("+", "-"):
            raise _parse_error("expected an offset", self.pos)
        self.pos += 1
        h = self.digits(2, 2)
        if extended:
            if not self.text.startswith(":", self.pos):
                raise _parse_error("expected ':' in the offset", self.pos)
            self.pos += 1
        m = self.digits(2, 2)
        if h > 23 or m > 59:
            raise _parse_error("offset out of range", self.pos)
        return (h * 3600 + m * 60) * (-1 if sign == "-" else 1)

    def literal(self, text: str) -> None:
        got = self.text[self.pos:self.pos + len(text)]
        if ascii_lower(got) != ascii_lower(text):
            raise _parse_error(f"expected {text!r}", self.pos)
        self.pos += len(text)


def _read(f: Field, rd: _Reader) -> None:
    L, r, mod = f.letter, f.rung, f.mod
    if L == "y":
        if r == 2:
            v = rd.digits(2, 2)
            rd.put("year", 2000 + v if v <= 68 else 1900 + v)
        else:
            rd.put("year", rd.signed_year())
    elif L == "k" and r == 4:
        rd.put("weekyear", rd.signed_year())
    elif L == "h" and mod == "g":
        v = rd.digits(2, 2)
        if v > 23:
            raise _parse_error("hour out of range", rd.pos)
        rd.put("hour24", v)
    elif L == "f":
        d0 = rd.pos
        rd.digits(1, r) if mod == "c" else rd.digits(r, r)
        rd.put("nanos", int(rd.text[d0:rd.pos].ljust(9, "0")))
    elif L == "a":
        rd.put("meridiem", ["AM", "PM"][rd.choice(["AM", "PM"])])
    elif L in "zo":
        rd.put("offset", rd.offset(r == 2, L == "z"))
    elif L == "v":  # rung 2: v alone is format-only here and was rejected with P1
        m = re.compile(r"[A-Za-z0-9/_+-]+").match(rd.text, rd.pos)
        name = _zone_names().get(ascii_lower(m.group())) if m else None
        if name is None:
            raise _parse_error("unknown zone identifier", rd.pos)
        rd.pos = m.end()
        rd.put("zone", name)
    elif r >= 3 and L in "mwq":
        if L == "m":
            names = [x[:3] for x in MONTHS] if r == 3 else MONTHS
        elif L == "w":
            names = [x[:3] for x in WEEKDAYS] if r == 3 else WEEKDAYS
        else:
            names = QUARTER_SHORT if r == 3 else QUARTER_FULL
        rd.put({"m": "month", "w": "weekday", "q": "quarter"}[L], rd.choice(names) + 1)
    else:
        if mod == "b":
            spaces = 0
            while spaces < r - 1 and rd.text.startswith(" ", rd.pos):
                rd.pos += 1
                spaces += 1
            v = rd.digits(1, r - spaces)
        elif r == 1:
            v = rd.digits(1, MAX_DIGITS[L])
        else:
            v = rd.digits(r, r)
        key, lo, hi = {
            "q": ("quarter", 1, 4), "m": ("month", 1, 12), "d": ("day", 1, 31), "w": ("weekday", 1, 7),
            "j": ("yday", 1, 366), "k": ("week", 1, 53), "h": ("hour12", 1, 12),
            "i": ("minute", 0, 59), "s": ("second", 0, 59),
        }[L]
        if not lo <= v <= hi:
            raise _parse_error(f"{key} out of range", rd.pos)
        rd.put(key, v)


def _one(values: dict[str, list[int | str]], key: str) -> int | str | None:
    """The value of a determining field; every occurrence in the layout must agree."""
    vs = values.get(key)
    if not vs:
        return None
    if any(v != vs[0] for v in vs):
        raise _parse_error(f"two {key} fields disagree", -1)
    return vs[0]


def _derived(ok: bool, what: str, strict: bool) -> None:
    if not ok and strict:
        raise _parse_error(f"{what} disagrees with the date", -1)


def _resolve(values: dict[str, list[int | str]], strict: bool) -> Instant:
    get = lambda k: _one(values, k)  # noqa: E731
    quarter, weekday = values.get("quarter", []), values.get("weekday", [])
    if get("week") is not None or get("weekyear") is not None:
        wy, wk = get("weekyear") or 0, get("week") or 1
        wd = get("weekday") or 1
        if wk > weeks_in_year(wy):
            raise _parse_error(f"week-year {wy} has {weeks_in_year(wy)} weeks", -1)
        y, m, d = date_from_iso_week(wy, wk, wd)
    else:
        y = get("year")
        y = 0 if y is None else y
        month, day, yday = get("month"), get("day"), get("yday")
        if yday is not None:
            if yday > (366 if is_leap(y) else 365):
                raise _parse_error("day of year out of range", -1)
            _, m, d = civil_from_days(days_from_civil(y, 1, 1) + yday - 1)
            if (month is not None and month != m) or (day is not None and day != d):
                raise _parse_error("day of year disagrees with the month and day", -1)
        else:
            m = month if month is not None else ((quarter[0] - 1) * 3 + 1 if quarter else 1)
            d = day if day is not None else 1
            if d > days_in_month(y, m):
                raise _parse_error("day out of range for the month", -1)
        if month is not None or yday is not None:
            for q in quarter:
                _derived(q == (m - 1) // 3 + 1, "the quarter", strict)
        if get("year") is not None and (yday is not None or (month is not None and day is not None)):
            for w in weekday:
                _derived(w == iso_weekday(y, m, d), "the weekday", strict)

    h24, h12, mer = get("hour24"), get("hour12"), values.get("meridiem", [])
    if h24 is not None:
        hour = h24
        if h12 is not None and (h24 % 12 or 12) != h12:
            raise _parse_error("the 12-hour and 24-hour fields disagree", -1)
        for x in mer:
            _derived((x == "AM") == (h24 < 12), "the am/pm marker", strict)
    elif h12 is not None:
        hour = h12
        if mer:
            hour = h12 % 12 + (12 if _one(values, "meridiem") == "PM" else 0)
    else:
        hour = 0

    minute, second, nanos = get("minute") or 0, get("second") or 0, get("nanos") or 0
    off, zone_name = get("offset"), get("zone")
    if zone_name is not None:
        fields = (y, m, d, hour, minute, second)
        candidates = [_zone_offset(zone_name, fields, fold) for fold in (0, 1)]
        if off is None:
            off, abbr = candidates[0]
        else:
            match = [c for c in candidates if c[0] == off]
            if not match:
                raise _parse_error("the offset disagrees with the zone", -1)
            abbr = match[0][1]
        return Instant(y, m, d, hour, minute, second, nanos, off, zone_name, abbr)
    if off is not None:
        return Instant(y, m, d, hour, minute, second, nanos, off, None, None)
    return Instant(y, m, d, hour, minute, second, nanos)


@dataclass(frozen=True)
class Layout:
    source: str
    tokens: list[Field | Literal]

    def format(self, t: Instant) -> str:
        return "".join(tok.text if isinstance(tok, Literal) else _render(tok, t) for tok in self.tokens)

    def parse(self, text: str, strict: bool = False) -> Instant:
        for tok in self.tokens:
            if isinstance(tok, Field) and (tok.mod == "t" or (tok.letter == "v" and tok.rung == 1)):
                raise NitesError("P1", f"parsing {tok.letter}{tok.mod or ''} is not supported", tok.start)
        rd = _Reader(text)
        for tok in self.tokens:
            if isinstance(tok, Literal):
                rd.literal(tok.text)
            else:
                _read(tok, rd)
        if rd.pos != len(text):
            raise _parse_error("unexpected text after the layout", rd.pos)
        return _resolve(rd.values, strict)


# --- named layouts ----------------------------------------------------------------------

DEFINED = {
    "iso": "yyyy-mm-dd[T]hg:ii:sszz", "isodate": "yyyy-mm-dd", "isotime": "hg:ii:ss",
    "isomilli": "yyyy-mm-dd[T]hg:ii:ss.fffzz", "isonano": "yyyy-mm-dd[T]hg:ii:ss.fffffffffzz",
    "isoweekdate": "kkkk-[W]kk-w", "ordinaldate": "yyyy-jjj", "monthyear": "yyyy-mm",
    "sql": "yyyy-mm-dd hg:ii:ss", "compact": "yyyymmddhgiiss", "shorttime": "h:ii aa",
    "stamp": "mmm db hg:ii:ss", "longdate": "mmmm d, yyyy",
}
INTRINSIC = {"rfc3339", "http", "unix", "epochmilli"}
ALIASES = {"datetime": "sql", "epoch": "unix"}
HTTP_SHAPE = "www, dd mmm yyyy hg:ii:ss [GMT]"
_RFC3339 = re.compile(r"^(\d{4})-(\d\d)-(\d\d)[Tt ](\d\d):(\d\d):(\d\d)(\.\d+)?([Zz]|[+-]\d\d:\d\d)$")
_INTEGER = re.compile(r"^-?(0|[1-9][0-9]*)$")


def lookup(name: str) -> str:
    key = ascii_lower(name)
    key = ALIASES.get(key, key)
    if key not in DEFINED and key not in INTRINSIC:
        raise NitesError("parse", f"unknown named layout {name!r}")
    return key


def format_named(name: str, t: Instant) -> str:
    key = lookup(name)
    if key in DEFINED:
        return compile_layout(DEFINED[key]).format(t)
    if key == "rfc3339":
        return compile_layout(DEFINED["iso"]).format(t)
    if key == "http":
        return compile_layout(HTTP_SHAPE).format(t.to_utc())
    if key == "unix":
        return str(t.epoch_seconds())
    return str(t.epoch_seconds() * 1000 + t.nanos // 1_000_000)  # epochmilli


def parse_named(name: str, text: str, strict: bool = False) -> Instant:
    key = lookup(name)
    if key in DEFINED:
        return compile_layout(DEFINED[key]).parse(text, strict)
    if key == "http":
        return compile_layout(HTTP_SHAPE).parse(text, strict)
    if key == "rfc3339":
        m = _RFC3339.match(text)
        if not m:
            raise _parse_error("not an RFC 3339 date-time", 0)
        y, mo, d, h, mi, s = (int(g) for g in m.groups()[:6])
        if not (1 <= mo <= 12 and 1 <= d <= days_in_month(y, mo) and h <= 23 and mi <= 59 and s <= 59):
            raise _parse_error("field out of range", 0)
        nanos = int(m.group(7)[1:10].ljust(9, "0")) if m.group(7) else 0
        z = m.group(8)
        if z in ("Z", "z"):
            off = 0
        else:
            oh, om = int(z[1:3]), int(z[4:6])
            if oh > 23 or om > 59:
                raise _parse_error("offset out of range", 0)
            off = (oh * 3600 + om * 60) * (-1 if z[0] == "-" else 1)
        if off == 0:
            return Instant(y, mo, d, h, mi, s, nanos)
        return Instant(y, mo, d, h, mi, s, nanos, off, None, None)
    if not _INTEGER.match(text):
        raise _parse_error("not a decimal integer without leading zeros", 0)
    n = int(text)
    if key == "unix":
        return from_epoch(n)
    secs, ms = divmod(n, 1000)
    return from_epoch(secs, ms * 1_000_000)
