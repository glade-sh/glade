import json
from pathlib import Path
import tempfile
import unittest
from xml.etree import ElementTree

from deploy_capture import prepare_project, test_selector


class DeployCaptureTest(unittest.TestCase):
    def test_component_versions_and_namespace(self):
        with tempfile.TemporaryDirectory() as tmp:
            root = Path(tmp)
            package = root / "force-app"
            package.mkdir()
            for source, api in [("Helper.cls", "50.0"), ("Probe.trigger", "58.0"),
                                ("Observer.cls", None)]:
                path = package / source
                path.touch()
                if api:
                    Path(str(path) + "-meta.xml").write_text(
                        f"<metadata><apiVersion>{api}</apiVersion></metadata>")
            prepare_project(root, "68.0", "sample")
            config = json.loads((root / "sfdx-project.json").read_text())
            self.assertEqual(config["namespace"], "sample")
            self.assertEqual(config["sourceApiVersion"], "68.0")
            versions = {path.name: ElementTree.parse(path).findtext("{*}apiVersion")
                        for path in package.glob("*-meta.xml")}
            self.assertEqual(versions, {"Helper.cls-meta.xml": "50.0",
                                        "Probe.trigger-meta.xml": "58.0",
                                        "Observer.cls-meta.xml": "68.0"})
            self.assertEqual(test_selector("Observer", "sample"), "sample.Observer")
            self.assertEqual(test_selector("Observer", ""), "Observer")
