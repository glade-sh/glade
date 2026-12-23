"""Regression tests for the campaign grid's saved Apex outcome comparison."""

import importlib.util
import json
import os
from pathlib import Path
import unittest


spec = importlib.util.spec_from_file_location("oracle_diff", Path(__file__).with_name("oracle-diff.py"))
oracle_diff = importlib.util.module_from_spec(spec)
spec.loader.exec_module(oracle_diff)


def failure(message, exception_type=None, **changes):
    return {
        "exception_type": exception_type,
        "method": "observe",
        "status": "fail",
        "message": message,
        **changes,
    }


_DEFAULT_BINDING = {"manifest": "1" * 64, "shapes": "2" * 64}
_UNTYPED_BINDING = {
    "manifest": "1f5c988fc72aaaebc94388a667549283e308b24e8ed78a6f9efc715a0ff22e2e",
    "shapes": "6d8f429bd762771168fc183238a04ccf8453deb2260ee0dd0e104ef235f8e3c1",
}
_DECIMAL_BINDING = dict(
    _UNTYPED_BINDING, manifest="66eab896267c31ef9750b6530b65cb0ef5116c123ebae21f2cb3b8815c483382",
)
_TYPED_CAPTURE = {
    "binding": {
        "manifest": "d4d72c9523489c06f42436dfd3250e86eab142daccb0960e64778b91e06c2d74",
        "shapes": "c6aa30f9a163a0ff8fad9e52966bc6c42c6a959e4849b4635aff44518ded0ab3",
    },
    "org_shape": "default-c727dd92a4741b98",
}
_HASH_CAPTURE = {
    "binding": {
        "manifest": "e8696981dde1ae1a73e7378fdbababf3f6c8c5462c66ee281f50555354ac9d3a",
        "shapes": "96a733956afaa31f069b4112c24a94b924d174e0571894f64ebec0ef7c94b99f",
    },
    "org_shape": "default-e340bad75d3d39fd",
}
_LEAD_CAPTURE = {
    "binding": {
        "manifest": "8242478c1e9e97b6bd6738d0d418b72fd0489f33eec1d500682bf6bf19069396",
        "shapes": "89f2c54f763475437dcc5076507fd2d57c6136bbc07e6c60a7c62e3c7f683fb5",
    },
    "org_shape": "default-776ab313ef43976d",
}
_PROFILE_BINDING = dict(
    _UNTYPED_BINDING, manifest="68eb2ea62f7c9d80d0be6e896e4028b5a457e5cdb5b07474431f74b3a45fdf92",
)
_ANON_CAPTURE = {
    "binding": {
        "manifest": "d8750839df6255007eebeba5f33070ae9ff367589381f1573efa43c8dda8ec32",
        "shapes": "fa636e989d380ad0dc45fe0d10676a1d59353c21a483061e0345a69f84126a3c",
    },
    "org_shape": "default-2c79022c3cde0133",
}

# Independent witness bindings from complete.jsonl. The test changes only the incident number.
_LIST_INCIDENT_WITNESSES = (
    (15181, "observe", "1f5c988fc72aaaebc94388a667549283e308b24e8ed78a6f9efc715a0ff22e2e", -224041831),
    (15789, "probe", "098003025a00c6c9fd601887e002e1c3c8e3e98da788e99494b509a86f7a9167", -224041831),
    (17917, "observe", "de342de34e6511c5bf43946b2d92c0856907f7bc5f723413f82a551832a7dd18", 1451946182),
    (18031, "probe", "fafecef7391c05b3c8f71f3b5531b21621dd520f030a52281b2f21ca89b123ea", -224041831),
    (20311, "observe", "a1ddbf47ccae892daa56177c3f2e935d7363bb7fd37d5717f2d6a14d244fb0cf", -224041831),
    (21831, "probe", "2c68c7f9bd45b9327b17d714931e1e40bbad36b0509d4a3d24e861d0d8a70438", -224041831),
    (22306, "probe", "4b23c10c7c44a5a6101259e21a7b0f51c4fe389356359cf40e0b8dd0d923576e", -224041831),
    (25308, "observe", "1b092a4a6048dcc9a67e985547b16907ea959a38b4eff92f2e5953674ddba090", -224041831),
    (25726, "observe", "7b94d9c199a6eed3de48fbc22176771fa148e3c10443b3a104c63c11308c6124", -224041831),
    (25764, "probe", "ba25bf0ec0f659f38aff814b505bc2f4167fab754982b9239037d580687f05d9", -224041831),
)


def compare_outcomes(native, glade, *, kind="apex-test", api="68.0", org_shape="default",
                     native_binding=_DEFAULT_BINDING, glade_binding=_DEFAULT_BINDING,
                     record_incompatible=False):
    key = ("saved-apex", api)
    capture = {"kind": kind, "org_shape": org_shape, "status": "observed", "version": api}
    detail, = oracle_diff.compare(
        {key: dict(capture, outcome=native, binding=native_binding)},
        {key: dict(capture, outcome=glade, binding=glade_binding)},
        record_incompatible=record_incompatible,
    )
    return detail["status"]


def compare(native, glade, *, binding=_DEFAULT_BINDING, **options):
    options.setdefault("native_binding", binding)
    options.setdefault("glade_binding", binding)
    return compare_outcomes([native], [glade], **options)


class CaptureBindingTest(unittest.TestCase):
    def test_reject_versions_that_disagree_with_the_key(self):
        key = ("saved-apex", "68.0")
        outcome = [failure("Internal Salesforce Error: 123-456 (-224041831) (-224041831)")]
        capture = {"kind": "apex-test", "org_shape": "default", "status": "observed",
                   "version": "68.0", "binding": _UNTYPED_BINDING, "outcome": outcome}
        wrong = dict(capture, version="69.0")
        for native, local in ((capture, wrong), (wrong, capture), (wrong, wrong), (wrong, None)):
            with self.subTest(native=native["version"], local=local and local["version"]):
                native_rows = {key: native}
                local_rows = {key: local} if local is not None else {}
                detail, = oracle_diff.compare(native_rows, local_rows, record_incompatible=True)
                self.assertEqual(detail["status"], "incompatible-capture")
                with self.assertRaisesRegex(ValueError, "version"):
                    oracle_diff.compare(native_rows, local_rows)

    def test_without_an_api_declaration_keep_outcomes_literal(self):
        key = ("saved-apex", "68.0")
        row = failure("Internal Salesforce Error: 123-456 (-224041831) (-224041831)")
        native = {"kind": "apex-test", "org_shape": "default", "status": "observed",
                  "binding": _UNTYPED_BINDING, "outcome": [row]}
        local = dict(native, version="68.0",
                     outcome=[dict(row, message=row["message"].replace("123-456", "654-321"))])
        detail, = oracle_diff.compare({key: native}, {key: local})
        self.assertEqual(detail["status"], "different")
        detail, = oracle_diff.compare({key: native}, {key: dict(local, outcome=[row])})
        self.assertEqual(detail["status"], "equal")

    def test_reject_incompatible_source_and_scratch_digests_even_for_identical_outcomes(self):
        row = failure(None, status="pass")
        for binding in (
            dict(_DEFAULT_BINDING, manifest="3" * 64),
            dict(_DEFAULT_BINDING, shapes="3" * 64),
            dict(_DEFAULT_BINDING, manifest=""),
            {},
            None,
        ):
            with self.subTest(binding=binding):
                self.assertEqual(compare(row, row, glade_binding=binding, record_incompatible=True),
                                 "incompatible-capture")
                with self.assertRaises(ValueError):
                    compare(row, row, glade_binding=binding)
        self.assertEqual(compare(row, row, native_binding=None, glade_binding=None,
                                 record_incompatible=True), "incompatible-capture")
        self.assertEqual(compare(row, row, native_binding=dict(_DEFAULT_BINDING, runner="native"),
                                 glade_binding=dict(_DEFAULT_BINDING, runner="local")), "equal")


class ReplaySummaryTest(unittest.TestCase):
    def test_report_fractional_versions_and_the_exact_first_difference(self):
        rows = [
            {"probe": "fractional", "kind": "apex-test", "version": version, "status": status}
            for version, status in (("68.10", "different"), ("68.1", "different"),
                                    ("68.2", "missing-native"), ("68.0", "equal"))
        ]
        summary = oracle_diff.report(rows)
        self.assertIn("| fractional | apex-test | 68.1, 68.10 | 68.1 | 68.2 |", summary)
        self.assertEqual(oracle_diff.ranges(["69.0", "68.1", "68.0", "67.0"]),
                         ["67.0–68.0", "68.1", "69.0"])

    def test_count_incompatible_pairs_and_describe_summary_coverage(self):
        captures = {
            ("bad-binding", "68.0"): {
                "kind": "apex-test", "org_shape": "default", "status": "observed",
                "binding": _DEFAULT_BINDING, "outcome": [],
            },
        }
        local = {key: dict(row, binding=dict(_DEFAULT_BINDING, shapes="3" * 64))
                 for key, row in captures.items()}
        summary = oracle_diff.report(oracle_diff.compare(captures, local, record_incompatible=True))
        header, _, counts = [line for line in summary.splitlines() if line.startswith("|")][:3]
        columns = dict(zip(header.split("|")[1:-1], counts.split("|")[1:-1]))
        self.assertEqual({label.strip(): value.strip() for label, value in columns.items()}
                         .get("Incompatible captures"), "1")
        self.assertNotIn("Missing both", header)
        self.assertIn("keys present on either side", summary)

    def test_decimal_and_permission_inventory_evidence_use_distinct_ledger_entries(self):
        grid = Path(__file__).resolve().parents[1]
        report = (grid / "results/saved-outcome-comparison.md").read_text()
        decimal, = [line for line in report.splitlines() if line.startswith("|") and "Decimal" in line]
        self.assertIn("U0354", decimal)
        self.assertNotIn("U0317", decimal)
        ledger = grid.parent / "internal/apextest/testdata/conformance/g3fix_ledger"
        for batch, line_number, cluster in (("082", 2, "U0354"), ("049", 4, "U0317")):
            row = (ledger / f"g3fix-{batch}.tsv").read_text().splitlines()[line_number - 1]
            self.assertEqual(row.split("\t", 1)[0], cluster)
            self.assertIn(f"g3fix-{batch}.tsv#L{line_number}", report)


class SavedApexIncidentTest(unittest.TestCase):
    def test_every_bound_wrapper_preserves_its_native_diagnostic(self):
        for line, method, manifest, code in _LIST_INCIDENT_WITNESSES:
            binding = dict(_UNTYPED_BINDING, manifest=manifest)
            native = failure(f"Internal Salesforce Error: 123-456 ({code}) ({code})", method=method)
            local = dict(native, message=native["message"].replace("123-456", "654-321"))
            other_code = 1451946182 if code < 0 else -224041831
            for api in ("50.0", "67.0", "68.0"):
                with self.subTest(line=line, api=api):
                    self.assertEqual(compare(native, local, binding=binding, api=api), "equal")
                    self.assertEqual(compare(native, dict(local, message=local["message"].replace(
                        f"({code})", f"({other_code})")), binding=binding, api=api), "different")

    def test_decimal_same_positive_cause_in_each_archived_match(self):
        native = failure("Internal Salesforce Error: 123-456 (1451946182) (1451946182)",
                         method="probe", debug=[])
        local = dict(native, message=native["message"].replace("123-456", "654-321"))
        for line, api in ((2, "51.0"), (7, "56.0"), (10, "59.0"), (14, "63.0"), (16, "65.0")):
            with self.subTest(line=line, api=api):
                self.assertEqual(compare(native, local, binding=_DECIMAL_BINDING, api=api), "equal")
                self.assertEqual(compare(native, local, api=api), "different")

    def test_incident_number_in_saved_method_message(self):
        # C lines 15163–15181. Only the incident numbers are synthetic.
        native = failure("Internal Salesforce Error: 123-456 (-224041831) (-224041831)")
        local = failure("Internal Salesforce Error: 654-321 (-224041831) (-224041831)")
        for api in ("50.0", "68.0"):
            self.assertEqual(compare(native, local, binding=_UNTYPED_BINDING, api=api), "equal")

    def test_typed_system_error_incident(self):
        # C line 128953 and g3fix-060 execution values, API 68.0.
        native = failure("Salesforce System Error: 123-456 (1388168446) (1388168446)",
                         "System.UnexpectedException", method="nullSet")
        local = dict(native, message=native["message"].replace("123-456", "654-321"))
        self.assertEqual(compare(native, local, **_TYPED_CAPTURE), "equal")
        self.assertEqual(compare(native, local, **_TYPED_CAPTURE, api="69.0"), "different")
        self.assertEqual(compare(native, local, binding=_TYPED_CAPTURE["binding"]), "different")

    def test_keep_incidents_literal_outside_the_bound_route_and_api(self):
        native = failure("Internal Salesforce Error: 123-456 (-224041831) (-224041831)")
        local = dict(native, message=native["message"].replace("123-456", "654-321"))
        for options in ({"binding": _DEFAULT_BINDING}, {"org_shape": "other"}, {"kind": "apex-anon"},
                        {"api": "49.0"}, {"api": "50.1"}, {"api": "68.1"}, {"api": "69.0"}):
            with self.subTest(options=options):
                self.assertEqual(compare(native, local, **({"binding": _UNTYPED_BINDING} | options)),
                                 "different")
        for changes in ({"method": "probe"}, {"debug": []}, {"debug": ["extra debug"]}):
            self.assertEqual(compare(dict(native, **changes), dict(local, **changes),
                                     binding=_UNTYPED_BINDING), "different")
        self.assertEqual(compare(
            dict(native, message=native["message"].replace("-224041831", "7")),
            dict(local, message=local["message"].replace("-224041831", "7")),
            binding=_UNTYPED_BINDING,
        ), "different")

    def test_incident_controls(self):
        native = failure("Internal Salesforce Error: 123-456 (-7) (-7)")
        for other in (
            failure("Internal Salesforce Error: 654-321 (-8) (-8)"),
            failure("Internal Salesforce Error: 654-321 (-7)"),
            failure("Internal Salesforce Error: 654-321 (-7) (-7) trailing detail"),
            failure("Internal Salesforce Error: <incident> (-7) (-7)"),
            failure(native["message"], "System.UnexpectedException"),
            failure(native["message"], status="pass"),
            failure(native["message"], debug=["2026-01-01 00:00:00"]),
        ):
            with self.subTest(other=other):
                self.assertEqual(compare(native, other), "different")
        self.assertEqual(compare(
            failure("Salesforce System Error: 123-456 (7) (7)", "System.DmlException"),
            failure("Salesforce System Error: 654-321 (7) (7)", "System.DmlException"),
        ), "different")

    def test_incident_with_uncaptured_diagnostic_count_or_unequal_codes(self):
        for suffix in ("(-224041831)", "(-224041831) (-224041831) (-224041831)",
                       "(-224041831) (1451946182)"):
            with self.subTest(suffix=suffix):
                self.assertEqual(compare(
                    failure("Internal Salesforce Error: 123-456 " + suffix),
                    failure("Internal Salesforce Error: 654-321 " + suffix),
                    binding=_UNTYPED_BINDING,
                ), "different")

    def test_keep_decimal_cause_literal_even_when_both_causes_were_captured(self):
        native = failure("Internal Salesforce Error: 123-456 (-224041831) (-224041831)",
                         method="probe", debug=[])
        local = failure("Internal Salesforce Error: 654-321 (1451946182) (1451946182)",
                        method="probe", debug=[])
        for api in ("49.0", "50.0", "63.0", "65.0", "68.0", "69.0"):
            with self.subTest(api=api):
                self.assertEqual(compare(native, local, binding=_DECIMAL_BINDING, api=api), "different")
        same_cause = dict(local, message=local["message"].replace("1451946182", "-224041831"))
        self.assertEqual(compare(native, same_cause, binding=_DECIMAL_BINDING, api="68.0"), "equal")
        self.assertEqual(compare(native, native, binding=_DECIMAL_BINDING, api="69.0"), "equal")
        self.assertEqual(compare(native, same_cause, binding=_DECIMAL_BINDING, api="69.0"), "different")
        self.assertEqual(compare(
            {key: value for key, value in native.items() if key != "debug"},
            {key: value for key, value in same_cause.items() if key != "debug"},
            binding=_DECIMAL_BINDING,
        ), "different")
        self.assertEqual(compare(native, local, native_binding=_DECIMAL_BINDING, glade_binding=None,
                                 record_incompatible=True), "incompatible-capture")
        self.assertEqual(compare(
            native, local, native_binding=_DECIMAL_BINDING,
            glade_binding=dict(_DECIMAL_BINDING, shapes="3" * 64),
            record_incompatible=True,
        ), "incompatible-capture")
        for changed in (
            dict(local, message="Internal Salesforce Error: 654-321 (7) (7)"),
            dict(local, message="Internal Salesforce Error"),
            dict(local, debug=["OBS|[2,3]"]),
        ):
            with self.subTest(changed=changed):
                self.assertEqual(compare(native, changed, binding=_DECIMAL_BINDING), "different")


class SavedApexIdentityHashTest(unittest.TestCase):
    @staticmethod
    def result(first, repeat, other):
        payload = json.dumps({"other": other, "sameAgain": repeat, "sameFirst": first}, separators=(",", ":"))
        return failure("Assertion Failed: C126_RESULT|C126HASH_005|" + payload, "System.AssertException")

    def test_compare_hash_relationships_within_each_execution(self):
        # C line 19418, API 68.0. See also the independent g3fix-060 repetitions.
        native, local = self.result(25, 25, -40), self.result(2, 2, 4)
        self.assertEqual(compare(native, local, **_HASH_CAPTURE), "equal")
        self.assertEqual(compare(native, local, **_HASH_CAPTURE, api="49.0"), "different")
        self.assertEqual(compare(native, local, **_HASH_CAPTURE, api="69.0"), "different")
        self.assertEqual(compare(native, local), "different")

    def test_preserve_invalid_hash_relationships_and_values(self):
        native = self.result(25, 25, -40)
        for local in (
            self.result(2, 3, 4),
            self.result(2, 2, 2),
            self.result(True, True, 2),
            self.result(2**31, 2**31, 4),
            dict(self.result(2, 2, 4), method="otherMethod"),
            dict(self.result(2, 2, 4), debug=["2026-01-01 00:00:00"]),
            dict(self.result(2, 2, 4), message=native["message"][:-1] + ', "other": 4}'),
            dict(native, message=native["message"].replace('":', '": ')),
            dict(native, message=native["message"].replace(
                '{"other":-40,"sameAgain":25,"sameFirst":25}',
                '{"sameFirst":25,"sameAgain":25,"other":-40}',
            )),
        ):
            with self.subTest(local=local):
                self.assertEqual(compare(native, local, **_HASH_CAPTURE), "different")

    def test_archived_hash_message_distinguishes_noncanonical_integer_tokens(self):
        native = self.result(1954226292, 1954226292, 2043444001)  # complete.jsonl:19418
        valid = self.result(1, 1, 0)
        self.assertEqual(compare(native, valid, **_HASH_CAPTURE), "equal")
        for spelling in ("-0", "+0", "00", "0e0", "0.0"):
            with self.subTest(spelling=spelling):
                local = dict(valid, message=valid["message"].replace('"other":0', f'"other":{spelling}'))
                self.assertEqual(compare(native, local, **_HASH_CAPTURE), "different")
        zero_alias = dict(valid, message=valid["message"].replace(
            '{"other":0,"sameAgain":1,"sameFirst":1}', '{"other":1,"sameAgain":-0,"sameFirst":-0}'))
        self.assertEqual(compare(native, zero_alias, **_HASH_CAPTURE), "different")

    @unittest.skipUnless(os.environ.get("GLADE_ORACLE_REPLAY_DIR"), "archived replay inputs unavailable")
    def test_native_thrown_exception_hash_replay(self):
        # The record carries the generated type name, which stays in the evidence store.
        root = Path(os.environ["GLADE_ORACLE_REPLAY_DIR"])
        with (root / "selected-native.jsonl").open() as rows:
            native = {r["version"]: r for r in map(json.loads, rows) if 26449 <= r["line"] <= 26467}
        versions = {f"{api}.0" for api in range(50, 69)}
        self.assertEqual(set(native), versions)
        probe, = {row["probe"] for row in native.values()}
        with (root / "local-68.0.jsonl").open() as rows:
            local = {r["version"]: r for r in map(json.loads, rows) if r["probe"] == probe}
        self.assertEqual(set(local), versions)
        for api, row in native.items():
            with self.subTest(api=api):
                key = (probe, api)
                capture = dict(row, outcome=row["native"], binding=row["native_binding"], status="observed")
                detail, = oracle_diff.compare({key: capture}, {key: local[api]})
                self.assertEqual(detail["status"], "equal")
                for wrong_type in ("System.AssertException", "\ud800"):
                    wrong_native = dict(capture, outcome=[dict(capture["outcome"][0], exception_type=wrong_type)])
                    wrong_local = dict(local[api], outcome=[dict(local[api]["outcome"][0], exception_type=wrong_type)])
                    detail, = oracle_diff.compare({key: wrong_native}, {key: wrong_local})
                    self.assertEqual(detail["status"], "different")


class SavedApexLeadIdTest(unittest.TestCase):
    def test_keep_the_truncated_lead_id_without_the_inserted_record_binding(self):
        # C line 28386 and the g3fix-060 check against the inserted record.
        prefix = ("Assertion Failed: uraCase=10|uraLead=10|updCase=System.DmlException"
                  "|updLead=System.DmlException:Update failed. First exception on row 0 with id ")
        native = failure(prefix + "00Q000000001", "System.AssertException", method="run")
        local = dict(native, message=prefix + "00Q000000002")
        self.assertEqual(compare(native, local, **_LEAD_CAPTURE), "different")
        self.assertEqual(compare(native, native), "equal")
        for message in (
            prefix + "001000000002",
            prefix + "00Q000000002extra",
            prefix.replace("uraCase=10", "uraCase=11") + "00Q000000002",
            prefix.replace("updCase=System.DmlException", "updCase=System.SecurityException") + "00Q000000002",
            prefix.replace("row 0", "row 1") + "00Q000000002",
        ):
            with self.subTest(message=message):
                self.assertEqual(compare(native, dict(local, message=message)), "different")
        self.assertEqual(compare(native, dict(local, method="otherMethod")), "different")


class SavedApexProfileGrantsTest(unittest.TestCase):
    @staticmethod
    def profile(name, read):
        return {"name": name, "account": read, "nameField": read, "ownerCount": 1,
                "grants": [[read, False, False, False, False, False]]}

    @staticmethod
    def result(profiles, matches=("NoRead", "NoAccess"), first="NoRead"):
        payload = json.dumps({"profiles": profiles, "matches": matches, "first": first})
        return failure("Assertion Failed: PROFILE_CAPTURE:" + payload, "System.AssertException", method="capture")

    def test_keep_profile_order_and_json_spelling_literal(self):
        # A marker alone does not distinguish an ordered Profile query.
        no_read, read = self.profile("NoRead", False), self.profile("Read", True)
        native = self.result([no_read, read, read])
        reordered = self.result([read, no_read, read])
        reformatted = dict(native, message=native["message"].replace('": ', '":'))
        reordered_members = self.result([dict(reversed(list(no_read.items()))), read, read])
        for local in (reordered, reformatted, reordered_members):
            with self.subTest(local=local):
                self.assertEqual(compare(native, local), "different")
                self.assertEqual(compare(native, local, binding=_PROFILE_BINDING), "different")
        self.assertEqual(compare(native, native), "equal")

    def test_preserve_grants_match_order_and_limit_selection(self):
        no_read, read = self.profile("NoRead", False), self.profile("Read", True)
        native = self.result([no_read, read, read])
        for local in (
            self.result([no_read, read]),
            self.result([dict(no_read, grants=[[True, False, False, False, False, False]]), read, read]),
            self.result([dict(no_read, ownerCount=2), read, read]),
            self.result([dict(no_read, nameField=0), read, read]),
            self.result([no_read, read, read], matches=("NoAccess", "NoRead")),
            self.result([no_read, read, read], first="NoAccess"),
            dict(self.result([read, no_read, read]), method="otherMethod"),
        ):
            with self.subTest(local=local):
                self.assertEqual(compare(native, local), "different")


class AnonymousAccessTransportTest(unittest.TestCase):
    def test_preserve_the_literal_entity_in_anonymous_observations(self):
        # The native raw log can encode both spellings as the same entity.
        payload = '{"access":[true,true,true,true,true,"All"],"count":1}'
        pipe = ["URAANON|" + payload]
        entity = ["URAANON&#124;" + payload]
        self.assertEqual(compare_outcomes(pipe, entity, kind="apex-anon"), "different")
        self.assertEqual(compare(pipe[0], entity[0], kind="apex-anon", **_ANON_CAPTURE), "different")
        self.assertEqual(compare_outcomes(entity, pipe, kind="apex-anon"), "different")
        self.assertEqual(compare_outcomes(entity, entity, kind="apex-anon"), "equal")
        self.assertEqual(compare_outcomes(pipe, entity), "different")

    def test_preserve_the_anonymous_payload_and_other_lines(self):
        native = ['URAANON|{"access":[false,false,false,false,false,"None"],"count":1}']
        for local in (
            [native[0].replace("URAANON|", "URAANON&#124;").replace("false", "true", 1)],
            [native[0].replace("URAANON|", "URAANON&#124;").replace(":1", ":0")],
            [native[0].replace("URAANON|", "URAANON&#38;#124;")],
            [native[0].replace("URAANON|", "URAANON&#124;"), "2026-01-01 00:00:00"],
        ):
            with self.subTest(local=local):
                self.assertEqual(compare_outcomes(native, local, kind="apex-anon"), "different")
        self.assertEqual(compare_outcomes(
            ['URAANON|{"error":"a|b","count":0}'],
            ['URAANON&#124;{"error":"a&#124;b","count":0}'],
            kind="apex-anon",
        ), "different")


class LiteralPayloadTest(unittest.TestCase):
    def test_clock_and_permission_inventory_payloads_remain_literal(self):
        self.assertEqual(compare(
            failure(None, status="pass", debug=["ROW0=(CD__c=2026-01-01 00:00:00)"]),
            failure(None, status="pass", debug=["ROW0=(CD__c=2026-01-01 00:00:01)"]),
        ), "different")
        self.assertEqual(compare(
            failure("Assertion Failed: ISP_END|YWJj", "System.AssertException", method="capture_matrix"),
            failure("Assertion Failed: ISP_END|ZGVm", "System.AssertException", method="capture_matrix"),
        ), "different")


if __name__ == "__main__":
    unittest.main()
