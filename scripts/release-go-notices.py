#!/usr/bin/env python3
"""Materialize notices for linked Go modules and bundled Unicode collation data."""
import hashlib
import json
from pathlib import Path, PurePosixPath
import re
import shutil
import subprocess
import sys


PARSER_MODULE = "github.com/glade-sh/apex-parser"
NOTICE_NAME = re.compile(r"^(license|licence|notice|copying|copyright|patents|attrib)([._-].*)?$", re.IGNORECASE)


def command(*args):
    return subprocess.check_output(args, text=True).strip()


def module_cache_path(module, version):
    def escape(value):
        return "".join("!" + char.lower() if char.isupper() else char for char in value)

    return Path(command("go", "env", "GOMODCACHE")) / (escape(module) + "@" + escape(version))


def copy_go_distribution_notices(destination):
    go_root = Path(command("go", "env", "GOROOT"))
    candidates = [go_root / "LICENSE"]
    # Homebrew packages the standard Go tree under libexec and keeps the
    # distribution LICENSE at the formula root.
    if go_root.name == "libexec":
        candidates.append(go_root.parent / "LICENSE")
    for candidate in candidates:
        if candidate.is_file() and not candidate.is_symlink() and candidate.stat().st_size > 0:
            destination.mkdir()
            shutil.copyfile(candidate, destination / "LICENSE")
            break
    else:
        raise SystemExit("Go distribution LICENSE is missing")

    # The standard library imports vendored x/* packages without build-info deps.
    vendor = go_root / "src/vendor"
    notices = ["go/LICENSE"]
    for license_file in sorted(vendor.rglob("LICENSE")):
        relative = license_file.parent.relative_to(vendor)
        names = copy_notices(license_file.parent, destination / "vendor" / relative)
        notices.extend((Path("go/vendor") / relative / name).as_posix() for name in names)
    return notices


def recorded_licenses(source_root, local_windows):
    records = {}
    for line in (source_root / "third_party/licenses/go.tsv").read_text(encoding="utf-8").splitlines():
        if not line or line.startswith("#"):
            continue
        module, version, replacement, license_id, scope = line.split("\t")
        if scope == "Outside release matrix":
            if not local_windows:
                continue
        elif not license_id or license_id == "UNKNOWN":
            continue
        records[module, version, replacement] = license_id
    return records


def sha256_file(path):
    with path.open("rb") as source:
        digest = hashlib.sha256()
        while True:
            chunk = source.read(64 * 1024)
            if not chunk:
                break
            digest.update(chunk)
        return digest.hexdigest()


def linked_modules(binary):
    modules = []
    current = None
    for line in command("go", "version", "-m", str(binary)).splitlines():
        fields = line.split()
        if len(fields) >= 3 and fields[0] == "dep":
            current = {"module": fields[1], "version": fields[2], "replacement": None}
            modules.append(current)
        elif len(fields) >= 2 and fields[0] == "=>" and current is not None:
            current["replacement"] = fields[1:]
    if not modules:
        raise SystemExit("built binary has no linked module metadata")
    return sorted(modules, key=lambda item: (item["module"], item["version"]))


def copy_notices(source, destination, required=()):
    if not source.is_dir():
        raise SystemExit(f"linked module source is missing: {source}")
    names = sorted(path.name for path in source.iterdir() if path.is_file() and not path.is_symlink() and NOTICE_NAME.match(path.name))
    if any(name not in names for name in required):
        raise SystemExit(f"linked module source lacks required notice evidence: {source}")
    if not names:
        raise SystemExit(f"linked module source lacks notice evidence: {source}")
    destination.mkdir(parents=True)
    for name in names:
        if (source / name).stat().st_size == 0:
            raise SystemExit(f"linked module source has empty notice evidence: {source / name}")
        shutil.copyfile(source / name, destination / name)
    return names


def safe_component_path(module, version):
    path = PurePosixPath(module)
    if path.is_absolute() or ".." in path.parts or not module or "/" in version or ".." in version:
        raise SystemExit(f"unsafe module metadata: {module}@{version}")
    return Path("modules") / Path(*path.parts) / ("@" + version)


def replacement_source(replacement, source_root):
    if not replacement:
        return None, None
    target = replacement[0]
    if target.startswith(".") or Path(target).is_absolute():
        candidate = (source_root / target).resolve() if not Path(target).is_absolute() else Path(target).resolve()
        if candidate != source_root and source_root not in candidate.parents:
            raise SystemExit(f"replacement escapes source root: {target}")
        return candidate, {"path": candidate.relative_to(source_root).as_posix()}
    if len(replacement) < 2:
        raise SystemExit(f"replacement lacks version: {' '.join(replacement)}")
    return module_cache_path(target, replacement[1]), {"module": target, "version": replacement[1]}


def main(binary_arg, source_root_arg, output_arg, local=False):
    binary, source_root, output = (Path(value).resolve() for value in (binary_arg, source_root_arg, output_arg))
    if not binary.is_file() or not source_root.is_dir() or output.exists():
        raise SystemExit("binary and source root must exist; notice destination must be new")
    output.mkdir(parents=True)

    go_notice_files = copy_go_distribution_notices(output / "go")
    local_windows = local and command("go", "env", "GOOS") == "windows"
    licenses = recorded_licenses(source_root, local_windows)

    linked = linked_modules(binary)
    if not any(item["module"] == PARSER_MODULE for item in linked):
        raise SystemExit("built binary is missing the required vendored parser module")
    components = []
    for linked in linked:
        module, version, replacement = linked["module"], linked["version"], linked["replacement"]
        relative = safe_component_path(module, version)
        source, replacement_detail = replacement_source(replacement, source_root)
        effective = "-"
        if replacement_detail:
            effective = replacement_detail.get("path")
            if effective:
                effective = "./" + effective
            else:
                effective = replacement_detail["module"] + "@" + replacement_detail["version"]
        license_id = licenses.get((module, version, effective))
        if local_windows and license_id == "UNKNOWN":
            # The Windows-only dependency has no redistributable notice on record.
            continue
        if not license_id:
            raise SystemExit(f"linked module has no recorded release license: {module}@{version} ({effective})")
        if module == PARSER_MODULE:
            files = copy_notices(source or module_cache_path(module, version), output / relative, required=("LICENSE", "NOTICE.md"))
            kind = "vendored" if replacement_detail and "path" in replacement_detail else ("replacement" if replacement_detail else "module-cache")
        else:
            files = copy_notices(source or module_cache_path(module, version), output / relative)
            kind = "replacement" if replacement_detail else "module-cache"
        component = {"module": module, "version": version, "kind": kind, "license": license_id, "noticeFiles": [(relative / name).as_posix() for name in files]}
        if replacement_detail:
            component["replacement"] = replacement_detail
        components.append(component)

    # These data files are embedded by the SOQL runtime, not Go modules.
    # The source manifest makes their presence explicit, and packaging must
    # fail if any required data license or attribution is missing.
    collation_manifest = source_root / "internal/soql/collationdata/manifest.json"
    if collation_manifest.is_file():
        metadata = json.loads(collation_manifest.read_text(encoding="utf-8"))
        relative = Path("data/unicode-collation")
        files = copy_notices(source_root / "third_party/unicode-collation", output / relative,
                             required=("LICENSE", "LICENSE-ICU", "NOTICE.md"))
        components.append({
            "module": "unicode.org/cldr",
            "version": "root-" + metadata["cldrRoot"] + "+tailorings-" + str(metadata["cldrTailorings"][0]),
            "kind": "generated-data",
            "dataManifestSHA256": sha256_file(collation_manifest),
            "noticeFiles": [(relative / name).as_posix() for name in files],
        })

    pdf_assets = source_root / "internal/vm/pdfassets"
    if (pdf_assets / "unicode.woff2").is_file():
        relative = Path("data/pdf-font")
        files = copy_notices(pdf_assets, output / relative, required=("LICENSE-OFL.txt", "NOTICE.md"))
        components.append({
            "module": "github.com/google/fonts/ofl/notosansjp",
            "version": "295d98a7a0c17c68f1341eaeea354e7960ea70d3",
            "kind": "embedded-font",
            "license": "OFL-1.1",
            "noticeFiles": [(relative / name).as_posix() for name in files],
        })

    # internal/stablemath is a modified copy of Go standard library source
    # (BSD-3, Copyright The Go Authors) compiled into the binary. Its license
    # is shipped alongside the Go distribution license and must be present.
    stablemath = source_root / "internal/stablemath"
    if stablemath.is_dir():
        relative = Path("source/go-math")
        files = copy_notices(stablemath, output / relative, required=("LICENSE",))
        components.append({
            "module": "go.dev/src/math",
            "version": "modified-copy",
            "kind": "vendored-source",
            "noticeFiles": [(relative / name).as_posix() for name in files],
        })

    manifest = {
        "schemaVersion": 1,
        "binarySHA256": sha256_file(binary),
        "goLicense": "go/LICENSE",
        "goNoticeFiles": go_notice_files,
        "components": components,
    }
    (output / "NOTICE-MANIFEST.json").write_text(json.dumps(manifest, indent=2, sort_keys=True) + "\n", encoding="utf-8")


if __name__ == "__main__":
    if len(sys.argv) < 4 or sys.argv[4:] not in ([], ["--local"]):
        raise SystemExit("usage: release-go-notices.py <binary> <source-root> <notice-output> [--local]")
    main(*sys.argv[1:4], local=bool(sys.argv[4:]))
