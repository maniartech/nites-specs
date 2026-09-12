// Package gotime_test contains the evidence probe backing REVIEW.md.
//
// This is not a test in the assertion sense — it is a reproducible measurement of what
// the NITES reference implementation actually does, used to ground every empirical
// claim in the review tracker. It prints; it does not assert, so that a behavioural
// change shows up as a diff in the output rather than a failure that hides the rest.
//
// To run: copy into the root of a maniartech/gotime v2 checkout and
//
//	go test -run TestNitesProbe -v ./
//
// Measured against gotime v2 at commit 2781a4d on 2026-09-12.
// Note the argument order: gotime.Parse(layout, value).
package gotime_test

import (
	"fmt"
	"testing"
	"time"

	"github.com/maniartech/gotime/v2"
)

// probeInstant is the reference instant used throughout REVIEW.md. Its field values are
// deliberately distinguishable: month 7 differs from day 7 only by position, the hour is
// past noon so 12- and 24-hour renderings differ, and the fraction fills all nine digits.
var probeInstant = time.Date(2025, 7, 7, 14, 30, 45, 123456789, time.UTC)

// showParse prints the result of parsing in, or the error, without failing the test.
func showParse(layout, in string) {
	t, err := gotime.Parse(layout, in)
	if err != nil {
		fmt.Printf("   %-26q <- %-30q => ERR: %v\n", layout, in, err)
		return
	}
	fmt.Printf("   %-26q <- %-30q => %s\n", layout, in, t.Format(time.RFC3339Nano))
}

// TestNitesProbe reproduces Appendix A of REVIEW.md, section by section.
func TestNitesProbe(t *testing.T) {
	t.Run("A.1 formatting", probeFormatting)
	t.Run("A.2 case insensitivity", probeCaseInsensitivity)
	t.Run("A.3 timezones", probeTimezones)
	t.Run("A.4 parsing", probeParsing)
	t.Run("A.5 escaping", probeEscaping)
}

// probeFormatting covers I-02, I-03, I-05, N-05 and N-07: unimplemented specifiers that
// echo verbatim, partial matches that corrupt, and literal text that is destroyed.
func probeFormatting(t *testing.T) {
	for _, layout := range []string{
		"yyyy-mm-dd hh:ii:ss",   // N-07/I-05: hh is 12-hour, so this is 02:30:45
		"yyyy-mm-dd hhhh:ii:ss", // I-02: hhhh, not the spec's hhh, is 24-hour
		"y", "yb", "yt",         // I-03: unimplemented, echoed verbatim
		"mb",                  // I-03: partial match corrupts to "7b"
		"w", "ww", "wb", "wt", // I-03: the whole week-number family is absent
		"hhh", // I-02: spec says 15
		"ht", "it", "st", "sb", "ib",
		"Day", "January", "Monday, dd mmmm yyyy", // N-05: literals destroyed
		"dt mmmm yyyy",                 // works, for contrast
		"hh:ii:ss.000", "hh:ii:ss.999", // N-08/I-07: fractional seconds
	} {
		fmt.Printf("   %-24q => %q\n", layout, gotime.Format(probeInstant, layout))
	}
}

// probeCaseInsensitivity covers I-01. Case-insensitivity is asserted in the abstract,
// the Scope section and gotime's own docs; these four lines are the whole refutation.
func probeCaseInsensitivity(t *testing.T) {
	for _, layout := range []string{
		"yyyy-mm-dd", "YYYY-MM-DD", "Yyyy-Mm-Dd", "YyYy-mM-DD",
	} {
		fmt.Printf("   %-14q => %q\n", layout, gotime.Format(probeInstant, layout))
	}
}

// probeTimezones covers N-01 and N-02: z is a fixed literal that falsifies the instant
// outside UTC, and o silently truncates sub-hour offsets.
func probeTimezones(t *testing.T) {
	zones := []*time.Location{
		time.UTC,
		time.FixedZone("IST", 5*3600+30*60), // India, +05:30 — half-hour offset
		time.FixedZone("NPT", 5*3600+45*60), // Nepal, +05:45 — quarter-hour offset
		time.FixedZone("MST", -7*3600),      // -07:00, the spec's own example zone
	}
	for _, loc := range zones {
		dt := time.Date(2025, 7, 7, 14, 30, 45, 0, loc)
		fmt.Printf("   --- %s (%s) | true instant %s ---\n",
			loc, dt.Format("-07:00"), dt.UTC().Format(time.RFC3339))
		for _, layout := range []string{"z", "zz", "o", "oo", "ooo", "yyyy-mm-ddThhhh:ii:ssz"} {
			fmt.Printf("      %-24q => %q\n", layout, gotime.Format(dt, layout))
		}
	}
}

// probeParsing covers N-13, N-14 and N-15: the century window, adjacent variable-width
// fields, and strict-vs-lenient validation are all inherited from Go and unspecified.
func probeParsing(t *testing.T) {
	fmt.Println("   -- N-13 two-digit year century window --")
	showParse("yy-mm-dd", "69-01-02")
	showParse("yy-mm-dd", "70-01-02")
	showParse("yy-mm-dd", "25-01-02")

	fmt.Println("   -- N-14 adjacent variable-width fields --")
	showParse("md", "712")
	showParse("mdyyyy", "7122025")

	fmt.Println("   -- N-15 strict vs lenient validation --")
	showParse("yyyy-mm-dd", "2025-13-45")
	showParse("yyyy-mm-dd", "2025-02-30")

	fmt.Println("   -- N-01/N-02 timezone round-trip --")
	showParse("yyyy-mm-ddThhhh:ii:ssz", "2025-07-07T14:30:45Z")
	showParse("yyyy-mm-ddThhhh:ii:sso", "2025-07-07T14:30:45+05:30")
	showParse("yyyy-mm-ddThhhh:ii:ssooo", "2025-07-07T14:30:45+05:30")
}

// probeEscaping covers I-04. The backslash escape strips backslashes into the Go layout
// string, where the bare letters are Go tokens again — so the escape is a no-op and
// "January" comes back as the formatted month name.
func probeEscaping(t *testing.T) {
	const layout = `\J\a\n\u\a\r\y dd`
	fmt.Printf("   %q => %q   (expected %q)\n",
		layout, gotime.Format(probeInstant, layout), "January 07")
}
