#!/usr/bin/env python3
"""Create deterministic release bundles and CycloneDX inventories."""
import argparse
import base64
from contextlib import contextmanager
import gzip
import hashlib
import io
import json
import re
from pathlib import Path, PurePosixPath
import stat
import subprocess
import sys
import tarfile
from urllib.parse import quote, unquote
import zipfile


GO_NOTICE_MANIFEST = "THIRD_PARTY_NOTICES/NOTICE-MANIFEST.json"
LWC_ROOT = "share/glade/third_party/lwc/"
LWC_LOCK = "third_party/lwc/package-lock.json"
VSIX_PATH = "share/glade/editor/vscode-glade.vsix"
VSIX_LOCK = "contrib/vscode-glade/package-lock.json"
PLAYGROUND_LOCK = "internal/playground/web/package-lock.json"
SLDS_LOCK = "lwcruntime/package-lock.json"
SLDS_ROOT = "share/glade/lwcruntime/src/slds/"
SLDS_PACKAGES = {
    SLDS_ROOT + "design-system/package.json": "@salesforce-ux/design-system",
    SLDS_ROOT + "design-system-2/package.json": "@salesforce-ux/design-system-2",
}
LICENSE_FILE_REFERENCE = re.compile(r"SEE LICENSE IN\s+(.+)", re.I)


def digest(stream):
    result = hashlib.sha256()
    for chunk in iter(lambda: stream.read(1024 * 1024), b""):
        result.update(chunk)
    return result.digest()


def npm_license(name, version, declaration, manifest_path, read_member):
    declaration = declaration.strip() if isinstance(declaration, str) else ""
    reference = LICENSE_FILE_REFERENCE.fullmatch(declaration)
    if reference and read_member:
        filename = reference[1]
        path = PurePosixPath(filename)
        if not path.parts or path.is_absolute() or ".." in path.parts or "\\" in filename:
            raise SystemExit(f"unsafe license reference in {manifest_path}: {filename}")
        license_path = (PurePosixPath(manifest_path).parent / path).as_posix()
        contents = read_member(license_path)
        if contents is None:
            raise SystemExit(f"missing license file for {name}@{version}: {license_path}")
        try:
            text = contents.decode("utf-8")
        except UnicodeDecodeError:
            attachment = {
                "contentType": "text/plain", "encoding": "base64",
                "content": base64.b64encode(contents).decode("ascii"),
            }
        else:
            if not text.strip():
                raise SystemExit(f"empty license file for {name}@{version}: {license_path}")
            attachment = {"contentType": "text/plain", "content": text}
        return {
            "name": "LicenseRef-" + hashlib.sha256(contents).hexdigest(),
            "text": attachment,
        }
    if not declaration or re.search(r"\b(?:unknown|unlicensed|noassertion)\b|^SEE LICENSE IN", declaration, re.I):
        raise SystemExit(f"packaged npm dependency has no recorded license: {name}@{version}")
    return {"name": declaration}


def npm_component(name, version, license_name, archive_path=None, lock_path=None, read_member=None):
    item = {
        "type": "library",
        "name": name,
        "version": version,
        "purl": f"pkg:npm/{quote(name, safe='/')}@{quote(version, safe='')}",
        "scope": "required",
        "properties": [],
    }
    if archive_path:
        item["properties"].append({"name": "glade:archive-path", "value": archive_path})
    if lock_path:
        item["properties"].append({"name": "glade:lockfile-path", "value": lock_path})
    item["licenses"] = [{"license": npm_license(name, version, license_name, archive_path, read_member)}]
    return item


@contextmanager
def archive_members(archive_path):
    members = {}
    regular_files = {}
    evidence = {"LICENSE", "NOTICE", GO_NOTICE_MANIFEST, LWC_ROOT + "package.json", LWC_ROOT + "package-lock.json", VSIX_PATH}

    def collect(name, regular, member):
        path = PurePosixPath(name)
        if path.is_absolute() or ".." in path.parts or "\\" in name:
            raise SystemExit(f"unsafe archive member: {name}")
        if not regular:
            return
        key = path.as_posix()
        if key in regular_files:
            raise SystemExit(f"duplicate archive member: {name}")
        regular_files[key] = member
        if key in evidence or key in SLDS_PACKAGES or is_node_package_manifest(key, LWC_ROOT + "node_modules/"):
            with open_member(member) as source:
                members[key] = source.read()

    def read_member(path):
        member = regular_files.get(path)
        if member is not None:
            with open_member(member) as source:
                return source.read()
        return None

    zipped = archive_path.suffix == ".zip"
    with (zipfile.ZipFile(archive_path) if zipped else tarfile.open(archive_path, "r:gz")) as archive:
        open_member = archive.open if zipped else archive.extractfile
        if zipped:
            for member in archive.infolist():
                if stat.S_ISLNK(member.external_attr >> 16):
                    raise SystemExit(f"unsafe archive member: {member.filename}")
                regular = not member.is_dir() and stat.S_IFMT(member.external_attr >> 16) in (0, stat.S_IFREG)
                collect(member.filename, regular, member)
        else:
            for member in archive:
                collect(member.name, member.isfile(), member)
        yield members, read_member


def is_node_package_manifest(path, prefix):
    if not path.startswith(prefix) or not path.endswith("/package.json"):
        return False
    package_path = path[len(prefix):]
    nested_prefix = "node_modules/"
    if nested_prefix in package_path:
        package_path = package_path[package_path.rfind(nested_prefix) + len(nested_prefix):]
    parts = package_path.split("/")
    if parts[0].startswith("@"):
        return len(parts) == 3
    return len(parts) == 2


def package_path_from_esbuild_input(path):
    marker = "node_modules/"
    index = path.rfind(marker)
    if index < 0:
        raise SystemExit(f"invalid bundled package input: {path}")
    prefix = path[:index + len(marker)]
    parts = path[index + len(marker):].split("/")
    package_parts = parts[:2] if parts[0].startswith("@") else parts[:1]
    if not package_parts or any(not part for part in package_parts):
        raise SystemExit(f"invalid bundled package input: {path}")
    return prefix + "/".join(package_parts)


def read_object(contents, description):
    try:
        result = json.loads(contents)
    except (UnicodeDecodeError, json.JSONDecodeError) as error:
        raise SystemExit(f"invalid {description}: {error}") from error
    if not isinstance(result, dict):
        raise SystemExit(f"{description} must be an object")
    return result


def lock_packages(contents, path):
    packages = read_object(contents, f"npm lockfile {path}").get("packages")
    if not isinstance(packages, dict) or "" not in packages:
        raise SystemExit(f"npm lockfile lacks a packages map: {path}")
    return packages


def require_locked_package(packages, lock_path, package_path, name, version):
    entry = packages.get(package_path)
    if (not isinstance(entry, dict) or entry.get("version") != version
            or entry.get("name", package_path.rsplit("node_modules/", 1)[-1]) != name):
        raise SystemExit(f"packaged npm dependency {name}@{version} does not match {lock_path}: {package_path}")


def linked_go_components(members, existing_components):
    if GO_NOTICE_MANIFEST not in members:
        raise SystemExit(f"archive is missing {GO_NOTICE_MANIFEST}")
    notice = read_object(members[GO_NOTICE_MANIFEST], "Go notice manifest")
    # The release builder derives these entries from the packaged binary's
    # Go build info. Generated data and vendored source have separate notices.
    for entry in notice["components"]:
        if entry["kind"] not in ("module-cache", "replacement", "vendored"):
            continue
        name, version = entry["module"], entry["version"]
        properties = [{"name": "glade:archive-path", "value": GO_NOTICE_MANIFEST}]
        replacement = entry.get("replacement")
        if replacement and "path" in replacement:
            path = replacement["path"]
            properties.append({"name": "glade:go-mod-local-replacement", "value": path})
            # cyclonedx-gomod bin identifies a local replacement by its build-info path.
            if f"pkg:golang/./{path}@(devel)" in existing_components:
                name, version = f"./{path}", "(devel)"
        elif replacement:
            name, version = replacement["module"], replacement["version"]
        if (name, version) != (entry["module"], entry["version"]):
            properties.append({"name": "glade:go-mod-required", "value": f"{entry['module']}@{entry['version']}"})
        yield {
            "type": "library",
            "name": name,
            "version": version,
            "purl": f"pkg:golang/{quote(name, safe='/')}@{quote(version, safe='')}",
            "properties": properties,
        }


def add_source_javascript_components(members, source_root, add_component, read_member):
    packages = lock_packages((source_root / PLAYGROUND_LOCK).read_bytes(), PLAYGROUND_LOCK)
    for path, entry in sorted(packages.items()):
        if not path.startswith("node_modules/"):
            continue
        # The embedded Playground includes Tailwind CSS and Rolldown-generated
        # runtime helpers and module-preload polyfill from the Vite build.
        if entry.get("dev") and path not in ("node_modules/tailwindcss", "node_modules/rolldown"):
            continue
        name = entry.get("name", path.rsplit("node_modules/", 1)[-1])
        # Declaration packages can appear in the runtime lock via optional peers.
        if name.startswith("@types/") or name == "csstype":
            continue
        version = entry.get("version")
        if not isinstance(version, str) or not version:
            raise SystemExit(f"playground runtime dependency lacks a locked version: {path}")
        item = npm_component(name, version, entry.get("license"), lock_path=PLAYGROUND_LOCK)
        if entry.get("optional"):
            item["scope"] = "optional"
        add_component(item)

    if not any(path in members for path in SLDS_PACKAGES):
        return
    packages = lock_packages((source_root / SLDS_LOCK).read_bytes(), SLDS_LOCK)
    for path, name in SLDS_PACKAGES.items():
        if path not in members:
            continue
        manifest = read_object(members[path], f"packaged design system metadata {path}")
        version = manifest.get("version")
        if manifest.get("name") != name or not isinstance(version, str) or not version:
            raise SystemExit(f"packaged design system metadata lacks name/version: {path}")
        require_locked_package(packages, SLDS_LOCK, f"node_modules/{name}", name, version)
        add_component(npm_component(name, version, manifest.get("license"), path, SLDS_LOCK, read_member))


def component_key(purl):
    if isinstance(purl, str) and purl.startswith("pkg:golang/"):
        coordinates, _, qualifiers = purl.partition("?")
        if not qualifiers or "type=module" in qualifiers.split("&"):
            # CycloneDX qualifies linked modules for the binary's target platform.
            return unquote(coordinates)
    return purl


def is_license_file_placeholder(choice):
    name = choice.get("license", {}).get("name")
    return (
        isinstance(name, str)
        and choice == {"license": {"name": name}}
        and LICENSE_FILE_REFERENCE.fullmatch(name.strip()) is not None
    )


def merge_archive_license(component, attachment, spec_version):
    licenses = component.get("licenses", [])
    if attachment in licenses:
        return
    if not licenses or (len(licenses) == 1 and is_license_file_placeholder(licenses[0])):
        component["licenses"] = [attachment]
        return
    # CycloneDX records observed licenses as evidence for the existing choices.
    evidence = component.setdefault("evidence", {}).setdefault("licenses", [])
    if spec_version not in ("1.3", "1.4", "1.7") and any("expression" in choice for choice in evidence):
        # CycloneDX 1.5 and 1.6 require expressions to stand alone in a license array.
        if any("expression" in choice for choice in licenses):
            raise SystemExit(
                f"cannot add archive license evidence for {component['purl']}: "
                "component and evidence licenses both contain SPDX expressions"
            )
        if spec_version != "1.5":
            attachment = {"license": {**attachment["license"], "acknowledgement": "declared"}}
        if attachment not in licenses:
            licenses.append(attachment)
    elif attachment not in evidence:
        evidence.append(attachment)


def write_sbom(members, read_member, sbom_path, source_root, release_version):
    if "LICENSE" not in members:
        raise SystemExit("archive is missing LICENSE notice")
    if "NOTICE" not in members:
        raise SystemExit("archive is missing NOTICE")

    try:
        lwc_root = read_object(members[LWC_ROOT + "package.json"], "packaged LWC metadata")
    except KeyError as error:
        raise SystemExit(f"archive is missing packaged LWC metadata: {error}") from error

    lwc_packages = None
    if source_root:
        bundled_lock = members.get(LWC_ROOT + "package-lock.json")
        if bundled_lock is None or bundled_lock != (source_root / LWC_LOCK).read_bytes():
            raise SystemExit(f"packaged LWC lock does not match {LWC_LOCK}")
        lwc_packages = lock_packages(bundled_lock, LWC_LOCK)
    if sbom_path.exists() or not source_root:
        document = read_object(sbom_path.read_bytes(), "CycloneDX document")
    else:
        go_mod = read_object(
            subprocess.check_output(["go", "mod", "edit", "-json", str(source_root / "go.mod")]),
            "go.mod metadata",
        )
        application = {"type": "application", "name": go_mod["Module"]["Path"]}
        if release_version:
            application["version"] = release_version
        document = {
            "$schema": "http://cyclonedx.org/schema/bom-1.6.schema.json",
            "bomFormat": "CycloneDX",
            "specVersion": "1.6",
            "version": 1,
            "metadata": {"component": application},
        }
    components = document.setdefault("components", [])
    if not isinstance(components, list):
        raise SystemExit("CycloneDX components must be an array")
    by_key = {component_key(item.get("purl")): item for item in components if isinstance(item, dict)}
    archive_licenses = {}

    def add_component(item, *, package_path=None):
        key = component_key(item["purl"])
        licenses = item.get("licenses", [])
        attachment = next((choice for choice in licenses if "text" in choice["license"]), None)
        if licenses:
            path = next((prop["value"] for prop in item["properties"] if prop["name"] == "glade:archive-path"), None)
            if path is not None:
                if package_path is not None:
                    path = f"{path} ({package_path})"
                prior_licenses, prior_path = archive_licenses.setdefault(key, (licenses, path))
                if prior_licenses != licenses:
                    raise SystemExit(f"conflicting archive license evidence for {key}: {prior_path} and {path}")
        if key not in by_key:
            components.append(item)
            by_key[key] = item
        else:
            existing = by_key[key]
            if source_root:
                properties = existing.setdefault("properties", [])
                properties.extend(prop for prop in item["properties"] if prop not in properties)
            if attachment:
                merge_archive_license(existing, attachment, document.get("specVersion"))

    if source_root:
        for item in linked_go_components(members, by_key):
            add_component(item)

    lwc_components = set()
    for path in sorted(members):
        if not is_node_package_manifest(path, LWC_ROOT + "node_modules/"):
            continue
        package = read_object(members[path], f"packaged LWC manifest {path}")
        name, version = package.get("name"), package.get("version")
        if not isinstance(name, str) or not name or not isinstance(version, str) or not version:
            raise SystemExit(f"packaged LWC manifest lacks name/version: {path}")
        if lwc_packages is not None:
            package_path = path[len(LWC_ROOT):-len("/package.json")]
            require_locked_package(lwc_packages, LWC_LOCK, package_path, name, version)
        add_component(npm_component(
            name, version, package.get("license"), path, LWC_LOCK if source_root else None, read_member,
        ))
        lwc_components.add(name)
    dependencies = lwc_root.get("dependencies", {})
    if not isinstance(dependencies, dict) or not set(dependencies).issubset(lwc_components):
        raise SystemExit("packaged LWC direct dependency metadata is incomplete")

    if VSIX_PATH in members:
        vsix_packages = lock_packages((source_root / VSIX_LOCK).read_bytes(), VSIX_LOCK) if source_root else None
        try:
            with zipfile.ZipFile(io.BytesIO(members[VSIX_PATH])) as vsix:
                if "extension/LICENSE.txt" not in vsix.namelist():
                    raise SystemExit("VSIX is missing extension/LICENSE.txt notice")
                if "extension/NOTICE" not in vsix.namelist():
                    raise SystemExit("VSIX is missing extension/NOTICE")
                bundle = vsix.read("extension/out/extension.js")
                meta = json.loads(vsix.read("extension/out/extension.meta.json"))
                evidence = json.loads(vsix.read("extension/out/bundled-dependencies.json"))
                notices = vsix.read("extension/out/THIRD_PARTY_NOTICES.txt").decode("utf-8")
        except KeyError as error:
            raise SystemExit(f"VSIX is missing bundled dependency evidence: {error}") from error
        except (UnicodeDecodeError, json.JSONDecodeError, zipfile.BadZipFile) as error:
            raise SystemExit(f"invalid packaged VSIX metadata: {error}") from error
        bundle_metadata = evidence.get("bundle", {})
        if bundle_metadata.get("path") != "out/extension.js" or bundle_metadata.get("sha256") != hashlib.sha256(bundle).hexdigest():
            raise SystemExit("VSIX bundled dependency evidence does not match extension.js")
        inputs = set()
        for output in meta.get("outputs", {}).values():
            if not isinstance(output, dict):
                continue
            for path, details in output.get("inputs", {}).items():
                if isinstance(details, dict) and details.get("bytesInOutput", 0) > 0 and "node_modules/" in path:
                    inputs.add(package_path_from_esbuild_input(path[path.find("node_modules/"):]))
        if not inputs:
            raise SystemExit("VSIX metafile has no bundled package inputs")
        packages = evidence.get("packages")
        if not isinstance(packages, list):
            raise SystemExit("VSIX bundled dependency evidence lacks packages")
        package_paths = set()
        for package in packages:
            if not isinstance(package, dict):
                raise SystemExit("VSIX bundled dependency evidence has an invalid package")
            name, version, license_name, package_path = (package.get(key) for key in ("name", "version", "license", "packagePath"))
            notice_files = package.get("noticeFiles")
            if not all(isinstance(value, str) and value for value in (name, version, license_name, package_path)):
                raise SystemExit("VSIX bundled dependency evidence lacks package metadata")
            if not isinstance(notice_files, list) or not notice_files or any(not isinstance(file, str) or not file for file in notice_files):
                raise SystemExit(f"VSIX bundled package lacks notice coverage: {package_path}")
            if package_path in package_paths or package_path not in inputs:
                raise SystemExit(f"VSIX bundled dependency evidence has an unexpected package: {package_path}")
            package_paths.add(package_path)
            if f"{name}@{version}" not in notices or any(f"--- {file} ---" not in notices for file in notice_files):
                raise SystemExit(f"VSIX bundled package notices are incomplete: {package_path}")
            if vsix_packages is not None:
                require_locked_package(vsix_packages, VSIX_LOCK, package_path, name, version)
            add_component(npm_component(
                name, version, license_name,
                VSIX_PATH + "!/extension/out/bundled-dependencies.json",
                VSIX_LOCK if source_root else None,
            ), package_path=package_path)
        if package_paths != inputs:
            raise SystemExit("VSIX bundled dependency evidence does not cover all metafile inputs")

    if source_root:
        add_source_javascript_components(members, source_root, add_component, read_member)
    sbom_path.write_text(json.dumps(document, indent=2, sort_keys=True) + "\n", encoding="utf-8")
    print(f"Wrote CycloneDX SBOM with {len(components)} components to {sbom_path}")


def main():
    if len(sys.argv) > 1 and sys.argv[1] == "sbom":
        parser = argparse.ArgumentParser(prog="release-bundle.py sbom")
        parser.add_argument("archive", type=Path)
        parser.add_argument("sbom", type=Path)
        parser.add_argument("--source-root", type=Path)
        parser.add_argument("--version")
        args = parser.parse_args(sys.argv[2:])
        with archive_members(args.archive) as (members, read_member):
            write_sbom(members, read_member, args.sbom, args.source_root.resolve() if args.source_root else None, args.version)
        return
    if len(sys.argv) != 3:
        raise SystemExit("usage: release-bundle.py <source-directory> <bundle-outside-source> | release-bundle.py sbom <archive> <sbom> [--source-root <directory>] [--version <version>]")
    source, output = (Path(value).resolve() for value in sys.argv[1:])
    if not source.is_dir() or output == source or source in output.parents:
        raise SystemExit("bundle output must be outside its source directory")
    paths = sorted(source.rglob("*"))
    if not paths or any(path.is_symlink() or not (path.is_file() or path.is_dir()) for path in paths):
        raise SystemExit("bundle source must contain only regular files and directories")
    files = {path.relative_to(source).as_posix(): path for path in paths if path.is_file()}
    if output.exists():
        seen = set()
        with tarfile.open(output, "r:gz") as archive:
            for member in archive:
                name = PurePosixPath(member.name)
                if name.is_absolute() or ".." in name.parts or "\\" in member.name:
                    raise SystemExit("unsafe existing bundle member")
                key = name.as_posix()
                if member.isdir():
                    if not (source / key).is_dir():
                        raise SystemExit(f"unexpected bundle directory: {key}")
                    continue
                if not member.isfile() or key not in files or key in seen:
                    raise SystemExit(f"unexpected bundle member: {key}")
                seen.add(key)
                with archive.extractfile(member) as stored, files[key].open("rb") as candidate:
                    if member.size != files[key].stat().st_size or digest(stored) != digest(candidate):
                        raise SystemExit(f"existing bundle differs: {key}; refusing replacement")
            if seen != set(files):
                raise SystemExit("existing bundle has an incomplete file set")
        print("Existing bundle contents verified; retaining original bytes")
        return

    def normalize(info):
        info.uid = info.gid = info.mtime = 0
        info.uname = info.gname = ""
        return info

    with output.open("xb") as raw:
        with gzip.GzipFile(filename="", mode="wb", fileobj=raw, mtime=0) as compressed:
            with tarfile.open(fileobj=compressed, mode="w") as archive:
                for path in paths:
                    archive.add(path, arcname=path.relative_to(source).as_posix(), recursive=False, filter=normalize)


if __name__ == "__main__":
    main()
