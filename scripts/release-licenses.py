#!/usr/bin/env python3
"""Generate or check the release license inventory from pinned dependency inputs."""

from argparse import ArgumentParser
from hashlib import sha256
import json
from pathlib import Path
import re
import subprocess


ROOT = Path(__file__).resolve().parents[1]
LICENSES = ROOT / "third_party/licenses"
OUT = ROOT / "THIRD_PARTY_NOTICES.md"
PLAYGROUND = ROOT / "internal/playground/web"
LWC = ROOT / "third_party/lwc"
VSCODE = ROOT / "contrib/vscode-glade"
SLDS = ROOT / "lwcruntime/src/slds"


def fail(message):
    raise SystemExit(f"release licenses: {message}")


def load(path):
    return json.loads(path.read_text(encoding="utf-8"))


def digest(path):
    return sha256(path.read_bytes()).hexdigest()


def license_name(value, component):
    if not isinstance(value, str) or not value.strip() or re.search(
        r"\b(?:unknown|unlicensed|noassertion)\b|^SEE LICENSE IN", value, re.I
    ):
        fail(f"no recorded license for {component}")
    return value


def go_module(path):
    return json.loads(subprocess.check_output(["go", "mod", "edit", "-json", str(path)], cwd=ROOT))


def go_rows():
    main = go_module(ROOT / "go.mod")
    nested = go_module(ROOT / "third_party/glade-apex-parser/go.mod")
    required = {
        (entry["Path"], entry["Version"])
        for mod in (main, nested)
        for entry in mod["Require"]
    }
    replacements = {
        (entry["Old"]["Path"], entry["Old"].get("Version")): "@".join(
            entry["New"][field] for field in ("Path", "Version") if entry["New"].get(field)
        )
        for entry in main["Replace"]
    }
    records = {}
    for line in (LICENSES / "go.tsv").read_text(encoding="utf-8").splitlines():
        if not line or line.startswith("#"):
            continue
        module, version, replacement, license_id, scope = line.split("\t")
        key = (module, version)
        if key in records:
            fail(f"duplicate Go license for {module}@{version}")
        effective = replacements.get(key, replacements.get((module, None), "-"))
        if replacement != effective:
            fail(f"review replacement license for {module}@{version} ({effective})")
        # This lock entry was already unresolved and is absent on all release targets.
        if (module, version, scope, license_id) != (
            "github.com/mattn/go-localereader", "v0.0.1", "Outside release matrix", "UNKNOWN"
        ):
            license_name(license_id, f"{module}@{version}")
        records[key] = (module, version, replacement, license_id, scope)
    missing = required - records.keys()
    stale = records.keys() - required
    if missing:
        fail("no recorded Go license for " + ", ".join("@".join(key) for key in sorted(missing)))
    if stale:
        fail("stale Go license records for " + ", ".join("@".join(key) for key in sorted(stale)))
    return sorted(records.values())


def npm_rows(root, bundle=False):
    lock_path = root / "package-lock.json"
    lock = load(lock_path)["packages"]
    paths = set(lock) - {""}
    if bundle:
        evidence_path = root / "bundle-license-inventory.json"
        evidence = load(evidence_path)
        if evidence["lockSHA256"] != digest(lock_path):
            fail(f"refresh bundle license inventory for {root.relative_to(ROOT)}")
        paths = set(evidence["packages"])
        if not paths or not paths <= lock.keys() - {""}:
            fail(f"bundle paths do not match {lock_path.relative_to(ROOT)}")
        if root == PLAYGROUND:
            static = PLAYGROUND.parent / "static"
            assets = {file.relative_to(static).as_posix(): digest(file)
                      for file in static.rglob("*") if file.is_file()}
            if assets != evidence["assets"]:
                fail("playground bundle license inventory is stale")
    rows = set()
    for path in sorted(paths):
        entry = lock[path]
        name = entry.get("name", path.rsplit("node_modules/", 1)[-1])
        version = entry["version"]
        rows.add((name, version, license_name(entry.get("license"), f"{name}@{version}")))
    return sorted(rows)


def slds_rows():
    lock = load(ROOT / "lwcruntime/package-lock.json")["packages"]
    rows = []
    for package in sorted(SLDS.glob("*/package.json")):
        installed = load(package)
        name, version = installed["name"], installed["version"]
        pinned = lock.get(f"node_modules/{name}", {})
        if (pinned.get("version"), pinned.get("license")) != (version, installed.get("license")):
            fail(f"vendored SLDS metadata differs from the lock for {name}@{version}")
        license_id = installed.get("license")
        if license_id == "SEE LICENSE IN LICENSE.txt" and (package.parent / "LICENSE.txt").is_file():
            license_id = "Salesforce Terms of Use (see LICENSE.txt)"
        elif name == "@salesforce-ux/design-system":
            license_id = license_name(license_id, name) + " AND CC-BY-ND-4.0 (icons and images)"
        rows.append((name, version, license_name(license_id, name)))
    if not rows:
        fail("vendored SLDS package metadata is missing")
    return rows


def table(title, columns, rows):
    return "\n".join([
        f"## {title}", "",
        "| " + " | ".join(columns) + " |",
        "| " + " | ".join("---" for _ in columns) + " |",
        *("| " + " | ".join(row) + " |" for row in rows), "",
    ])


def playground_texts(rows):
    notices = [(LICENSES / "playground.txt").read_text(encoding="utf-8").rstrip()]
    for name, version, license_id in rows:
        if name != "react-remove-scroll-bar":
            continue
        package = f"{name}@{version}"
        if (version, license_id) != ("2.3.8", "MIT"):
            fail(f"review upstream playground notice for {package} ({license_id})")
        path = LICENSES / "react-remove-scroll-bar-2.3.8.txt"
        try:
            notice = path.read_bytes()
        except FileNotFoundError:
            fail(f"missing playground notice for {package}")
        if sha256(notice).hexdigest() != "a79aae0c0f21990d9d963bb3c5a79cdcea9a46f8523ba55c58d7fe776b6ebc84":
            fail(f"invalid playground notice for {package}; expected the full upstream MIT text")
        notices.append(f"{package}\n\n{notice.decode('utf-8').rstrip()}")
    return "\n\n".join(notices)


def render():
    npm = ("Package", "Version", "License")
    playground = npm_rows(PLAYGROUND, bundle=True)
    return "\n\n".join([
        "# Third-party release notices\n\n"
        "<!-- Generated by scripts/release-licenses.py from pinned manifests and reviewed evidence. -->",
        (LICENSES / "overview.md").read_text(encoding="utf-8").strip(),
        table("Go modules", ("Module", "Version", "Replacement", "License", "Release scope"), go_rows()),
        table("LWC toolchain packages", npm, npm_rows(LWC)),
        table("VS Code extension bundle", npm, npm_rows(VSCODE, bundle=True)),
        table("Embedded playground assets", npm, playground),
        table("Vendored Salesforce Lightning Design System", npm, slds_rows()),
        "## Playground license texts",
        playground_texts(playground),
    ]).rstrip() + "\n"


def main():
    parser = ArgumentParser(description=__doc__)
    parser.add_argument("--write", action="store_true", help="regenerate the checked-in inventory")
    args = parser.parse_args()
    result = render()
    if args.write:
        OUT.write_text(result, encoding="utf-8")
    elif OUT.read_text(encoding="utf-8") != result:
        fail("THIRD_PARTY_NOTICES.md is stale; review changes and run scripts/release-licenses.py --write")
    else:
        print("Third-party release license inventory is current")


if __name__ == "__main__":
    main()
