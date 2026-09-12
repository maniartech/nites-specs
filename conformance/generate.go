// Command generate emits conformance/vectors.json for NITES 2.0 (see ../DESIGN.md).
//
// Every expected value is computed from Go's time package rather than written by hand,
// so the conformance table cannot drift from arithmetic error.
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

type Suite struct {
	Spec      string    `json:"spec"`
	Reference string    `json:"reference_instant"`
	Zone      string    `json:"zone"`
	UTC       string    `json:"reference_instant_utc"`
	Vectors   []Vector  `json:"specifiers"`
	Layouts   []Layout  `json:"named_layouts"`
	Examples  []Example `json:"escaping_examples"`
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
		{"ddd", t.Format("Mon"), "weekday short name, en-US", true},
		{"dddd", t.Format("Monday"), "weekday full name, en-US", true},
		{"h", fmt.Sprintf("%d", t.Hour()), "24-hour clock", false},
		{"hh", fmt.Sprintf("%02d", t.Hour()), "24-hour clock, padded", false},
		{"g", fmt.Sprintf("%d", h12), "12-hour clock", false},
		{"gg", fmt.Sprintf("%02d", h12), "12-hour clock, padded", false},
		{"i", fmt.Sprintf("%d", t.Minute()), "", false},
		{"ii", fmt.Sprintf("%02d", t.Minute()), "", false},
		{"s", fmt.Sprintf("%d", t.Second()), "", false},
		{"ss", fmt.Sprintf("%02d", t.Second()), "", false},
		{"a", strings.ToLower(t.Format("PM")), "", false},
		{"z", t.Format("Z07:00"), "Z only when the offset is exactly zero", false},
		{"zz", t.Format("Z0700"), "", false},
		{"o", t.Format("-07:00"), "never emits Z", false},
		{"oo", t.Format("-0700"), "", false},
		{"v", t.Format("MST"), "zone abbreviation", true},
		{"vv", loc.String(), "IANA identifier", false},
		{"iib", " " + fmt.Sprintf("%d", t.Minute()), "blank-pad modifier", false},
		{"dt", "14th", "ordinal modifier, en-US", true},
		{"mt", "3rd", "ordinal modifier, en-US", true},
		{"mmmu", strings.ToUpper(t.Format("Jan")), "uppercase modifier", false},
		{"ddddu", strings.ToUpper(t.Format("Monday")), "uppercase modifier", true},
		{"au", strings.ToUpper(t.Format("PM")), "uppercase modifier", false},
	}
	for _, n := range []int{1, 2, 3, 6, 9} {
		v = append(v, Vector{strings.Repeat("f", n), nanos[:n], fmt.Sprintf("%d fractional digits", n), false})
	}

	l := []Layout{
		{"iso", "yyyy-mm-dd[T]hh:ii:ssz", t.Format("2006-01-02T15:04:05Z07:00"), false},
		{"isodate", "yyyy-mm-dd", t.Format("2006-01-02"), false},
		{"isotime", "hh:ii:ss", t.Format("15:04:05"), false},
		{"isomilli", "yyyy-mm-dd[T]hh:ii:ss.fffz", t.Format("2006-01-02T15:04:05.000Z07:00"), false},
		{"isonano", "yyyy-mm-dd[T]hh:ii:ss.fffffffffz", t.Format("2006-01-02T15:04:05.000000000Z07:00"), false},
		{"sql", "yyyy-mm-dd hh:ii:ss", t.Format("2006-01-02 15:04:05"), false},
		{"compact", "yyyymmddhhiiss", t.Format("20060102150405"), false},
		{"http", "ddd, dd mmm yyyy hh:ii:ss [GMT]", t.UTC().Format("Mon, 02 Jan 2006 15:04:05 GMT"), false},
		{"kitchen", "g:ii a", strings.ToLower(t.Format("3:04 PM")), false},
		{"stamp", "mmm ddb hh:ii:ss", t.Format("Jan _2 15:04:05"), false},
		{"longdate", "mmmm d, yyyy", t.Format("January 2, 2006"), false},
		{"ordinaldate", "yyyy-jjj", fmt.Sprintf("%04d-%03d", t.Year(), t.YearDay()), false},
		{"monthyear", "yyyy-mm", t.Format("2006-01"), false},
		{"isoweekdate", "", fmt.Sprintf("%d-W%02d-%d", isoY, isoW, isoWd), true},
		{"unix", "", fmt.Sprintf("%d", t.Unix()), true},
		{"epochmilli", "", fmt.Sprintf("%d", t.UnixMilli()), true},
	}

	ex := []Example{
		{"[[yyyy-mm-dd hh:ii:ss]]", "[" + t.Format("2006-01-02 15:04:05") + "]",
			"doubled brackets emit literal brackets -- the common log-timestamp shape"},
		{"[[]]", "[]", "doubled brackets with nothing between them"},
		{"dddd['s]", t.Format("Monday") + "'s",
			"apostrophe is a non-letter, so it needs no escaping inside the run"},
		{"hh[h] ii[m]", fmt.Sprintf("%02dh %02dm", t.Hour(), t.Minute()),
			"single letters as text"},
		{"20yy", "20" + fmt.Sprintf("%02d", t.Year()%100),
			"digits are always literal"},
		{"[a]]b]", "a]b", "inside a run, ]] is a literal ] and a lone ] closes"},
		{"[a[b]", "a[b", "inside a run, [ needs no escaping -- runs do not nest"},
	}

	s := Suite{
		"NITES 2.0-draft",
		t.Format("2006-01-02T15:04:05.999999999Z07:00"),
		loc.String(),
		t.UTC().Format("2006-01-02T15:04:05.999999999Z"),
		v, l, ex,
	}
	b, _ := json.MarshalIndent(s, "", "  ")
	os.WriteFile("vectors.json", append(b, '\n'), 0644)
	fmt.Printf("wrote %d specifier vectors, %d named layouts\n", len(v), len(l))
	fmt.Println("zone resolved:", loc.String(), "| abbrev:", t.Format("MST"), "| offset:", t.Format("-07:00"))
}
