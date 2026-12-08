from contextlib import redirect_stdout
import csv
from datetime import date, datetime, timezone
from io import StringIO
import json
import unittest
from unittest.mock import patch

import validate

from validate import GRID, PROBES, check_native, json_lines, projection


class Q11ProjectionTests(unittest.TestCase):
    @classmethod
    def setUpClass(cls):
        cls.probe = "methodfixture-74d7fa5a0ee6d4a465673ac5"
        cls.row = next(r for r in json_lines(GRID / "chunks/chunk-07.jsonl")
                       if (r["probe"], r["version"]) == (cls.probe, "50.0"))
        cls.fixed = (date(2026, 5, 13), date(2026, 5, 13))

    def changed(self, edit):
        record = dict(self.row["glade_before"][0])
        header, body = record["message"].split("{", 1)
        payload = json.loads("{" + body)
        edit(payload)
        record["message"] = header + json.dumps(payload)
        return [record]

    def test_utc_clock_and_sunday(self):
        with self.assertRaisesRegex(ValueError, "clock bounds"):
            projection(self.row["native"], self.probe, self.fixed)
        self.assertEqual(check_native(self.row["native"], self.probe, self.fixed), (None, "outside-interval"))
        diagnostic, native_clock = check_native(self.row["native"], self.probe, None)
        self.assertIsNotNone(diagnostic)
        self.assertEqual(native_clock, "unwitnessed")
        with self.assertRaisesRegex(ValueError, "Sunday"):
            projection(self.changed(lambda v: v.update(sunday="2026-05-09")), self.probe, self.fixed)

    def test_anchor_offsets_compare_across_weeks(self):
        # Synthetic clock bounds exercise the comparator only.
        november = date(2026, 11, 25)
        native = projection(self.row["native"], self.probe, (november, november))
        local = projection(self.row["glade_before"], self.probe, self.fixed)
        self.assertEqual(native, local)
        changed_day = self.changed(lambda v: v.update(today="2026-05-14"))
        thursday = date(2026, 5, 14)
        self.assertNotEqual(native, projection(changed_day, self.probe, (thursday, thursday)))

    def test_fixed_disposition_requires_both_replays_to_match(self):
        pair = (self.probe, "50.0")
        witness = datetime(2026, 11, 25, 12, tzinfo=timezone.utc)

        def replay_with_baseline_mismatch(path):
            for row in json_lines(path):
                if path.name == "baseline.jsonl" and (row["probe"], row["version"]) == pair:
                    row["outcome"] = self.changed(lambda v: v.update(today="2026-05-14"))
                yield row

        for rows, baseline, disposition in ((json_lines, "match", "fixed"),
                                            (replay_with_baseline_mismatch, "outside-fixed-clock", "open")):
            with self.subTest(baseline=baseline), patch.object(validate, "json_lines", rows), \
                    patch.object(validate, "load_intervals", return_value={pair: (witness, witness)}), \
                    redirect_stdout(StringIO()) as report:
                validate.main()
                row = next(row for row in csv.DictReader(StringIO(report.getvalue()), delimiter="\t")
                           if (row["probe"], row["version"]) == pair)
                self.assertEqual((row["baseline_projection"], row["candidate_projection"],
                                  row["native_clock"], row["disposition"]),
                                 (baseline, "match", "validated", disposition))

    def test_capture_delimiter_only(self):
        changed = self.changed(lambda v: v["rows"][0].update(LastName="A&#124;B"))
        escaped = [dict(changed[0], message=changed[0]["message"].replace("|", "&#124;", 2))]
        self.assertEqual(projection(changed, self.probe, self.fixed), projection(escaped, self.probe, self.fixed))
        literal = self.changed(lambda v: v["rows"][0].update(LastName="A|B"))
        self.assertNotEqual(projection(changed, self.probe, self.fixed), projection(literal, self.probe, self.fixed))

    def test_duplicate_fields_are_invalid(self):
        record = dict(self.row["glade_before"][0])
        record["message"] = record["message"].replace('"LastName":', '"LastName":"extra","LastName":', 1)
        with self.assertRaisesRegex(ValueError, "duplicate Q11 JSON field"):
            projection([record], self.probe, self.fixed)

    def test_contact_identity(self):
        original = projection(self.row["glade_before"], self.probe, self.fixed)
        short = self.changed(lambda v: v["rows"][0].update(Id=v["rows"][0]["Id"][:15]))
        self.assertEqual(projection(short, self.probe, self.fixed), original)
        repeated = self.changed(lambda v: v["rows"][1].update(Id=v["rows"][0]["Id"]))
        repeated_projection = projection(repeated, self.probe, self.fixed)
        self.assertNotEqual(repeated_projection, original)
        mixed = self.changed(lambda v: v["rows"][1].update(Id=v["rows"][0]["Id"][:15]))
        self.assertEqual(projection(mixed, self.probe, self.fixed), repeated_projection)
        for value in ("001000000000002AAA", "003000000000002AAB"):
            with self.subTest(value=value), self.assertRaises(ValueError):
                projection(self.changed(lambda v: v["rows"][0].update(Id=value)), self.probe, self.fixed)

    def test_preserves_order_offsets_and_other_leaves(self):
        original = projection(self.row["glade_before"], self.probe, self.fixed)
        rows = json.loads(original)[0]["message"][1]["rows"]
        self.assertEqual([row["LastName"] for row in rows], ["Monday", "Sunday"])
        reversed_input = self.changed(lambda v: v["rows"].reverse())
        reversed_projection = projection(reversed_input, self.probe, self.fixed)
        self.assertNotEqual(reversed_projection, original)
        rows = json.loads(reversed_projection)[0]["message"][1]["rows"]
        self.assertEqual([row["LastName"] for row in rows], ["Sunday", "Monday"])
        for change in (lambda v: v["rows"][0].update(Birthdate="2026-05-12"),
                       lambda v: v["rows"][0].update(LastName="Changed"),
                       lambda v: v.update(tz="UTC"),
                       lambda v: v.update(extra=True)):
            self.assertNotEqual(projection(self.changed(change), self.probe, self.fixed), original)
        extra_log = [dict(self.row["glade_before"][0], logs=["preserve me"])]
        self.assertNotEqual(projection(extra_log, self.probe, self.fixed), original)

    def test_rejects_another_saved_method(self):
        other = next(p for p in PROBES if p != self.probe)
        with self.assertRaisesRegex(ValueError, "method"):
            projection(self.row["glade_before"], other, self.fixed)


if __name__ == "__main__":
    unittest.main()
