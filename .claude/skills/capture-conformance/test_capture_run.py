import runpy
import subprocess
import sys
import tempfile
import unittest
from pathlib import Path
from stat import S_IMODE
from unittest.mock import patch


TOOLS = Path(__file__).resolve().parent
WRITER = TOOLS.parents[2] / "scripts" / "write-native-run.py"


class PublicCaptureTest(unittest.TestCase):
    def test_capture_exports_only_run_facts(self):
        with tempfile.TemporaryDirectory() as scratch:
            root = Path(scratch)
            fixture = root / "fixture"
            private = root / "private"
            fixture.mkdir()
            private.mkdir()
            case_module = root / "cases.py"
            case_module.write_text("OBSERVED = 'observed'\n")
            case_table = root / "cases.tsv"
            case_table.write_text("id\tapi\n")
            driver = root / "driver.py"
            driver.write_text(
                "from importlib.util import module_from_spec, spec_from_file_location\n"
                "from pathlib import Path\n"
                "import sys\n"
                "_, command, case_module, outdir, target, api = sys.argv\n"
                "assert command == 'org'\n"
                "spec = spec_from_file_location('cases', case_module)\n"
                "cases = module_from_spec(spec)\n"
                "spec.loader.exec_module(cases)\n"
                "(Path(outdir) / 'org.tsv').write_text(cases.OBSERVED + '\\n')\n"
                "(Path(outdir) / 'ORG-RUN.txt').write_text("
                "f'api version: {api} (anonymous Apex)\\ndate: 2000-01-02\\n'"
                "+ f'run start: 2000-01-01T23:59:00Z\\norg alias: {target}\\n')\n"
            )
            wrapper = ["bash", TOOLS / "capture-run.sh", private, driver]
            for invalid in (case_table, root / "missing.py"):
                with self.subTest(case_module=invalid.name):
                    result = subprocess.run(
                        [*wrapper, invalid, "private-test-marker", "67.0"],
                        capture_output=True,
                    )
                    self.assertEqual(result.returncode, 2)
                    self.assertIn(b"Python case module", result.stderr)
                    self.assertEqual(list(private.iterdir()), [])
            subprocess.run(
                [*wrapper, case_module, "private-test-marker", "67.0", "62.0"],
                check=True,
            )
            runs = list(private.glob("*/ORG-RUN.txt"))
            self.assertEqual(len(runs), 2)
            args = [sys.executable, WRITER, fixture]
            for run in runs:
                self.assertEqual(run.with_name("org.tsv").read_text(), "observed\n")
                self.assertIn("private-test-marker", run.read_text())
                public = run.with_name("RUN-FACTS.txt").read_text()
                self.assertNotIn("private-test-marker", public)
                args.extend(["--from-run", run])

            rows = fixture / "org.tsv"
            rows.write_text("reviewed observations\n")
            result = subprocess.run(
                [sys.executable, WRITER, fixture, "--from-run", runs[0].with_name("RUN-FACTS.txt")],
                capture_output=True,
            )
            self.assertEqual(result.returncode, 2)
            self.assertFalse((fixture / "RUN-FACTS.txt").exists())
            subprocess.run(args, check=True)
            facts = fixture / "RUN-FACTS.txt"
            self.assertEqual(set(fixture.iterdir()), {rows, facts})
            self.assertEqual(
                facts.read_text(),
                "Salesforce native run\n\nSource API versions: 62.0, 67.0\n"
                "Captured at: 2000-01-01T23:59:00Z, 2000-01-02\n"
                "Observed outcomes: org.tsv\n",
            )
            previous = facts.read_bytes()
            subprocess.run(args, check=True)
            self.assertEqual(facts.read_bytes(), previous)

            facts.unlink()
            runs[0].write_text("api version: 62.0\ndate: private-test-marker\n")
            result = subprocess.run(args, capture_output=True)
            self.assertNotEqual(result.returncode, 0)
            self.assertNotIn(b"private-test-marker", result.stderr)
            self.assertFalse(facts.exists())

    def test_follow_up_preserves_earlier_facts(self):
        with tempfile.TemporaryDirectory() as scratch:
            fixture = Path(scratch)
            (fixture / "org.tsv").touch()
            args = [sys.executable, WRITER, fixture, "--api", "62.0"]
            follow_up = [*args, "--append-to-prose", "--captured-at"]
            facts = fixture / "RUN-FACTS.txt"
            prior_notes = b"# Handwritten replay notes\nOriginal capture details.\n"
            facts.write_bytes(prior_notes)
            result = subprocess.run([*args, "--captured-at", "2026-11-30"], capture_output=True)
            self.assertEqual(result.returncode, 2)
            self.assertIn(b"--append-to-prose", result.stderr)
            self.assertEqual(facts.read_bytes(), prior_notes)
            subprocess.run([*follow_up, "2026-11-30"], check=True)
            self.assertTrue(facts.read_bytes().startswith(prior_notes))
            with facts.open("a") as notes:
                notes.write("Replay notes for the first run.\n")
            previous = facts.read_bytes()

            subprocess.run([*follow_up, "2026-12-01"], check=True)
            updated = facts.read_bytes()
            self.assertTrue(updated.startswith(previous))
            self.assertIn(b"Captured at: 2026-12-01", updated[len(previous):])
            subprocess.run([*follow_up, "2026-12-01"], check=True)
            self.assertEqual(facts.read_bytes(), updated)

    def test_structured_facts_are_preserved(self):
        event = TOOLS.parents[2] / (
            "internal/apextest/testdata/conformance/event_relationship_null/native/api62/anonymous"
        )
        with tempfile.TemporaryDirectory() as scratch:
            fixture = Path(scratch)
            (fixture / "org.tsv").write_bytes((event / "org.tsv").read_bytes())
            facts = fixture / "RUN-FACTS.txt"
            args = [sys.executable, WRITER, fixture, "--api", "62.0", "--captured-at", "2026-12-01"]
            formats = {
                b"key=value": (event / facts.name).read_bytes(),
                b"JSON": b'{"api":"62.0","route":"istest","rows":14}\n',
            }
            for label, original in formats.items():
                with self.subTest(format=label):
                    facts.write_bytes(original)
                    for command in (args, [*args, "--append-to-prose"]):
                        result = subprocess.run(command, capture_output=True)
                        self.assertEqual(result.returncode, 2)
                        self.assertIn(label, result.stderr)
                        self.assertEqual(facts.read_bytes(), original)

    def test_follow_up_preserves_file_permissions(self):
        with tempfile.TemporaryDirectory() as scratch:
            fixture = Path(scratch)
            (fixture / "org.tsv").touch()
            args = [sys.executable, WRITER, fixture, "--api", "62.0", "--captured-at"]
            facts = fixture / "RUN-FACTS.txt"
            subprocess.run([*args, "2026-11-30"], check=True)
            self.assertEqual(S_IMODE(facts.stat().st_mode), 0o600)
            facts.chmod(0o644)

            subprocess.run([*args, "2026-12-01"], check=True)
            self.assertIn("Captured at: 2026-12-01", facts.read_text())
            self.assertEqual(S_IMODE(facts.stat().st_mode), 0o644)

    def test_failed_write_allows_retry(self):
        write_summary = runpy.run_path(str(WRITER))["write_summary"]
        with tempfile.TemporaryDirectory() as scratch:
            fixture = Path(scratch)
            facts = fixture / "RUN-FACTS.txt"
            initial = b"Salesforce native run\n\nOriginal capture.\n"
            follow_up = b"Salesforce native run\n\nFollow-up capture.\n"
            with patch.object(Path, "replace", side_effect=OSError):
                with self.assertRaises(OSError):
                    write_summary(facts, initial)
                self.assertEqual(list(fixture.iterdir()), [])

                facts.write_bytes(initial)
                with self.assertRaises(OSError):
                    write_summary(facts, follow_up)
                self.assertEqual(facts.read_bytes(), initial)
                self.assertEqual(list(fixture.iterdir()), [facts])

            write_summary(facts, follow_up)
            self.assertEqual(facts.read_bytes(), initial + b"\n" + follow_up)
            facts.write_bytes(b"")
            write_summary(facts, initial)
            self.assertEqual(facts.read_bytes(), initial)

    def test_timestamp_offset_bounds(self):
        with tempfile.TemporaryDirectory() as scratch:
            fixture = Path(scratch)
            (fixture / "org.tsv").touch()
            args = [sys.executable, WRITER, fixture]
            facts = fixture / "RUN-FACTS.txt"
            run = fixture / "private-summary.txt"
            for offset in ("+00:99", "-00:60", "+24:00"):
                with self.subTest(offset=offset):
                    timestamp = "2026-11-30T12:30:00" + offset
                    explicit = [*args, "--api", "62.0", "--captured-at", timestamp]
                    self.assertNotEqual(subprocess.run(explicit, capture_output=True).returncode, 0)
                    run.write_text(f"api version: 62.0\nrun start: {timestamp}\n")
                    from_run = [*args, "--from-run", run]
                    self.assertNotEqual(subprocess.run(from_run, capture_output=True).returncode, 0)
                    self.assertFalse(facts.exists())

            subprocess.run(
                [*args, "--api", "62.0", "--captured-at", "2026-11-30T12:30:00+01:59"],
                check=True,
            )
            self.assertIn("Captured at: 2026-11-30T10:31:00Z", facts.read_text())


if __name__ == "__main__":
    unittest.main()
