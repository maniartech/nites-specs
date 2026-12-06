"""White-box tests for nites.py: calendar arithmetic against the standard library.

Run:  python -m unittest test_nites   (from the conformance directory)
"""

import datetime as dt
import unittest

import nites


class CalendarTest(unittest.TestCase):
    def test_against_stdlib(self):
        """Every day from 1601 to 2400, plus the ends of the stdlib range."""
        epoch = dt.date(1970, 1, 1)
        spans = [(dt.date(1601, 1, 1), 292_000), (dt.date(1, 1, 1), 800), (dt.date(9999, 1, 1), 365)]
        for start, count in spans:
            for n in range(count):
                d = start + dt.timedelta(days=n)
                days = nites.days_from_civil(d.year, d.month, d.day)
                self.assertEqual(days, (d - epoch).days, d)
                self.assertEqual(nites.civil_from_days(days), (d.year, d.month, d.day), d)
                self.assertEqual(nites.iso_weekday(d.year, d.month, d.day), d.isoweekday(), d)
                self.assertEqual(nites.day_of_year(d.year, d.month, d.day), d.timetuple().tm_yday, d)
                iso = d.isocalendar()
                self.assertEqual(nites.iso_week(d.year, d.month, d.day), (iso[0], iso[1]), d)
                self.assertEqual(nites.date_from_iso_week(iso[0], iso[1], iso[2]), (d.year, d.month, d.day), d)

    def test_proleptic_extremes(self):
        """Year 0 is a leap year; negative years round-trip."""
        self.assertTrue(nites.is_leap(0))
        self.assertFalse(nites.is_leap(-1))
        for y in (-401, -5, 0, 10000, 12026):
            for m, d in ((1, 1), (2, 28), (12, 31)):
                self.assertEqual(nites.civil_from_days(nites.days_from_civil(y, m, d)), (y, m, d))

    def test_ordinal(self):
        want = {1: "1st", 2: "2nd", 3: "3rd", 4: "4th", 11: "11th", 12: "12th", 13: "13th",
                21: "21st", 22: "22nd", 23: "23rd", 101: "101st", 111: "111th", 112: "112th"}
        for n, s in want.items():
            self.assertEqual(nites.ordinal(n), s)

    def test_weeks_in_year(self):
        for y in range(1900, 2101):
            self.assertEqual(nites.weeks_in_year(y), dt.date(y, 12, 28).isocalendar()[1], y)


class BehaviourTest(unittest.TestCase):
    def test_error_offset_is_leftmost(self):
        with self.assertRaises(nites.NitesError) as cm:
            nites.compile_layout("md hhh")
        self.assertEqual(cm.exception.code, "E6")

    def test_non_ascii_letters_are_literal(self):
        layout = nites.compile_layout("yyyyİK")  # Turkish capital I with dot, Kelvin sign
        t = nites.make_instant("2026-03-14T17:09:26", "UTC")
        self.assertEqual(layout.format(t), "2026İK")

    def test_strict_and_tolerant_give_same_value_when_both_succeed(self):
        layout = nites.compile_layout("www, dd mmm yyyy")
        a = layout.parse("Sat, 14 Mar 2026")
        b = layout.parse("Sat, 14 Mar 2026", strict=True)
        self.assertEqual(a, b)


if __name__ == "__main__":
    unittest.main()
