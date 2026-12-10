import json
import subprocess
import tempfile
import unittest
from pathlib import Path
from unittest.mock import patch

import ordered_steps


class OrderedStepsTest(unittest.TestCase):
    def capture(self, root, *, reader_org="scratch", reader_compiles=True,
                deploy_observations="", reader_frame="OBS|count|0"):
        project = root / "project"
        project.mkdir()
        (project / "sfdx-project.json").write_text('{"sourceApiVersion":"${api}"}')
        (root / "write.apex").write_text("commit();")
        (root / "read.apex").write_text("observe('${record}');")
        table = root / "steps.tsv"
        table.write_text("action\tactor\tsource\tobservations\n"
                         f"deploy\towner\tproject\t{deploy_observations}\n"
                         "anonymous\towner\twrite.apex\t\n"
                         "anonymous\treader\tread.apex\tcount\n")
        dest = root / "private"
        dest.mkdir()
        calls = []
        record = "a" * 15

        def sf(args, **kwargs):
            actor = args[args.index("--target-org") + 1]
            if args[1] == "data":
                org = "scratch" if actor == "first" else reader_org
                result = {"records": [{"Id": org}]}
            else:
                self.assertEqual(args[args.index("--api-version") + 1], "50.0")
                calls.append((args[1], actor))
                if args[1] == "project":
                    source = (kwargs["cwd"] / "sfdx-project.json").read_text()
                    self.assertEqual(json.loads(source)["sourceApiVersion"], "50.0")
                    result = {"status": "Succeeded"}
                else:
                    body = Path(args[args.index("--file") + 1]).read_text()
                    if actor == "first":
                        self.assertEqual(body, "commit();")
                        frame = "BIND&#124;record&#124;" + record
                    else:
                        self.assertEqual(body, f"observe('{record}');")
                        frame = reader_frame
                    result = {"compiled": actor == "first" or reader_compiles,
                              "success": True, "logs": "14:03:11.2 (12000)|USER_DEBUG|[1]|DEBUG|" + frame}
            return subprocess.CompletedProcess(args, 0, json.dumps({"status": 0, "result": result}).encode())

        with patch.dict("os.environ", SF_CAPTURE_READER="second"), patch("subprocess.run", side_effect=sf):
            ordered_steps.run(table, dest, "first", "50.0")
        self.assertEqual(calls, [("project", "first"), ("apex", "first"), ("apex", "second")])
        self.assertEqual((dest / "org.tsv").read_text(), "api\tactor\tprobe\tvalue\n50.0\treader\tcount\t0\n")

    def test_order_and_private_bindings(self):
        with tempfile.TemporaryDirectory() as path:
            self.capture(Path(path))

    def test_incomplete_or_cross_org_case_has_no_rows(self):
        for options, error in [({"reader_org": "different"}, "different organizations"),
                               ({"reader_compiles": False}, "step 3 failed")]:
            with self.subTest(error=error), tempfile.TemporaryDirectory() as path:
                root = Path(path)
                with self.assertRaisesRegex(ValueError, error):
                    self.capture(root, **options)
                self.assertFalse((root / "private/org.tsv").exists())
                if "reader_org" in options:
                    self.assertEqual(list((root / "private").iterdir()), [])

    def test_deploy_cannot_declare_observations(self):
        with tempfile.TemporaryDirectory() as path:
            root = Path(path)
            with self.assertRaisesRegex(ValueError, "deploy step 1 cannot declare observations"):
                self.capture(root, deploy_observations="missing")
            self.assertEqual(list((root / "private").iterdir()), [])

    def test_debug_message_cannot_embed_an_observation_frame(self):
        with tempfile.TemporaryDirectory() as path:
            root = Path(path)
            with self.assertRaisesRegex(ValueError, "incomplete observations from step 3"):
                self.capture(root, reader_frame="ordinary message |USER_DEBUG|[2]|DEBUG|OBS|count|0")
            self.assertFalse((root / "private/org.tsv").exists())

    def test_duplicate_declaration_precedes_mutations(self):
        with tempfile.TemporaryDirectory() as path:
            root = Path(path)
            table = root / "steps.tsv"
            table.write_text("action\tactor\tsource\tobservations\n"
                             "deploy\towner\tproject\t\n"
                             "anonymous\towner\tzero.apex\tcount\n"
                             "anonymous\towner\tone.apex\tcount\n")
            with patch("subprocess.run") as sf, self.assertRaisesRegex(ValueError, "duplicate observation"):
                ordered_steps.run(table, root, "first", "50.0")
            sf.assert_not_called()
            self.assertFalse((root / "org.tsv").exists())
