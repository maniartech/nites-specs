// Command generate emits conformance/vectors.json for NITES 2.0 (see ../DESIGN.md §11).
//
// Every expected value is computed from Go's time package rather than written by hand,
// so the conformance tables cannot drift from arithmetic error.
//
// Run from the repo root:  go run ./conformance
package main

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"time"
	_ "time/tzdata" // embed the IANA database so Asia/Kolkata resolves everywhere
)

type Vector struct {
	Token      string `json:"token"`
	Expected   string `json:"expected"`
	Note       string `json:"note,omitempty"`
	FormatOnly bool   `json:"format_only,omitempty"`
}

type Layout struct {
	Name       string `json:"name"`
	Definition string `json:"definition"`
	Expected   string `json:"expected"`
	Intrinsic  bool   `json:"intrinsic,omitempty"`
}

type Example struct {
	Layout   string `json:"layout"`
	Expected string `json:"expected"`
	Note     string `json:"note"`
}

type Fraction struct {
	Nanos    int    `json:"nanoseconds"`
	Token    string `json:"token"`
	Expected string `json:"expected"`
	Note     string `json:"note"`
}

// Padding models the secondary reference instant, whose every field is a single digit
// so that padded and unpadded rungs render differently and cannot be confused.
type Padding struct {
	Token    string `json:"token"`
	Expected string `json:"expected"`
}

type Suite struct {
	Spec      string     `json:"spec"`
	Reference string     `json:"reference_instant"`
	Zone      string     `json:"zone"`
	UTC       string     `json:"reference_instant_utc"`
	Vectors   []Vector   `json:"specifiers"`
	Layouts   []Layout   `json:"named_layouts"`
	Examples  []Example  `json:"escaping_examples"`
	Fractions []Fraction `json:"fraction_examples"`
	Secondary string     `json:"secondary_instant"`
	Padding   []Padding  `json:"padding_examples"`
}

func main() {
	loc, err := time.LoadLocation("Asia/Kolkata")
	if err != nil {
		fmt.Fprintln(os.Stderr, "FATAL:", err)
		os.Exit(1)
	}
	t := time.Date(2026, 3, 14, 17, 9, 26, 535897932, loc)
	isoWd := (int(t.Weekday())+6)%7 + 1
	h12 := t.Hour() % 12
	if h12 == 0 {
		h12 = 12
	}
	q := (int(t.Month())-1)/3 + 1
	nanos := fmt.Sprintf("%09d", t.Nanosecond())
	isoY, isoW := t.ISOWeek()

	v := []Vector{
		{"yy", fmt.Sprintf("%02d", t.Year()%100), "2 digits; width 1 and 3 are errors", false},
		{"yyyy", fmt.Sprintf("%04d", t.Year()), "year padded to 4", false},
		{"q", fmt.Sprintf("%d", q), "quarter; derived field", true},
		{"qq", fmt.Sprintf("%02d", q), "", true},
		{"qqq", fmt.Sprintf("Q%d", q), "short name", true},
		{"qqqq", "1st quarter", "full name, en-US", true},
		{"m", fmt.Sprintf("%d", int(t.Month())), "", false},
		{"mm", fmt.Sprintf("%02d", int(t.Month())), "", false},
		{"mmm", t.Format("Jan"), "short name, en-US", false},
		{"mmmm", t.Format("January"), "full name, en-US", false},
		{"d", fmt.Sprintf("%d", t.Day()), "", false},
		{"dd", fmt.Sprintf("%02d", t.Day()), "", false},
		{"j", fmt.Sprintf("%d", t.YearDay()), "day of year", false},
		{"jjj", fmt.Sprintf("%03d", t.YearDay()), "day of year padded to 3", false},
		{"w", fmt.Sprintf("%d", isoWd), "weekday number, ISO 1=Monday", true},
		{"ww", fmt.Sprintf("%02d", isoWd), "weekday number, padded", true},
		{"www", t.Format("Mon"), "weekday short name, en-US", true},
		{"wwww", t.Format("Monday"), "weekday full name, en-US", true},
		{"h", fmt.Sprintf("%d", h12), "12-hour clock, unpadded", false},
		{"hh", fmt.Sprintf("%02d", h12), "12-hour clock, padded", false},
		{"hu", fmt.Sprintf("%02d", t.Hour()), "24-hour clock", false},
		{"i", fmt.Sprintf("%d", t.Minute()), "", false},
		{"ii", fmt.Sprintf("%02d", t.Minute()), "", false},
		{"s", fmt.Sprintf("%d", t.Second()), "", false},
		{"ss", fmt.Sprintf("%02d", t.Second()), "", false},
		{"aa", strings.ToLower(t.Format("PM")), "am/pm marker; rung 1 is reserved", false},
		{"z", t.Format("Z07:00"), "Z only when the offset is exactly zero", false},
		{"zz", t.Format("Z0700"), "", false},
		{"o", t.Format("-07:00"), "never emits Z", false},
		{"oo", t.Format("-0700"), "", false},
		{"v", t.Format("MST"), "zone abbreviation", true},
		{"vv", loc.String(), "IANA identifier", false},
		{"qb", fmt.Sprintf("%2d", q), "blank-pad", false},
		{"mb", fmt.Sprintf("%2d", int(t.Month())), "blank-pad", false},
		{"db", fmt.Sprintf("%2d", t.Day()), "blank-pad", false},
		{"wb", fmt.Sprintf("%2d", isoWd), "blank-pad", true},
		{"jjb", fmt.Sprintf("%3d", t.YearDay()), "blank-pad at rung 3", false},
		{"hb", fmt.Sprintf("%2d", h12), "blank-pad", false},
		{"ib", fmt.Sprintf("%2d", t.Minute()), "blank-pad", false},
		{"sb", fmt.Sprintf("%2d", t.Second()), "blank-pad", false},
		{"dt", "14th", "ordinal, en-US", true},
		{"mt", "3rd", "ordinal, en-US", true},
		{"qt", "1st", "ordinal, en-US", true},
		{"mmu", strings.ToUpper(t.Format("Jan")), "uppercase rung 3", false},
		{"mmmu", strings.ToUpper(t.Format("January")), "uppercase rung 4", false},
		{"wwu", strings.ToUpper(t.Format("Mon")), "uppercase rung 3", true},
		{"wwwu", strings.ToUpper(t.Format("Monday")), "uppercase rung 4", true},
		{"au", strings.ToUpper(t.Format("PM")), "uppercase rung 2", false},
	}
	for _, n := range []int{1, 2, 3, 6, 9} {
		v = append(v, Vector{strings.Repeat("f", n), nanos[:n], fmt.Sprintf("%d fractional digits", n), false})
	}

	l := []Layout{
		{"iso", "yyyy-mm-dd[T]hu:ii:ssz", t.Format("2006-01-02T15:04:05Z07:00"), false},
		{"isodate", "yyyy-mm-dd", t.Format("2006-01-02"), false},
		{"isotime", "hu:ii:ss", t.Format("15:04:05"), false},
		{"isomilli", "yyyy-mm-dd[T]hu:ii:ss.fffz", t.Format("2006-01-02T15:04:05.000Z07:00"), false},
		{"isonano", "yyyy-mm-dd[T]hu:ii:ss.fffffffffz", t.Format("2006-01-02T15:04:05.000000000Z07:00"), false},
		{"sql", "yyyy-mm-dd hu:ii:ss", t.Format("2006-01-02 15:04:05"), false},
		{"compact", "yyyymmddhuiiss", t.Format("20060102150405"), false},
		{"http", "www, dd mmm yyyy hu:ii:ss [GMT]", t.UTC().Format("Mon, 02 Jan 2006 15:04:05 GMT"), false},
		{"kitchen", "h:ii aa", strings.ToLower(t.Format("3:04 PM")), false},
		{"stamp", "mmm db hu:ii:ss", t.Format("Jan _2 15:04:05"), false},
		{"longdate", "mmmm d, yyyy", t.Format("January 2, 2006"), false},
		{"ordinaldate", "yyyy-jjj", fmt.Sprintf("%04d-%03d", t.Year(), t.YearDay()), false},
		{"monthyear", "yyyy-mm", t.Format("2006-01"), false},
		{"isoweekdate", "", fmt.Sprintf("%d-W%02d-%d", isoY, isoW, isoWd), true},
		{"unix", "", fmt.Sprintf("%d", t.Unix()), true},
		{"epochmilli", "", fmt.Sprintf("%d", t.UnixMilli()), true},
	}

	ex := []Example{
		{"[[yyyy-mm-dd hu:ii:ss]]", "[" + t.Format("2006-01-02 15:04:05") + "]",
			"doubled brackets emit literal brackets -- the common log-timestamp shape"},
		{"[[]]", "[]", "doubled brackets with nothing between them"},
		{"wwww['s]", t.Format("Monday") + "'s",
			"apostrophe is a non-letter, so it needs no escaping inside the run"},
		{"hh[h] ii[m]", fmt.Sprintf("%02dh %02dm", t.Hour(), t.Minute()),
			"single letters as text"},
		{"20yy", "20" + fmt.Sprintf("%02d", t.Year()%100),
			"digits are always literal"},
		{"[a]]b]", "a]b", "inside a run, ]] is a literal ] and a lone ] closes"},
		{"[a[b]", "a[b", "inside a run, [ needs no escaping -- runs do not nest"},
	}

	// trimDigits models the c modifier: drop trailing zeros, never below one digit.
	trimDigits := func(nanos, width int) string {
		s := fmt.Sprintf("%09d", nanos)[:width]
		s = strings.TrimRight(s, "0")
		if s == "" {
			s = "0"
		}
		return s
	}
	fixed := func(nanos, width int) string { return fmt.Sprintf("%09d", nanos)[:width] }

	fr := []Fraction{
		{535897932, "ffffffffc", trimDigits(535897932, 9), "nothing to trim"},
		{500000000, "ffffffffc", trimDigits(500000000, 9), "trims to a single digit"},
		{120000000, "ffc", trimDigits(120000000, 3), "trims within the requested width"},
		{120000000, "fff", fixed(120000000, 3), "without c, the width is exact"},
		{0, "ffffffffc", trimDigits(0, 9), "never trims below one digit -- no dangling dot"},
		{0, "fff", fixed(0, 3), "without c, zeros are kept"},
	}

	// Secondary instant: every field a single digit, so padding is observable.
	t2 := time.Date(2026, 2, 5, 6, 7, 8, 0, loc)
	h2 := t2.Hour() % 12
	if h2 == 0 {
		h2 = 12
	}
	pad := []Padding{
		{"d", fmt.Sprintf("%d", t2.Day())},
		{"dd", fmt.Sprintf("%02d", t2.Day())},
		{"db", fmt.Sprintf("%2d", t2.Day())},
		{"q", fmt.Sprintf("%d", (int(t2.Month())-1)/3+1)},
		{"qq", fmt.Sprintf("%02d", (int(t2.Month())-1)/3+1)},
		{"qb", fmt.Sprintf("%2d", (int(t2.Month())-1)/3+1)},
		{"m", fmt.Sprintf("%d", int(t2.Month()))},
		{"mm", fmt.Sprintf("%02d", int(t2.Month()))},
		{"mb", fmt.Sprintf("%2d", int(t2.Month()))},
		{"h", fmt.Sprintf("%d", h2)},
		{"hh", fmt.Sprintf("%02d", h2)},
		{"hb", fmt.Sprintf("%2d", h2)},
		{"hu", fmt.Sprintf("%02d", t2.Hour())},
		{"i", fmt.Sprintf("%d", t2.Minute())},
		{"ii", fmt.Sprintf("%02d", t2.Minute())},
		{"ib", fmt.Sprintf("%2d", t2.Minute())},
		{"s", fmt.Sprintf("%d", t2.Second())},
		{"ss", fmt.Sprintf("%02d", t2.Second())},
		{"sb", fmt.Sprintf("%2d", t2.Second())},
		{"w", fmt.Sprintf("%d", (int(t2.Weekday())+6)%7+1)},
		{"ww", fmt.Sprintf("%02d", (int(t2.Weekday())+6)%7+1)},
		{"wb", fmt.Sprintf("%2d", (int(t2.Weekday())+6)%7+1)},
		{"j", fmt.Sprintf("%d", t2.YearDay())},
		{"jjj", fmt.Sprintf("%03d", t2.YearDay())},
		{"jjb", fmt.Sprintf("%3d", t2.YearDay())},
		{"aa", strings.ToLower(t2.Format("PM"))},
	}

	s := Suite{
		"NITES 2.0-draft",
		t.Format("2006-01-02T15:04:05.999999999Z07:00"),
		loc.String(),
		t.UTC().Format("2006-01-02T15:04:05.999999999Z"),
		v, l, ex, fr,
		t2.Format("2006-01-02T15:04:05Z07:00"), pad,
	}
	b, _ := json.MarshalIndent(s, "", "  ")
	os.WriteFile("vectors.json", append(b, '\n'), 0644)
	fmt.Printf("wrote %d specifier vectors, %d named layouts\n", len(v), len(l))
	fmt.Println("zone resolved:", loc.String(), "| abbrev:", t.Format("MST"), "| offset:", t.Format("-07:00"))
}
