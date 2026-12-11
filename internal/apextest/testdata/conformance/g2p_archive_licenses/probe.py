"""Exercise the release CLI using synthetic archive pairs. Run from the checkout root."""

import hashlib
import io
import json
import subprocess
import sys
import tempfile
from pathlib import Path
from zipfile import ZipFile

LWC = "share/glade/third_party/lwc/"
VSIX = "share/glade/editor/vscode-glade.vsix"
SLDS = "share/glade/lwcruntime/src/slds/design-system/package.json"
VERSION = "1.0.0"


def zipped(members):
    out = io.BytesIO()
    with ZipFile(out, "w") as archive:
        for path, content in members.items():
            archive.writestr(path, content)
    return out.getvalue()


def vsix(name, declarations):
    bundle = b"void 0;\n"
    packages, notices, inputs = [], [], {}
    for path, declaration in declarations.items():
        notice = path + "/LICENSE"
        packages.append(dict(name=name, version=VERSION, license=declaration, packagePath=path, noticeFiles=[notice]))
        notices.append(f"{name}@{VERSION}\n--- {notice} ---")
        inputs[path + "/index.js"] = {"bytesInOutput": 1}
    meta = {"outputs": {"out/extension.js": {"inputs": inputs}}}
    evidence = {"bundle": {"path": "out/extension.js", "sha256": hashlib.sha256(bundle).hexdigest()}, "packages": packages}
    return zipped({"extension/LICENSE.txt": "License", "extension/NOTICE": "Notice",
                   "extension/out/extension.js": bundle, "extension/out/extension.meta.json": json.dumps(meta),
                   "extension/out/bundled-dependencies.json": json.dumps(evidence),
                   "extension/out/THIRD_PARTY_NOTICES.txt": "\n".join(notices)})


def manifest(name, license_name):
    return json.dumps({"name": name, "version": VERSION, "license": license_name})


def run_case(script, root, row, first, second):
    name = "@salesforce-ux/design-system" if row == 1596 else "example"
    direct = "node_modules/" + name
    nested = "node_modules/parent/" + direct
    members = {"LICENSE": "License", "NOTICE": "Notice", LWC + "package.json": "{}"}
    if row != 1594:
        members[LWC + "package.json"] = json.dumps({"dependencies": {name: VERSION}})
        members[LWC + direct + "/package.json"] = manifest(name, first)
    if row == 1593:
        members[LWC + nested + "/package.json"] = manifest(name, second)
    if row == 1594:
        members[VSIX] = vsix(name, {direct: first, nested: second})
    if row == 1595:
        members[VSIX] = vsix(name, {direct: second})
    args = [sys.executable, str(script), "sbom", "bundle.zip", "sbom.json"]
    if row == 1596:
        members[SLDS] = manifest(name, second)
        lock = json.dumps({"packages": {"": {}, direct: {"version": VERSION}}})
        members[LWC + "package-lock.json"] = lock
        members["THIRD_PARTY_NOTICES/NOTICE-MANIFEST.json"] = '{"components":[]}'
        for path, content in {"third_party/lwc/package-lock.json": lock,
                              "lwcruntime/package-lock.json": lock,
                              "internal/playground/web/package-lock.json": '{"packages":{"":{}}}'}.items():
            target = root / path
            target.parent.mkdir(parents=True, exist_ok=True)
            target.write_text(content)
        args.extend(["--source-root", "."])
    (root / "bundle.zip").write_bytes(zipped(members))
    sbom = root / "sbom.json"
    seed = '{"bomFormat":"CycloneDX","specVersion":"1.6","version":1,"components":[]}'
    sbom.write_text(seed)
    result = subprocess.run(args, cwd=root, capture_output=True, text=True)
    output = (result.stdout + result.stderr).strip()
    if first == second:
        assert result.returncode == 0, output
        components = json.loads(sbom.read_text())["components"]
        assert len(components) == 1 and components[0]["name"] == name
        assert components[0]["licenses"] == [{"license": {"name": first}}]
    else:
        assert result.returncode == 1 and "conflicting archive license evidence" in output, output
        vsix_manifest = VSIX + "!/extension/out/bundled-dependencies.json"
        lwc_manifest = LWC + direct + "/package.json"
        sources = {
            1593: (lwc_manifest, LWC + nested + "/package.json"),
            1594: (f"{vsix_manifest} ({direct})", f"{vsix_manifest} ({nested})"),
            1595: (lwc_manifest, f"{vsix_manifest} ({direct})"),
            1596: (lwc_manifest, SLDS),
        }
        assert output.endswith(" and ".join(sources[row])), output
        assert sbom.read_text() == seed
    return f"{row}\t{first}\t{second}\t{result.returncode}\t{output}"


if __name__ == "__main__":
    script = Path("scripts/release-bundle.py").resolve(strict=True)
    print("Salesforce status for rows 1593 to 1596: NOT-CAPTURABLE.")
    print("These probes exercise Glade's local release CLI. A Salesforce org has no route for producing its SBOM diagnostics.")
    print("Replay in the checkout root: python3 internal/apextest/testdata/conformance/g2p_archive_licenses/probe.py")
    print("Child command: python3 scripts/release-bundle.py sbom bundle.zip sbom.json")
    print("Row 1596 adds --source-root . and reads matching packaged and source lockfiles.")
    print("Each pair uses one name and version. Rows 1593 to 1596 pair LWC/LWC, VSIX/VSIX, LWC/VSIX, and LWC/SLDS.")
    print("The VSIX/VSIX inputs are node_modules/example and node_modules/parent/node_modules/example.")
    print("Accept controls verify one merged component and its declaration. Reject controls verify both source locations and the unchanged input SBOM.")
    print("ledger_row\tfirst_declaration\tsecond_declaration\texit\tCLI_output")
    for row in range(1593, 1597):
        first = "MIT OR Apache-2.0" if row == 1593 else "MIT"
        different = "Apache-2.0 OR MIT" if row == 1593 else "BSD-3-Clause"
        for second in (first, different):
            with tempfile.TemporaryDirectory() as tmp:
                print(run_case(script, Path(tmp), row, first, second))
