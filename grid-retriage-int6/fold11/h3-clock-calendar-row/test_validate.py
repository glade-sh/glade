"""Focused tests for the CALENDAR_ROW clock gates and exact leaf comparison."""
from datetime import datetime, timedelta, timezone
import json
import unittest

from validate import CASES, GRID, HERE, inspect, json_lines, tsv
from native_clock import load_intervals


class CalendarRowTests(unittest.TestCase):
    instant = datetime(2026, 1, 2, 1, tzinfo=timezone.utc)

    def observation(self):
        values = ["unchanged"] * 20
        values[0:2] = ["2026-01-02 01:00:00", "America/New_York"]
        values[11:13] = ["2026-01-01", "2026-01-01"]
        return values

    def checked(self, values, bounds=None, **extra):
        record = dict(method="german", exception_type="System.AssertException", status="fail",
                      message="Assertion Failed: CALENDAR_ROW&#124;" + json.dumps(values), **extra)
        return inspect([record], "german", "America/New_York", bounds)

    def test_subsecond_execution_at_local_date_boundary(self):
        start = self.instant + timedelta(milliseconds=840)
        self.checked(self.observation(), (start, start + timedelta(milliseconds=100)))
        end = self.instant - timedelta(milliseconds=1)
        with self.assertRaisesRegex(ValueError, "outside independent clock"):
            self.checked(self.observation(), (end, end))
        with self.assertRaisesRegex(ValueError, "reversed"):
            self.checked(self.observation(), (start + timedelta(milliseconds=1), start))

    def test_native_witness_requires_fixture_binding_and_second_precision(self):
        path = HERE / "native-clock.tsv"
        witness = tsv(path)[0]
        probe, version = witness["probe"], witness["version"]
        chunk = CASES[probe][0]
        capture = next(r for r in json_lines(GRID / "chunks" / f"chunk-{chunk}.jsonl")
                       if (r["probe"], r["version"]) == (probe, version))
        captures = {(probe, version): capture}
        bindings = {probe: (witness["manifest"], witness["shapes"])}
        with self.assertRaisesRegex(ValueError, "wrong clock precision"):
            load_intervals(path, captures, bindings, mode="single-civil-date")
        bindings[probe] = (witness["manifest"], "different scratch shape")
        with self.assertRaisesRegex(ValueError, "fixture binding mismatch"):
            load_intervals(path, captures, bindings, mode="serial-version")

    def test_shape_running_user_and_both_dates(self):
        for index, value in ((0, "2026-1-02 01:00:00"), (1, "GMT"),
                             (11, "2026-01-02"), (12, "2026-01-02"), (15, 1)):
            with self.subTest(index=index):
                row = self.observation()
                row[index] = value
                with self.assertRaises(ValueError):
                    self.checked(row)
        with self.assertRaisesRegex(ValueError, "20-element"):
            self.checked(self.observation()[:-1])

    def test_preserves_every_nonclock_leaf(self):
        reference = self.checked(self.observation())
        for index in (*range(2, 11), *range(13, 20)):
            with self.subTest(index=index):
                row = self.observation()
                row[index] = "changed"
                self.assertNotEqual(self.checked(row), reference)
        self.assertNotEqual(self.checked(self.observation(), log=["extra"]), reference)
        self.assertNotEqual(self.checked(self.observation(), extra=True),
                            self.checked(self.observation(), extra=1))


if __name__ == "__main__":
    unittest.main()
