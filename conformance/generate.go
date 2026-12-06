// Command generate writes vectors.json, the conformance suite for NITES 1.0.
//
// Every expected value is computed from Go's time package, never typed in. A second,
// independent implementation (nites.py, with its own calendar arithmetic) recomputes
// every vector, and check.py fails if the two disagree. A vector is published only when
// both implementations agree on it.
//
// Run:  cd conformance && go run . && python check.py
//
// Schema of vectors.json (schema 2):
//
//	spec, schema       identification
//	instants           name -> {local, zone, utc}; "primary", "secondary" and "utc" are
//	                   normative, the rest are edge cases used by single vectors
//	format             {group, instant, layout, expected, note}: formatting `instant`
//	                   with `layout` MUST give `expected`
//	format_errors      {instant, layout, code}: formatting MUST fail with `code`
//	named_layouts      {name, definition, intrinsic, expected: {instant: output}}; a
//	                   definition is a NITES layout, empty for intrinsic entries
//	aliases            alias -> name
//	parse              {layout | named, input, expected | error, accept_or_error, optional,
//	                   note}: `named` selects a named layout instead of a layout string;
//	                   expected is the parsed instant; accept_or_error means an
//	                   implementation MAY reject the input instead (a disagreeing derived
//	                   field); optional means parsing this layout is optional (format-only
//	                   tokens), and an implementation that does not support it MUST fail
//	                   with P1 before reading input
//	compile_errors     {layout, code}: compiling MUST fail with `code`
//	compile_ok         layouts that MUST compile
package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"
	_ "time/tzdata" // embed the IANA database so every zone resolves on every platform
)

// --- schema ---------------------------------------------------------------------------

type Instant struct {
	Local string `json:"local"`
	Zone  string `json:"zone"`
	UTC   string `json:"utc"`
}

type Format struct {
	Group    string `json:"group"`
	Instant  string `json:"instant"`
	Layout   string `json:"layout"`
	Expected string `json:"expected"`
	Note     string `json:"note,omitempty"`
}

type FormatError struct {
	Instant string `json:"instant"`
	Layout  string `json:"layout"`
	Code    string `json:"code"`
	Note    string `json:"note,omitempty"`
}

type Named struct {
	Name       string            `json:"name"`
	Definition string            `json:"definition"`
	Intrinsic  bool              `json:"intrinsic"`
	Expected   map[string]string `json:"expected"`
}

type Parse struct {
	Layout        string `json:"layout,omitempty"`
	Named         string `json:"named,omitempty"`
	Input         string `json:"input"`
	Expected      string `json:"expected,omitempty"`
	Error         string `json:"error,omitempty"`
	AcceptOrError bool   `json:"accept_or_error,omitempty"`
	Optional      bool   `json:"optional,omitempty"`
	Note          string `json:"note,omitempty"`
}

type CompileError struct {
	Layout string `json:"layout"`
	Code   string `json:"code"`
	Note   string `json:"note,omitempty"`
}

type Suite struct {
	Spec          string             `json:"spec"`
	Schema        int                `json:"schema"`
	Instants      map[string]Instant `json:"instants"`
	Format        []Format           `json:"format"`
	FormatErrors  []FormatError      `json:"format_errors"`
	NamedLayouts  []Named            `json:"named_layouts"`
	Aliases       map[string]string  `json:"aliases"`
	Parse         []Parse            `json:"parse"`
	CompileErrors []CompileError     `json:"compile_errors"`
	CompileOK     []string           `json:"compile_ok"`
}

// --- instants -------------------------------------------------------------------------

const stamp = "2006-01-02T15:04:05.999999999Z07:00"

func zone(name string) *time.Location {
	loc, err := time.LoadLocation(name)
	if err != nil {
		fmt.Fprintln(os.Stderr, "FATAL: load zone:", err)
		os.Exit(1)
	}
	return loc
}

var (
	kolkata  = zone("Asia/Kolkata")
	stJohns  = zone("America/St_Johns")
	instants = map[string]time.Time{}
)

func addInstant(name string, t time.Time) { instants[name] = t }

func describe(t time.Time) Instant {
	return Instant{t.Format("2006-01-02T15:04:05.999999999"), t.Location().String(), t.UTC().Format(stamp)}
}

// --- field arithmetic, all from the time package ---------------------------------------

func isoWeekday(t time.Time) int { return (int(t.Weekday())+6)%7 + 1 }

func hour12(t time.Time) int {
	if h := t.Hour() % 12; h != 0 {
		return h
	}
	return 12
}

func quarter(t time.Time) int { return (int(t.Month())-1)/3 + 1 }

func ordinal(n int) string {
	suffix := "th"
	if n%100 < 11 || n%100 > 13 {
		switch n % 10 {
		case 1:
			suffix = "st"
		case 2:
			suffix = "nd"
		case 3:
			suffix = "rd"
		}
	}
	return fmt.Sprintf("%d%s", n, suffix)
}

func year4(y int) string {
	if y < 0 {
		return fmt.Sprintf("-%04d", -y)
	}
	return fmt.Sprintf("%04d", y)
}

// offset renders the zone offset truncated to minutes. basic is ±hhmm, extended ±hh:mm.
// isoZ makes an exactly-zero offset render as "Z".
func offset(t time.Time, extended, isoZ bool) string {
	_, secs := t.Zone()
	if secs == 0 && isoZ {
		return "Z"
	}
	sign := "+"
	if secs < 0 {
		sign, secs = "-", -secs
	}
	h, m := secs/3600, secs%3600/60
	if extended {
		return fmt.Sprintf("%s%02d:%02d", sign, h, m)
	}
	return fmt.Sprintf("%s%02d%02d", sign, h, m)
}

func fraction(t time.Time, width int, compact bool) string {
	s := fmt.Sprintf("%09d", t.Nanosecond())[:width]
	if compact {
		s = strings.TrimRight(s, "0")
		if s == "" {
			s = "0"
		}
	}
	return s
}

// token computes the output of one field token. It is the Go side of the cross-check and
// is written from the rung table, not from the Python implementation.
func token(t time.Time, tok string) string {
	isoY, isoW := t.ISOWeek()
	abbr, _ := t.Zone()
	switch tok {
	case "yy":
		return fmt.Sprintf("%02d", t.Year()%100)
	case "yyyy":
		return year4(t.Year())
	case "q":
		return fmt.Sprint(quarter(t))
	case "qq":
		return fmt.Sprintf("%02d", quarter(t))
	case "qqq":
		return fmt.Sprintf("Q%d", quarter(t))
	case "qqqq":
		return ordinal(quarter(t)) + " quarter"
	case "qqqu":
		return strings.ToUpper(ordinal(quarter(t)) + " quarter")
	case "qb":
		return fmt.Sprintf("%2d", quarter(t))
	case "qt":
		return ordinal(quarter(t))
	case "m":
		return fmt.Sprint(int(t.Month()))
	case "mm":
		return fmt.Sprintf("%02d", int(t.Month()))
	case "mmm":
		return t.Format("Jan")
	case "mmmm":
		return t.Format("January")
	case "mmu":
		return strings.ToUpper(t.Format("Jan"))
	case "mmmu":
		return strings.ToUpper(t.Format("January"))
	case "mb":
		return fmt.Sprintf("%2d", int(t.Month()))
	case "mt":
		return ordinal(int(t.Month()))
	case "d":
		return fmt.Sprint(t.Day())
	case "dd":
		return fmt.Sprintf("%02d", t.Day())
	case "db":
		return fmt.Sprintf("%2d", t.Day())
	case "dt":
		return ordinal(t.Day())
	case "w":
		return fmt.Sprint(isoWeekday(t))
	case "ww":
		return fmt.Sprintf("%02d", isoWeekday(t))
	case "www":
		return t.Format("Mon")
	case "wwww":
		return t.Format("Monday")
	case "wwu":
		return strings.ToUpper(t.Format("Mon"))
	case "wwwu":
		return strings.ToUpper(t.Format("Monday"))
	case "wb":
		return fmt.Sprintf("%2d", isoWeekday(t))
	case "j":
		return fmt.Sprint(t.YearDay())
	case "jjj":
		return fmt.Sprintf("%03d", t.YearDay())
	case "jjb":
		return fmt.Sprintf("%3d", t.YearDay())
	case "k":
		return fmt.Sprint(isoW)
	case "kk":
		return fmt.Sprintf("%02d", isoW)
	case "kb":
		return fmt.Sprintf("%2d", isoW)
	case "kkkk":
		return year4(isoY)
	case "h":
		return fmt.Sprint(hour12(t))
	case "hh":
		return fmt.Sprintf("%02d", hour12(t))
	case "hb":
		return fmt.Sprintf("%2d", hour12(t))
	case "hg":
		return fmt.Sprintf("%02d", t.Hour())
	case "i":
		return fmt.Sprint(t.Minute())
	case "ii":
		return fmt.Sprintf("%02d", t.Minute())
	case "ib":
		return fmt.Sprintf("%2d", t.Minute())
	case "s":
		return fmt.Sprint(t.Second())
	case "ss":
		return fmt.Sprintf("%02d", t.Second())
	case "sb":
		return fmt.Sprintf("%2d", t.Second())
	case "aa":
		return t.Format("PM")
	case "z":
		return offset(t, false, true)
	case "zz":
		return offset(t, true, true)
	case "o":
		return offset(t, false, false)
	case "oo":
		return offset(t, true, false)
	case "v":
		return abbr
	case "vv":
		return t.Location().String()
	}
	if n := len(tok); n >= 1 && n <= 9 && tok == strings.Repeat("f", n) {
		return fraction(t, n, false)
	}
	if n := len(tok); n >= 2 && n <= 9 && tok == strings.Repeat("f", n-1)+"c" {
		return fraction(t, n, true)
	}
	fmt.Fprintln(os.Stderr, "FATAL: no rule for token", tok)
	os.Exit(1)
	return ""
}

// --- main -----------------------------------------------------------------------------

func main() {
	primary := time.Date(2026, 3, 14, 17, 9, 26, 535897932, kolkata)
	secondary := time.Date(2026, 2, 5, 6, 7, 8, 0, kolkata)
	utc := time.Date(2026, 12, 31, 0, 5, 9, 120000000, time.UTC)
	addInstant("primary", primary)
	addInstant("secondary", secondary)
	addInstant("utc", utc)

	var f []Format
	add := func(group, inst, layout, expected, note string) {
		f = append(f, Format{group, inst, layout, expected, note})
	}
	tokens := func(group, inst string, toks ...string) {
		for _, tok := range toks {
			add(group, inst, tok, token(instants[inst], tok), "")
		}
	}

	// Primary: every token. It separates the clocks (5 against 17) and is not UTC.
	tokens("primary", "primary",
		"yy", "yyyy", "q", "qq", "qqq", "qqqq", "m", "mm", "mmm", "mmmm", "d", "dd",
		"j", "jjj", "w", "ww", "www", "wwww", "k", "kk", "kkkk",
		"h", "hh", "hg", "i", "ii", "s", "ss",
		"f", "ff", "fff", "ffffff", "fffffffff", "aa", "z", "zz", "o", "oo", "v", "vv",
		"qb", "mb", "db", "wb", "kb", "jjb", "hb", "ib", "sb",
		"dt", "mt", "qt", "mmu", "mmmu", "wwu", "wwwu", "qqqu", "fc", "ffc")
	// Secondary: every padded field is a single digit, so padding is observable.
	tokens("secondary", "secondary",
		"d", "dd", "db", "q", "qq", "qb", "m", "mm", "mb", "h", "hh", "hb", "hg",
		"i", "ii", "ib", "s", "ss", "sb", "w", "ww", "wb", "j", "jjj", "jjb",
		"k", "kk", "kb", "aa")
	// UTC: z and zz emit Z; hour 0 is 12 on the 12-hour clock; ISO week 53.
	tokens("utc", "utc",
		"z", "zz", "o", "oo", "v", "vv", "h", "hh", "hg", "aa", "d", "j", "jjj",
		"w", "k", "kk", "kkkk", "fff", "ffc")

	// Edge cases, one instant each.
	edge := func(name string, t time.Time, toks ...string) {
		addInstant(name, t)
		tokens("edge", name, toks...)
	}
	edge("noon", time.Date(2026, 3, 14, 12, 5, 0, 0, kolkata), "h", "hh", "hg", "aa")
	edge("year999", time.Date(999, 3, 14, 0, 0, 0, 0, time.UTC), "yy", "yyyy")
	edge("year0", time.Date(0, 3, 14, 0, 0, 0, 0, time.UTC), "yyyy", "j")
	edge("year-5", time.Date(-5, 3, 14, 0, 0, 0, 0, time.UTC), "yyyy")
	edge("year12026", time.Date(12026, 3, 14, 0, 0, 0, 0, time.UTC), "yyyy")
	edge("stjohns", time.Date(2026, 1, 15, 9, 0, 0, 0, stJohns), "z", "zz", "o", "oo", "v")
	edge("lmt", time.Date(1850, 1, 1, 12, 0, 0, 0, kolkata), "z", "zz", "v")
	for _, day := range []int{1, 2, 3, 11, 12, 13, 21, 22, 23} {
		edge(fmt.Sprintf("march%d", day), time.Date(2026, 3, day, 0, 0, 0, 0, kolkata), "dt")
	}
	for _, t := range []time.Time{
		time.Date(2024, 12, 30, 0, 0, 0, 0, time.UTC),
		time.Date(2025, 12, 30, 0, 0, 0, 0, time.UTC),
		time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC),
		time.Date(2021, 1, 3, 0, 0, 0, 0, time.UTC),
	} {
		name := "week-" + t.Format("2006-01-02")
		addInstant(name, t)
		y, w := t.ISOWeek()
		add("week", name, "kkkk-[W]kk-w", fmt.Sprintf("%s-W%02d-%d", year4(y), w, isoWeekday(t)), "ISO week date")
		add("week", name, "yyyy-mm-dd", t.Format("2006-01-02"), "the calendar date beside it")
	}

	// Compact fractions.
	for _, c := range []struct {
		nanos  int
		layout string
		note   string
	}{
		{535897932, "ss.ffffffffc", "nothing to trim"},
		{500000000, "ss.ffffffffc", "trims to a single digit"},
		{120000000, "ss.ffc", "trims within the requested width"},
		{120000000, "ss.fff", "without c, the width is exact"},
		{0, "ss.ffffffffc", "never trims below one digit, so no dangling dot"},
		{0, "ss.fff", "without c, zeros are kept"},
	} {
		name := fmt.Sprintf("nanos%d", c.nanos)
		t := time.Date(2026, 3, 14, 17, 9, 26, c.nanos, kolkata)
		addInstant(name, t)
		width := strings.Count(c.layout, "f")
		compact := strings.HasSuffix(c.layout, "c")
		if compact {
			width++
		}
		add("fraction", name, c.layout, fmt.Sprintf("%02d.%s", t.Second(), fraction(t, width, compact)), c.note)
	}

	// Literals and escaping, at the primary instant.
	p := primary
	for _, c := range []struct{ layout, expected, note string }{
		{"[[yyyy-mm-dd hg:ii:ss]]", "[" + p.Format("2006-01-02 15:04:05") + "]", "doubled brackets emit literal brackets"},
		{"[[]]yyyy", "[]" + p.Format("2006"), "doubled brackets with nothing between them"},
		{"wwww['s]", p.Format("Monday") + "'s", "the apostrophe is a non-letter"},
		{"hh[h] ii[m]", fmt.Sprintf("%02dh %02dm", hour12(p), p.Minute()), "single letters as text; hh is the 12-hour clock"},
		{"yyyy-mm-dd 00:00", p.Format("2006-01-02") + " 00:00", "digits are always literal"},
		{"[a]]b]yyyy", "a]b" + p.Format("2006"), "inside a bracketed literal, ]] is a literal ]"},
		{"[a[b]yyyy", "a[b" + p.Format("2006"), "inside a bracketed literal, [ needs no escaping"},
		{"[Week ]k", fmt.Sprintf("Week %d", func() int { _, w := p.ISOWeek(); return w }()), "a word as text"},
		{"YYYY-MM-DD", p.Format("2006-01-02"), "case is never semantic"},
		{"yyyy-mm-dd[t]hg:ii", p.Format("2006-01-02") + "t" + p.Format("15:04"), "literal text keeps its case on output"},
		{"mm[]m", fmt.Sprintf("%02d%d", int(p.Month()), int(p.Month())), "[] separates two runs of one letter"},
		{"www, dd mmm yyyy hg:ii:ss [GMT]", p.Format("Mon, 02 Jan 2006 15:04:05") + " GMT", "the label is text; nothing converts the instant"},
		{"wwww, d mmmm yyyy", p.Format("Monday, 2 January 2006"), ""},
	} {
		add("literal", "primary", c.layout, c.expected, c.note)
	}

	// Named layouts.
	nl := []Named{}
	named := func(name, def string, intrinsic bool, out func(time.Time) string) {
		nl = append(nl, Named{name, def, intrinsic, map[string]string{
			"primary": out(primary), "utc": out(utc)}})
	}
	named("iso", "yyyy-mm-dd[T]hg:ii:sszz", false, func(t time.Time) string { return t.Format("2006-01-02T15:04:05Z07:00") })
	named("isodate", "yyyy-mm-dd", false, func(t time.Time) string { return t.Format("2006-01-02") })
	named("isotime", "hg:ii:ss", false, func(t time.Time) string { return t.Format("15:04:05") })
	named("isomilli", "yyyy-mm-dd[T]hg:ii:ss.fffzz", false, func(t time.Time) string { return t.Format("2006-01-02T15:04:05.000Z07:00") })
	named("isonano", "yyyy-mm-dd[T]hg:ii:ss.fffffffffzz", false, func(t time.Time) string { return t.Format("2006-01-02T15:04:05.000000000Z07:00") })
	named("isoweekdate", "kkkk-[W]kk-w", false, func(t time.Time) string {
		y, w := t.ISOWeek()
		return fmt.Sprintf("%s-W%02d-%d", year4(y), w, isoWeekday(t))
	})
	named("ordinaldate", "yyyy-jjj", false, func(t time.Time) string { return fmt.Sprintf("%s-%03d", year4(t.Year()), t.YearDay()) })
	named("monthyear", "yyyy-mm", false, func(t time.Time) string { return t.Format("2006-01") })
	named("sql", "yyyy-mm-dd hg:ii:ss", false, func(t time.Time) string { return t.Format("2006-01-02 15:04:05") })
	named("compact", "yyyymmddhgiiss", false, func(t time.Time) string { return t.Format("20060102150405") })
	named("shorttime", "h:ii aa", false, func(t time.Time) string { return t.Format("3:04 PM") })
	named("stamp", "mmm db hg:ii:ss", false, func(t time.Time) string { return t.Format("Jan _2 15:04:05") })
	named("longdate", "mmmm d, yyyy", false, func(t time.Time) string { return t.Format("January 2, 2006") })
	named("rfc3339", "", true, func(t time.Time) string { return t.Format(time.RFC3339) })
	named("http", "", true, func(t time.Time) string { return t.UTC().Format("Mon, 02 Jan 2006 15:04:05 GMT") })
	named("unix", "", true, func(t time.Time) string { return fmt.Sprint(t.Unix()) })
	named("epochmilli", "", true, func(t time.Time) string { return fmt.Sprint(t.UnixMilli()) })

	// Parse vectors. Expected instants are built with time.Date from the rule each one
	// illustrates, independently of any parser.
	var pv []Parse
	ok := func(layout, input string, want time.Time, note string) {
		pv = append(pv, Parse{Layout: layout, Input: input, Expected: want.Format(stamp), Note: note})
	}
	either := func(layout, input string, want time.Time, note string) {
		pv = append(pv, Parse{Layout: layout, Input: input, Expected: want.Format(stamp), AcceptOrError: true, Note: note})
	}
	optional := func(layout, input string, want time.Time, note string) {
		pv = append(pv, Parse{Layout: layout, Input: input, Expected: want.Format(stamp), Optional: true, Note: note})
	}
	fail := func(layout, input, note string) {
		pv = append(pv, Parse{Layout: layout, Input: input, Error: "parse", Note: note})
	}
	u := time.UTC
	d := func(y int, m time.Month, day, h, mi, s, ns int, loc *time.Location) time.Time {
		return time.Date(y, m, day, h, mi, s, ns, loc)
	}
	ok("yyyy-mm-dd", "2026-03-14", d(2026, 3, 14, 0, 0, 0, 0, u), "absent time fields are zero, absent zone is UTC")
	ok("yy-mm-dd", "68-01-01", d(2068, 1, 1, 0, 0, 0, 0, u), "century window: 00-68 is 2000-2068")
	ok("yy-mm-dd", "69-01-01", d(1969, 1, 1, 0, 0, 0, 0, u), "century window: 69-99 is 1969-1999")
	ok("mm-dd", "03-14", d(0, 3, 14, 0, 0, 0, 0, u), "absent year is year 0")
	ok("mm-dd", "02-29", d(0, 2, 29, 0, 0, 0, 0, u), "year 0 is a leap year, so 29 February without a year is valid")
	fail("yyyy-mm-dd", "2026-02-29", "2026 is not a leap year")
	fail("yyyy-mm-dd", "2026-13-01", "month 13")
	ok("d.m.yyyy", "05.3.2026", d(2026, 3, 5, 0, 0, 0, 0, u), "rung 1 accepts a leading zero")
	fail("dd.mm.yyyy", "5.03.2026", "rung 2 requires exactly two digits")
	ok("yyyymmdd", "20260314", d(2026, 3, 14, 0, 0, 0, 0, u), "fixed widths need no separators")
	ok("yyyy", "-0005", d(-5, 1, 1, 0, 0, 0, 0, u), "a negative year")
	fail("yyyy", "+2026", "a plus sign is not accepted")
	ok("dd mmm yyyy", "14 mar 2026", d(2026, 3, 14, 0, 0, 0, 0, u), "names are read in any case")
	fail("dd mmm yyyy", "14 March 2026", "mmm reads the short name only")
	ok("dd mmmm yyyy", "14 MARCH 2026", d(2026, 3, 14, 0, 0, 0, 0, u), "")
	ok("yyyy-mm-dd[T]hg:ii", "2026-03-14t17:09", d(2026, 3, 14, 17, 9, 0, 0, u), "literal text is read in any case")
	ok("hh:ii aa", "12:05 AM", d(0, 1, 1, 0, 5, 0, 0, u), "12 AM is hour 0")
	ok("hh:ii aa", "12:05 PM", d(0, 1, 1, 12, 5, 0, 0, u), "12 PM is hour 12")
	ok("hh:ii aa", "05:09 pm", d(0, 1, 1, 17, 9, 0, 0, u), "")
	ok("hh:ii", "12:05", d(0, 1, 1, 12, 5, 0, 0, u), "no marker, no transformation")
	fail("hh:ii", "17:09", "17 is not a 12-hour reading")
	ok("hg:ii", "17:09", d(0, 1, 1, 17, 9, 0, 0, u), "")
	either("hg:ii aa", "17:09 AM", d(0, 1, 1, 17, 9, 0, 0, u), "a marker beside the 24-hour clock is derived")
	fail("hg:ii:ss", "23:59:60", "leap seconds are rejected")
	ok("www, dd mmm yyyy", "Sat, 14 Mar 2026", d(2026, 3, 14, 0, 0, 0, 0, u), "the weekday agrees")
	either("www, dd mmm yyyy", "Sun, 14 Mar 2026", d(2026, 3, 14, 0, 0, 0, 0, u), "the weekday disagrees; the date comes from the determining fields")
	fail("www, dd mmm yyyy", "Xyz, 14 Mar 2026", "not a weekday name")
	ok("qqq yyyy", "Q3 2026", d(2026, 7, 1, 0, 0, 0, 0, u), "a quarter with no month sets the month")
	either("qqq yyyy-mm-dd", "Q3 2026-03-14", d(2026, 3, 14, 0, 0, 0, 0, u), "the quarter disagrees with the month")
	ok("yyyy-jjj", "2026-073", d(2026, 3, 14, 0, 0, 0, 0, u), "the ordinal date")
	fail("yyyy-jjj", "2026-366", "2026 has 365 days")
	ok("yyyy-mm-dd (jjj)", "2026-03-14 (073)", d(2026, 3, 14, 0, 0, 0, 0, u), "two determining fields that agree")
	fail("yyyy-mm-dd (jjj)", "2026-03-14 (074)", "two determining fields that disagree")
	ok("mmm db", "Mar  5", d(0, 3, 5, 0, 0, 0, 0, u), "blank-padded input: leading space")
	ok("mmm db", "Mar 05", d(0, 3, 5, 0, 0, 0, 0, u), "blank-padded input: leading zero")
	ok("mmm db", "Mar 5", d(0, 3, 5, 0, 0, 0, 0, u), "blank-padded input: neither")
	ok("ss.fff", "26.535", d(0, 1, 1, 0, 0, 26, 535000000, u), "")
	fail("ss.fff", "26.53", "fff requires exactly three digits")
	ok("ss.ffffffffc", "26.5", d(0, 1, 1, 0, 0, 26, 500000000, u), "a compact fraction reads 1 to 9 digits")
	ok("hg:iiz", "17:09+0530", d(0, 1, 1, 17, 9, 0, 0, time.FixedZone("", 19800)), "")
	ok("hg:iizz", "11:39Z", d(0, 1, 1, 11, 39, 0, 0, u), "")
	ok("hg:iizz", "11:39z", d(0, 1, 1, 11, 39, 0, 0, u), "")
	ok("hg:iizz", "11:39-00:00", d(0, 1, 1, 11, 39, 0, 0, u), "-00:00 is UTC")
	fail("hg:iio", "11:39Z", "o never reads Z")
	fail("hg:iizz", "11:39+25:00", "offset hour out of range")
	ok("yyyy-mm-dd hg:ii vv", "2026-03-14 17:09 Asia/Kolkata", d(2026, 3, 14, 17, 9, 0, 0, kolkata), "")
	ok("yyyy-mm-dd hg:ii vv", "2026-03-14 17:09 asia/kolkata", d(2026, 3, 14, 17, 9, 0, 0, kolkata), "zone identifiers are read in any case")
	ok("yyyy-mm-dd hg:iizz vv", "2026-03-14 17:09+05:30 Asia/Kolkata", d(2026, 3, 14, 17, 9, 0, 0, kolkata), "the offset agrees with the zone")
	fail("yyyy-mm-dd hg:iizz vv", "2026-03-14 17:09+01:00 Asia/Kolkata", "the offset disagrees with the zone")
	fail("yyyy-mm-dd hg:ii vv", "2026-03-14 17:09 Asia/Nowhere", "unknown zone identifier")
	ok("kkkk-[W]kk-w", "2026-W11-6", d(2026, 3, 14, 0, 0, 0, 0, u), "")
	ok("kkkk-[W]kk-w", "2026-W01-2", d(2025, 12, 30, 0, 0, 0, 0, u), "week 1 of 2026 starts in 2025")
	ok("kkkk-[W]kk", "2026-W11", d(2026, 3, 9, 0, 0, 0, 0, u), "absent weekday is Monday")
	ok("kkkk-[W]kk", "2026-W53", d(2026, 12, 28, 0, 0, 0, 0, u), "2026 has 53 weeks")
	fail("kkkk-[W]kk", "2025-W53", "2025 has 52 weeks")
	ok("kkkk", "2026", d(2025, 12, 29, 0, 0, 0, 0, u), "week 1, Monday")
	optional("dt mmmm yyyy", "14th March 2026", d(2026, 3, 14, 0, 0, 0, 0, u), "parsing ordinals is optional")
	optional("yyyy-mm-dd hg:ii v", "2026-03-14 17:09 IST", d(2026, 3, 14, 17, 9, 0, 0, u), "parsing v is optional; the abbreviation never sets the offset")

	namedParse := func(name, input string, want time.Time, note string) {
		pv = append(pv, Parse{Named: name, Input: input, Expected: want.Format(stamp), Note: note})
	}
	namedFail := func(name, input, note string) {
		pv = append(pv, Parse{Named: name, Input: input, Error: "parse", Note: note})
	}
	ist := time.FixedZone("", 19800)
	namedParse("iso", "2026-03-14T17:09:26+05:30", d(2026, 3, 14, 17, 9, 26, 0, ist), "")
	namedFail("iso", "2026-03-14T11:39:26.535Z", "iso has no fraction")
	namedParse("rfc3339", "2026-03-14T11:39:26.535Z", d(2026, 3, 14, 11, 39, 26, 535000000, u), "the JavaScript toISOString form")
	namedParse("rfc3339", "2026-03-14 17:09:26+05:30", d(2026, 3, 14, 17, 9, 26, 0, ist), "a space separator")
	namedParse("rfc3339", "2026-03-14t11:39:26z", d(2026, 3, 14, 11, 39, 26, 0, u), "lower case t and z")
	namedParse("rfc3339", "2026-03-14T17:09:26.535897932+05:30", d(2026, 3, 14, 17, 9, 26, 535897932, ist), "")
	namedFail("rfc3339", "2026-03-14T17:09+05:30", "seconds are required")
	namedParse("http", "Sat, 14 Mar 2026 11:39:26 GMT", d(2026, 3, 14, 11, 39, 26, 0, u), "")
	namedParse("unix", "1773488366", d(2026, 3, 14, 11, 39, 26, 0, u), "")
	namedParse("unix", "-1", d(1969, 12, 31, 23, 59, 59, 0, u), "")
	namedFail("unix", "01773488366", "no leading zeros")
	namedParse("epochmilli", "1773488366535", d(2026, 3, 14, 11, 39, 26, 535000000, u), "")
	namedParse("isoweekdate", "2026-W11-6", d(2026, 3, 14, 0, 0, 0, 0, u), "")
	namedParse("DateTime", "2026-03-14 17:09:26", d(2026, 3, 14, 17, 9, 26, 0, u), "names are case-insensitive; datetime is an alias of sql")

	ce := []CompileError{
		{"hhh", "E1", "24-hour is hg"}, {"hhhh", "E1", ""}, {"yyy", "E1", ""}, {"y", "E1", ""},
		{"a", "E1", "am/pm is aa"}, {"kkk", "E1", ""}, {"mmmmm", "E1", ""}, {"jj", "E1", ""},
		{"ffffffffff", "E1", "ten fraction digits"}, {"ddt", "E1", "day has no rung 3"}, {"hhg", "E1", ""},
		{"ddd", "E2", "the weekday is www"}, {"dddd", "E2", ""},
		{"p", "E3", ""}, {"e", "E3", "reserved for an era"}, {"x", "E3", ""}, {"byyyy", "E3", "a modifier with no field before it"},
		{"mu", "E4", "uppercase on a number"}, {"yb", "E4", ""}, {"yyyb", "E4", ""}, {"qqu", "E4", "Q1 is already uppercase"},
		{"au", "E4", ""}, {"hgb", "E4", "two modifiers"}, {"ig", "E4", "g applies to the hour only"},
		{"yt", "E4", "ordinals apply to day, month and quarter"}, {"sc", "E4", "c applies to fractions only"}, {"vu", "E4", ""},
		{"[yyyy", "E5", "unterminated bracket"}, {"yyyy]", "E5", "unmatched bracket"},
		{"md", "E6", ""}, {"m[]d", "E6", "[] does not separate"}, {"dmm", "E6", "a variable-width field before a number"},
		{"hii", "E6", ""}, {"dbmm", "E6", "blank-padded fields are variable-width"}, {"ss.ffcss", "E6", ""},
		{"kkkk-mm", "E7", "week and calendar fields"}, {"yyyy-[W]kk", "E7", ""}, {"kkkk-[Q]q", "E7", ""},
		{"[T]", "E8", "no fields"}, {"2006-01-02", "E8", "a pasted Go layout"}, {"", "E8", "empty"},
	}
	okLayouts := []string{
		"yyyymmdd", "mmd", "mm[]m", "kkkk[]kk", "kkkk-[W]kk-w", "HG:II", "yyyy-mm-dd www",
		"hgiiss", "[Week ]k", "qqqu", "ss.fc", "dt mmmm", "vv", "hh:mm",
	}

	fe := []FormatError{{"year-5", "yy", "P2", "yy cannot represent a negative year"}}

	desc := map[string]Instant{}
	for name, t := range instants {
		desc[name] = describe(t)
	}
	s := Suite{
		Spec: "NITES 1.0 Draft (December 2026)", Schema: 2, Instants: desc,
		Format: f, FormatErrors: fe, NamedLayouts: nl,
		Aliases: map[string]string{"datetime": "sql", "epoch": "unix"},
		Parse:   pv, CompileErrors: ce, CompileOK: okLayouts,
	}
	b, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		fmt.Fprintln(os.Stderr, "FATAL: encode:", err)
		os.Exit(1)
	}
	_, src, _, _ := runtime.Caller(0)
	out := filepath.Join(filepath.Dir(src), "vectors.json")
	if err := os.WriteFile(out, append(b, '\n'), 0o644); err != nil {
		fmt.Fprintln(os.Stderr, "FATAL: write:", err)
		os.Exit(1)
	}
	fmt.Printf("wrote %s: %d format, %d named, %d parse, %d compile-error vectors\n",
		out, len(f), len(nl), len(pv), len(ce))
}
