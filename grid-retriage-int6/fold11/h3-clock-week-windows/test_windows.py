import json
from copy import deepcopy
from datetime import date, datetime, timezone
import unittest

from validate import GRID, inspect, json_lines, native_date_gate, windows


class WeekWindowChecks(unittest.TestCase):
    @classmethod
    def setUpClass(cls):
        cls.native = next(row["native"] for row in json_lines(GRID / "chunks/chunk-07.jsonl")
                          if row["probe"] == "methodfixture-250d65a675291dbd436fd220"
                          and row["version"] == "50.0")

    def change(self, key, value):
        changed = deepcopy(self.native)
        header, body = changed[0]["message"].split("|{", 1)
        fields = json.loads("{" + body)
        fields[key] = value
        changed[0]["message"] = header + "|" + json.dumps(fields)
        return changed

    def test_native_weekday_and_clock_are_independent(self):
        day, _ = inspect(self.native, "weeksUS")
        self.assertEqual(day, date(2026, 11, 24))
        with self.assertRaisesRegex(ValueError, "weekday"):
            inspect(self.change("dow", True), "weeksUS")
        instant = datetime(2026, 11, 25, 7, 59, tzinfo=timezone.utc)
        end = datetime(2026, 11, 25, 8, tzinfo=timezone.utc)
        self.assertEqual(native_date_gate(day, "weeksUS", (instant, end)), "pass")
        self.assertEqual(native_date_gate(day, "weeksUS", (end, end)), "outside_interval")
        self.assertEqual(native_date_gate(day, "weeksGB", (instant, end)), "outside_interval")
        self.assertEqual(native_date_gate(day, "weeksUS", None), "missing")
        with self.assertRaisesRegex(ValueError, "local clock"):
            inspect(self.native, "weeksUS", end)

    def test_week_start_and_seed_clipping(self):
        sunday = date(2024, 3, 31)
        us = windows(sunday, "weeksUS")
        gb = windows(sunday, "weeksGB")
        self.assertEqual(us["THIS_WEEK"], "0..6 n=7")
        self.assertEqual(gb["THIS_WEEK"], "-6..0 n=7")
        self.assertEqual(us["LAST_N_WEEKS:2"], "-14..-1 n=14")
        self.assertEqual(gb["LAST_N_WEEKS:2"], "-20..-7 n=14")
        self.assertEqual(us["THIS_MONTH"], "-21..0 n=22")
        self.assertEqual(windows(date(2024, 2, 10), "weeksGB")["THIS_MONTH"], "-9..19 n=29")
        self.assertEqual(windows(date(2024, 2, 1), "weeksUS")["THIS_MONTH"], "0..21 n=22")
        for window in us:
            with self.subTest(window=window), self.assertRaisesRegex(ValueError, "window"):
                inspect(self.change(window, "1..2 n=3"), "weeksUS")

    def test_method_envelope_locale_and_unlisted_fields(self):
        with self.assertRaisesRegex(ValueError, "test result"):
            inspect(self.native, "weeksGB")
        with self.assertRaisesRegex(ValueError, "fixture user"):
            inspect(self.change("tz", "GMT"), "weeksUS")
        day, residual = inspect(self.native, "weeksUS")
        self.assertNotEqual(inspect(self.change("unexpected", 0), "weeksUS")[1], residual)
        changed = deepcopy(self.native)
        changed[0]["extra"] = "ok"
        self.assertNotEqual(inspect(changed, "weeksUS")[1], residual)
        changed = deepcopy(self.native)
        changed[0]["message"] = changed[0]["message"].replace("|", "&#124;", 2)
        self.assertEqual(inspect(changed, "weeksUS"), (day, residual))


if __name__ == "__main__":
    unittest.main()
