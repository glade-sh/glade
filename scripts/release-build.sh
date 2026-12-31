#!/usr/bin/env bash
set -euo pipefail

# macOS archive/copy tools otherwise synthesize AppleDouble `._*` members for
# extended attributes. Those files are not release payload and are not listed
# in the deterministic payload checksum manifest.
export COPYFILE_DISABLE=1

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
VERSION="${VERSION:-$(git -C "${ROOT}" describe --tags --always --dirty 2>/dev/null || echo dev)}"
DIST_DIR="${DIST_DIR:-${ROOT}/dist}"
DOWNLOAD_BASE_URL="${DOWNLOAD_BASE_URL:-https://downloads.glade.sh}"
INSTALL_SCRIPT_URL="${INSTALL_SCRIPT_URL:-https://glade.sh/install.sh}"
PLUGIN_REGISTRY_URL="${PLUGIN_REGISTRY_URL:-https://plugins.glade.sh/index.json}"
LDFLAGS="-s -w -X github.com/glade-sh/glade/internal/gladecli.Version=${VERSION}"
MODE="${1:-default}"
MACOS_RELEASE_MIN="15.0"
SHARED_PAYLOAD_NAME="glade-shared-payload.tar.gz"
SHARED_PAYLOAD_CHECKSUM_NAME="${SHARED_PAYLOAD_NAME}.sha256"

if (($# > 1)); then
	echo "usage: $0 [default|shared-payload|platform]" >&2
	exit 2
fi
case "${MODE}" in
	default | shared-payload | platform) ;;
	*)
		echo "unknown release build mode: ${MODE}" >&2
		exit 2
		;;
esac

workdir="$(mktemp -d "${TMPDIR:-/tmp}/glade-release-build.XXXXXX")"
cleanup() {
	rm -rf "${workdir}"
}
trap cleanup EXIT

# Git Bash on a Windows release runner: Python is "python", and its shasum opens
# files in text mode, which changes the bytes it hashes.
case "$(uname -s)" in
	MINGW* | MSYS*)
		export PYTHONUTF8=1
		python3() { python "$@"; }
		shasum() { python "${ROOT}/scripts/windows-shasum.py" "$@"; }
		;;
esac

# The Windows archive. Fixed times and order, so equal inputs give equal bytes.
write_windows_archive() {
	ZIP_SOURCE_DIR="$1" ZIP_ARCHIVE_PATH="$2" python3 - <<'PY'
import os
from pathlib import Path
from zipfile import ZIP_DEFLATED, ZipFile, ZipInfo

source = Path(os.environ["ZIP_SOURCE_DIR"])
files = []
for top in ("glade.exe", "LICENSE", "NOTICE", "THIRD_PARTY_NOTICES", "share"):
    path = source / top
    if path.is_file():
        files.append(path)
    elif path.is_dir():
        files.extend(child for child in path.rglob("*") if child.is_file())
    else:
        raise SystemExit(f"ERROR: release member is missing: {top}")
seen = {}
for path in files:
    name = path.relative_to(source).as_posix()
    if seen.setdefault(name.lower(), name) != name:
        raise SystemExit(f"ERROR: release members differ only in case: {seen[name.lower()]} and {name}")
with ZipFile(os.environ["ZIP_ARCHIVE_PATH"], "x") as archive:
    for path in sorted(files, key=lambda item: item.relative_to(source).as_posix()):
        name = path.relative_to(source).as_posix()
        member = ZipInfo(name, (1980, 1, 1, 0, 0, 0))
        member.create_system = 3
        member.external_attr = (0o100755 if name == "glade.exe" else 0o100644) << 16
        member.compress_type = ZIP_DEFLATED
        archive.writestr(member, path.read_bytes(), compresslevel=9)
PY
}

write_deterministic_payload_archive() {
	local source_dir="$1"
	local archive_path="$2"
	PAYLOAD_SOURCE_DIR="${source_dir}" PAYLOAD_ARCHIVE_PATH="${archive_path}" python3 - <<'PY'
import gzip
import os
import tarfile

source = os.environ["PAYLOAD_SOURCE_DIR"]
archive = os.environ["PAYLOAD_ARCHIVE_PATH"]

def normalize(info):
    info.uid = 0
    info.gid = 0
    info.uname = ""
    info.gname = ""
    info.mtime = 0
    return info

with open(archive, "wb") as raw:
    with gzip.GzipFile(filename="", mode="wb", fileobj=raw, mtime=0, compresslevel=6) as compressed:
        with tarfile.open(fileobj=compressed, mode="w") as tar:
            for current, dirs, files in os.walk(source):
                dirs.sort()
                files.sort()
                rel_current = os.path.relpath(current, source)
                if rel_current != ".":
                    tar.add(current, arcname=rel_current, recursive=False, filter=normalize)
                for name in files:
                    path = os.path.join(current, name)
                    rel = os.path.relpath(path, source)
                    tar.add(path, arcname=rel, recursive=False, filter=normalize)
PY
}

normalize_vscode_extension_archive() {
	local archive_path="$1"
	VSCODE_EXTENSION_ARCHIVE="${archive_path}" python3 - <<'PY'
import os
from pathlib import Path, PurePosixPath
from zipfile import ZIP_DEFLATED, ZIP_STORED, ZipFile, ZipInfo

archive_path = Path(os.environ["VSCODE_EXTENSION_ARCHIVE"])
temporary_path = archive_path.with_name(archive_path.name + ".normalized")
entries = []
seen = set()

with ZipFile(archive_path, "r") as source:
    for member in source.infolist():
        path = PurePosixPath(member.filename)
        if not member.filename or "\\" in member.filename or path.is_absolute() or ".." in path.parts:
            raise SystemExit(f"ERROR: unsafe VSIX member {member.filename!r}")
        if member.filename in seen:
            raise SystemExit(f"ERROR: duplicate VSIX member {member.filename!r}")
        seen.add(member.filename)
        entries.append((member.filename, member.is_dir(), b"" if member.is_dir() else source.read(member)))

try:
    with ZipFile(temporary_path, "w") as output:
        for name, is_directory, contents in sorted(entries):
            member = ZipInfo(name, (1980, 1, 1, 0, 0, 0))
            member.create_system = 3
            member.external_attr = ((0o40755 if is_directory else 0o100644) << 16) | (0x10 if is_directory else 0)
            member.compress_type = ZIP_STORED if is_directory else ZIP_DEFLATED
            output.writestr(member, contents, compresslevel=9)
    os.replace(temporary_path, archive_path)
finally:
    temporary_path.unlink(missing_ok=True)
PY
}

# Keep this order in sync with third_party/lwc/pins.go.
lwc_stamp() {
	shasum -a 256 compile.mjs graphql-validation.mjs object-metadata-adapters.mjs salesforce-imports.mjs package-lock.json \
		../../lwcruntime/src/lightning/graphql-document.mjs || return
	find patches ! -type d -print | LC_ALL=C sort | while IFS= read -r patch; do
		shasum -a 256 "${patch}" || return
	done || return
	printf '%s\n' '# glade-lwc-stamp-v2'
}

prepare_shared_payload() {
	local output_dir="$1"
	local payload_root="${workdir}/payload-root"
	local share_root="${payload_root}/share/glade"
	rm -rf "${payload_root}"
	mkdir -p "${share_root}/editor" "${share_root}/lwcruntime/src" "${share_root}/third_party" "${output_dir}"

	(
		cd "${ROOT}/third_party/lwc"
		if [[ ! -d node_modules ]]; then
			npm ci
		fi
		# Reused dependencies must satisfy the same pinned preparation as npm ci.
		node scripts/prepare-lwc-shared.mjs
	)

	local vscode_extension_package="not present"
	if [[ -f "${ROOT}/contrib/vscode-glade/package.json" ]]; then
		(
			cd "${ROOT}/contrib/vscode-glade"
			if [[ ! -d node_modules ]]; then
				npm ci
			fi
			rm -f dist/vscode-glade-*.vsix
			npm run package
		)
		normalize_vscode_extension_archive "${ROOT}"/contrib/vscode-glade/dist/vscode-glade-*.vsix
		cp "${ROOT}"/contrib/vscode-glade/dist/vscode-glade-*.vsix "${share_root}/editor/vscode-glade.vsix"
		vscode_extension_package="present"
	fi

	for runtime_dir in experience lightning shell shims slds; do
		cp -R "${ROOT}/lwcruntime/src/${runtime_dir}" "${share_root}/lwcruntime/src/${runtime_dir}"
	done
	cp -R "${ROOT}/third_party/lwc" "${share_root}/third_party/lwc"
	# A prepared source can be read-only. Make the staged directories writable
	# so the stamp, npm shim removal, and temporary cleanup can modify the copy.
	# find does not follow a linked starting point, so this stays in the copy.
	find "${share_root}/third_party/lwc" -type d -exec chmod u+w {} +
	# npm creates command shims in every node_modules/.bin, including nested
	# dependency trees. They are development/build tooling, not installed runtime
	# files. Remove only those copied .bin directories so every consumer can keep
	# the same strict no-links extraction policy.
	while IFS= read -r -d '' npm_bin_dir; do
		if [[ "$(basename "$(dirname "${npm_bin_dir}")")" == "node_modules" ]]; then
			rm -rf "${npm_bin_dir}"
		fi
	done < <(find "${share_root}/third_party/lwc" -type d -name .bin -print0)
	local unsupported_member
	unsupported_member="$(find "${payload_root}/share/glade" ! -type d ! -type f -print -quit)"
	if [[ -n "${unsupported_member}" ]]; then
		echo "ERROR: shared payload producer found unsupported member ${unsupported_member#"${payload_root}/"}" >&2
		exit 1
	fi
	# Stamp only after the copy is known to hold no links, so the write
	# cannot follow one back into the build checkout.
	(
		cd "${share_root}/third_party/lwc"
		rm -f .glade-toolchain.sha256
		lwc_stamp >.glade-toolchain.sha256
	)

	(
		cd "${payload_root}"
		find share/glade -type f ! -name PAYLOAD-SHA256SUMS.txt -print0 \
			| LC_ALL=C sort -z \
			| xargs -0 shasum -a 256 >share/glade/PAYLOAD-SHA256SUMS.txt
	)
	printf '%s\n' "${vscode_extension_package}" >"${share_root}/VSCODE-EXTENSION-STATUS.txt"
	(
		cd "${payload_root}"
		shasum -a 256 share/glade/VSCODE-EXTENSION-STATUS.txt >>share/glade/PAYLOAD-SHA256SUMS.txt
	)

	local payload_path="${output_dir}/${SHARED_PAYLOAD_NAME}"
	write_deterministic_payload_archive "${payload_root}" "${payload_path}"
	(
		cd "${output_dir}"
		shasum -a 256 "${SHARED_PAYLOAD_NAME}" >"${SHARED_PAYLOAD_CHECKSUM_NAME}"
	)
	echo "shared release payload written to ${payload_path}"
}

safe_extract_shared_payload() {
	local payload_archive="$1"
	local destination="$2"
	PAYLOAD_ARCHIVE_PATH="${payload_archive}" PAYLOAD_DESTINATION="${destination}" python3 - <<'PY'
import os
from pathlib import PurePosixPath
import tarfile

archive = os.environ["PAYLOAD_ARCHIVE_PATH"]
destination = os.environ["PAYLOAD_DESTINATION"]

def reject(message):
    raise SystemExit(f"ERROR: unsafe shared payload: {message}")

with tarfile.open(archive, mode="r:gz") as payload:
    members = payload.getmembers()
    seen = set()
    for member in members:
        name = member.name
        path = PurePosixPath(name)
        if not name or name in (".", "./"):
            reject(f"invalid empty root member {name!r}")
        if "\\" in name or path.is_absolute() or ".." in path.parts:
            reject(f"invalid member path {name!r}")
        normalized = path.as_posix().rstrip("/")
        if normalized in seen:
            reject(f"duplicate member {normalized!r}")
        seen.add(normalized)
        if normalized == "share":
            if not member.isdir():
                reject("share root must be a directory")
        elif normalized == "share/glade":
            if not member.isdir():
                reject("share/glade root must be a directory")
        elif not normalized.startswith("share/glade/"):
            reject(f"unexpected root member {name!r}")
        if not member.isdir() and not member.isreg():
            reject(f"unsupported member type for {name!r}")

    os.makedirs(destination, mode=0o755, exist_ok=True)
    for member in members:
        normalized = PurePosixPath(member.name).as_posix().rstrip("/")
        target = os.path.join(destination, *PurePosixPath(normalized).parts)
        if member.isdir():
            os.makedirs(target, mode=member.mode & 0o777, exist_ok=True)
            continue
        os.makedirs(os.path.dirname(target), mode=0o755, exist_ok=True)
        source = payload.extractfile(member)
        if source is None:
            reject(f"could not read regular member {member.name!r}")
        with source, open(target, "xb") as output:
            while True:
                chunk = source.read(1024 * 1024)
                if not chunk:
                    break
                output.write(chunk)
        os.chmod(target, member.mode & 0o777)
PY
}

verify_shared_payload() {
	local payload_root="$1"
	local manifest="${payload_root}/share/glade/PAYLOAD-SHA256SUMS.txt"
	for required in \
		"${manifest}" \
		"${payload_root}/share/glade/VSCODE-EXTENSION-STATUS.txt" \
		"${payload_root}/share/glade/third_party/lwc" \
		"${payload_root}/share/glade/lwcruntime/src/experience" \
		"${payload_root}/share/glade/lwcruntime/src/lightning" \
		"${payload_root}/share/glade/lwcruntime/src/shell" \
		"${payload_root}/share/glade/lwcruntime/src/shims" \
		"${payload_root}/share/glade/lwcruntime/src/slds"; do
		if [[ ! -e "${required}" ]]; then
			echo "ERROR: shared payload missing ${required#"${payload_root}/"}" >&2
			exit 1
		fi
	done
	(
		cd "${payload_root}"
		if ! shasum -a 256 -c share/glade/PAYLOAD-SHA256SUMS.txt; then
			echo "ERROR: shared payload manifest checksum validation failed" >&2
			exit 1
		fi
		find share/glade -type f ! -name PAYLOAD-SHA256SUMS.txt -print \
			| LC_ALL=C sort >"${workdir}/payload-files.actual"
		awk '{sub(/^[^ ]+  /, ""); print}' share/glade/PAYLOAD-SHA256SUMS.txt \
			| LC_ALL=C sort >"${workdir}/payload-files.manifest"
		if ! diff -u "${workdir}/payload-files.manifest" "${workdir}/payload-files.actual"; then
			echo "ERROR: shared payload manifest does not match extracted file set" >&2
			exit 1
		fi
		if ! (
			cd "${ROOT}/third_party/lwc"
			lwc_stamp
		) | cmp -s - share/glade/third_party/lwc/.glade-toolchain.sha256; then
			echo "ERROR: shared payload LWC pins do not match the build checkout" >&2
			exit 1
		fi
	)
}

verify_go_notices() {
	local release_root="$1"
	local binary="$2"
	RELEASE_NOTICE_ROOT="${release_root}/THIRD_PARTY_NOTICES" RELEASE_BINARY="${release_root}/${binary}" python3 - <<'PY'
import hashlib
import json
import os
from pathlib import Path, PurePosixPath

root = Path(os.environ["RELEASE_NOTICE_ROOT"])
binary = Path(os.environ["RELEASE_BINARY"])
manifest_path = root / "NOTICE-MANIFEST.json"
if not root.is_dir() or not manifest_path.is_file() or manifest_path.is_symlink():
    raise SystemExit("ERROR: Go notice manifest is missing")
manifest = json.loads(manifest_path.read_text(encoding="utf-8"))
with binary.open("rb") as source:
    digest = hashlib.sha256()
    while True:
        chunk = source.read(64 * 1024)
        if not chunk:
            break
        digest.update(chunk)
    binary_sha256 = digest.hexdigest()
if manifest.get("binarySHA256") != binary_sha256:
    raise SystemExit("ERROR: Go notice manifest binary hash mismatch")
if manifest.get("goLicense") != "go/LICENSE":
    raise SystemExit("ERROR: Go notice manifest lacks Go distribution license")
components = manifest.get("components")
if not isinstance(components, list) or not components:
    raise SystemExit("ERROR: Go notice manifest has no linked modules")
if not any(component.get("module") == "github.com/glade-sh/apex-parser" for component in components):
    raise SystemExit("ERROR: Go notice manifest lacks vendored parser")
paths = [manifest["goLicense"], *manifest.get("goNoticeFiles", [])]
for component in components:
    notices = component.get("noticeFiles")
    if not isinstance(notices, list) or not notices:
        raise SystemExit("ERROR: Go notice manifest has component without notice files")
    paths.extend(notices)
for relative in paths:
    path = PurePosixPath(relative)
    if not relative or path.is_absolute() or ".." in path.parts:
        raise SystemExit("ERROR: Go notice manifest has unsafe notice path")
    notice = root.joinpath(*path.parts)
    if not notice.is_file() or notice.is_symlink() or notice.stat().st_size == 0:
        raise SystemExit(f"ERROR: Go notice evidence is missing or invalid: {relative}")
PY
}

consume_platform_payload() {
	local payload_archive="$1"
	local payload_checksum="$2"
	if [[ ! -s "${payload_archive}" || ! -s "${payload_checksum}" ]]; then
		echo "ERROR: platform mode requires a nonempty shared payload and checksum" >&2
		exit 1
	fi
	local expected_payload_sha actual_payload_sha
	expected_payload_sha="$(awk 'NR == 1 {print $1}' "${payload_checksum}")"
	actual_payload_sha="$(shasum -a 256 "${payload_archive}" | awk '{print $1}')"
	if [[ -z "${expected_payload_sha}" || "${expected_payload_sha}" != "${actual_payload_sha}" ]]; then
		echo "ERROR: shared payload checksum mismatch" >&2
		exit 1
	fi

	local goos goarch name binary archive dataweave_asset platform_root verifydir vscode_extension_package
	goos="$(go env GOOS)"
	goarch="$(go env GOARCH)"
	name="glade_${VERSION}_${goos}_${goarch}"
	binary="glade"
	archive="${name}.tar.gz"
	dataweave_asset="glade-dataweave_${VERSION}_${goos}_${goarch}"
	if [[ "${goos}" == "windows" ]]; then
		binary="glade.exe"
		archive="${name}.zip"
		dataweave_asset+=".exe"
	fi
	platform_root="${workdir}/platform-root"
	mkdir -p "${platform_root}" "${DIST_DIR}"
	safe_extract_shared_payload "${payload_archive}" "${platform_root}"
	verify_shared_payload "${platform_root}"
	vscode_extension_package="$(cat "${platform_root}/share/glade/VSCODE-EXTENSION-STATUS.txt")"

	local git_status
	if ! git_status="$(git -C "${ROOT}" status --porcelain --untracked-files=all)"; then
		echo "ERROR: release build could not verify Git worktree state" >&2
		exit 1
	fi
	if [[ -n "${git_status}" ]]; then
		echo "ERROR: release build requires a clean Git worktree for embedded VCS metadata" >&2
		exit 1
	fi
	# The base archive's provenance binds the optional download to these exact bytes.
	local dataweave_path="${workdir}/${dataweave_asset}" dataweave_sha256 platform_ldflags
	(
		cd "${ROOT}"
		if [[ "${goos}" == "darwin" ]]; then
			export MACOSX_DEPLOYMENT_TARGET="${MACOS_RELEASE_MIN}"
			# Include the target in cgo's cache key as well as the link environment.
			export CGO_CFLAGS="$(go env CGO_CFLAGS) -mmacosx-version-min=${MACOS_RELEASE_MIN}"
			export CGO_CXXFLAGS="$(go env CGO_CXXFLAGS) -mmacosx-version-min=${MACOS_RELEASE_MIN}"
		fi
		CGO_ENABLED=0 GOOS="${goos}" GOARCH="${goarch}" \
			go build -trimpath -ldflags "-s -w" -o "${dataweave_path}" ./cmd/glade-dataweave
		dataweave_sha256="$(shasum -a 256 <"${dataweave_path}" | awk '{print $1}')"
		platform_ldflags="${LDFLAGS} -X github.com/glade-sh/glade/internal/dataweave.ReleaseURL=https://github.com/glade-sh/glade/releases/download/${VERSION}/${dataweave_asset}"
		platform_ldflags+=" -X github.com/glade-sh/glade/internal/dataweave.ReleaseSHA256=${dataweave_sha256}"
		if [[ "${goos}" == "windows" ]]; then
			# glade.exe must not need the compiler's DLLs on the user's computer.
			platform_ldflags+=" -linkmode=external -extldflags=-static"
			# An unpacked zip, also from Scoop or winget, uses the toolchain beside
			# glade.exe, and only the one this program was built with.
			platform_ldflags+=" -X github.com/glade-sh/glade/internal/gladehome.PackagedPayloadSHA256=$(shasum -a 256 <"${platform_root}/share/glade/PAYLOAD-SHA256SUMS.txt" | awk '{print $1}')"
		fi
		CGO_ENABLED=1 go build -trimpath -ldflags "${platform_ldflags}" -o "${platform_root}/${binary}" ./cmd/glade
	)
	if [[ "${goos}" == "darwin" ]]; then
		local macos_min
		macos_min="$(xcrun vtool -show-build "${platform_root}/${binary}" | awk '$1 == "minos" {print $2}')"
		if [[ "${macos_min}" != "${MACOS_RELEASE_MIN}" ]]; then
			echo "ERROR: macOS release minimum is ${macos_min:-missing}; expected ${MACOS_RELEASE_MIN}" >&2
			exit 1
		fi
	fi
	python3 "${ROOT}/scripts/release-go-notices.py" \
		"${platform_root}/${binary}" "${ROOT}" "${platform_root}/THIRD_PARTY_NOTICES"
	doctor_out="$("${platform_root}/${binary}" doctor --json 2>&1 || true)"
	if [[ "${doctor_out}" != *'"parserOK": true'* ]]; then
		echo "ERROR: built binary reports parser unavailable; aborting" >&2
		printf '%s\n' "${doctor_out}" >&2
		exit 1
	fi
	cp "${ROOT}/LICENSE" "${platform_root}/LICENSE"
	cp "${ROOT}/NOTICE" "${platform_root}/NOTICE"
	cp "${ROOT}/THIRD_PARTY_NOTICES.md" "${platform_root}/THIRD_PARTY_NOTICES/README.md"
	if [[ "${goos}" == "windows" ]]; then
		write_windows_archive "${platform_root}" "${DIST_DIR}/${archive}"
	else
		tar -C "${platform_root}" -czf "${DIST_DIR}/${archive}" "${binary}" LICENSE NOTICE THIRD_PARTY_NOTICES share
	fi
	(
		cd "${DIST_DIR}"
		shasum -a 256 "./${archive}" >"${archive}.sha256"
	)
	local archive_sha256
	archive_sha256="$(awk '{print $1}' "${DIST_DIR}/${archive}.sha256")"

	verifydir="$(mktemp -d "${workdir}/verify.XXXXXX")"
	if [[ "${goos}" == "windows" ]]; then
		python3 -m zipfile -e "${DIST_DIR}/${archive}" "${verifydir}"
		# zipfile does not restore modes, and a cross-built check runs the program.
		chmod +x "${verifydir}/${binary}"
	else
		tar -C "${verifydir}" -xzf "${DIST_DIR}/${archive}"
	fi
	verify_shared_payload "${verifydir}"
	verify_go_notices "${verifydir}" "${binary}"
	local version_output doctor_json parser_smoke
	version_output="$("${verifydir}/${binary}" version 2>&1)"
	doctor_json="$("${verifydir}/${binary}" doctor --json 2>&1 || true)"
	if [[ "${doctor_json}" != *'"parserOK": true'* ]]; then
		echo "ERROR: unpacked binary reports parser unavailable; aborting" >&2
		printf '%s\n' "${doctor_json}" >&2
		exit 1
	fi
	cat >"${workdir}/ParserSmoke.cls" <<'APEX'
public class ParserSmoke {
  public static Integer add(Integer a, Integer b) {
    return a + b;
  }
}
APEX
	parser_smoke="$("${verifydir}/${binary}" parse "${workdir}/ParserSmoke.cls" --json 2>&1)"
	if [[ "${parser_smoke}" != *'"name": "ParserSmoke"'* ]]; then
		echo "ERROR: unpacked binary parser smoke failed; aborting" >&2
		printf '%s\n' "${parser_smoke}" >&2
		exit 1
	fi

	export RELEASE_MANIFEST_PATH="${DIST_DIR}/release-manifest.json"
	export RELEASE_PLATFORM_MANIFEST_PATH="${DIST_DIR}/release-manifest-${goos}-${goarch}.json"
	export RELEASE_INDEX_PATH="${DIST_DIR}/index.json"
	export RELEASE_LATEST_MANIFEST_PATH="${DIST_DIR}/latest/release-manifest.json"
	export RELEASE_VERSION_MANIFEST_PATH="${DIST_DIR}/${VERSION}/release-manifest.json"
	export RELEASE_VERSION="${VERSION}"
	export RELEASE_CHANNEL="${RELEASE_CHANNEL:-stable}"
	export RELEASE_GOOS="${goos}"
	export RELEASE_GOARCH="${goarch}"
	export RELEASE_ARCHIVE="${archive}"
	export RELEASE_ARCHIVE_SHA256="${archive_sha256}"
	export RELEASE_SHARED_PAYLOAD_SHA256="${actual_payload_sha}"
	export RELEASE_ASSET_URL="${DOWNLOAD_BASE_URL%/}/${VERSION}/${archive}"
	export RELEASE_INSTALL_SCRIPT="${INSTALL_SCRIPT_URL}"
	export RELEASE_PLUGIN_REGISTRY="${PLUGIN_REGISTRY_URL}"
	export RELEASE_VERSION_OUTPUT="${version_output}"
	export RELEASE_DOCTOR_JSON="${doctor_json}"
	export RELEASE_PARSER_SMOKE="${parser_smoke}"
	export RELEASE_VSCODE_EXTENSION_PACKAGE="${vscode_extension_package}"
	mkdir -p "${DIST_DIR}/latest" "${DIST_DIR}/${VERSION}"
	python3 - <<'PY'
import json
import os

manifest = {
    "schemaVersion": 2,
    "channel": os.environ["RELEASE_CHANNEL"],
    "version": os.environ["RELEASE_VERSION"],
    "assets": [{
        "os": os.environ["RELEASE_GOOS"],
        "arch": os.environ["RELEASE_GOARCH"],
        "url": os.environ["RELEASE_ASSET_URL"],
        "sha256": os.environ["RELEASE_ARCHIVE_SHA256"],
    }],
    "installScript": os.environ["RELEASE_INSTALL_SCRIPT"],
    "pluginRegistry": os.environ["RELEASE_PLUGIN_REGISTRY"],
    "verification": {
        "versionOutput": os.environ["RELEASE_VERSION_OUTPUT"],
        "doctor": "passed",
        "parserSmoke": "passed",
        "vscodeExtensionPackage": os.environ["RELEASE_VSCODE_EXTENSION_PACKAGE"],
        "sharedPayloadSHA256": os.environ["RELEASE_SHARED_PAYLOAD_SHA256"],
    },
}
for path in (os.environ["RELEASE_MANIFEST_PATH"], os.environ["RELEASE_PLATFORM_MANIFEST_PATH"], os.environ["RELEASE_LATEST_MANIFEST_PATH"], os.environ["RELEASE_VERSION_MANIFEST_PATH"]):
    with open(path, "w", encoding="utf-8") as f:
        json.dump(manifest, f, indent=2, sort_keys=True)
        f.write("\n")
index = {
    "schemaVersion": 1,
    "channel": os.environ["RELEASE_CHANNEL"],
    "latest": os.environ["RELEASE_VERSION"],
    "versions": [{
        "version": os.environ["RELEASE_VERSION"],
        "manifest": f"https://downloads.glade.sh/{os.environ['RELEASE_VERSION']}/release-manifest.json",
    }],
}
with open(os.environ["RELEASE_INDEX_PATH"], "w", encoding="utf-8") as f:
    json.dump(index, f, indent=2, sort_keys=True)
    f.write("\n")

for path in (os.environ["RELEASE_MANIFEST_PATH"], os.environ["RELEASE_PLATFORM_MANIFEST_PATH"]):
    with open(path, "r", encoding="utf-8") as f:
        verified = json.load(f)
    if verified.get("verification", {}).get("sharedPayloadSHA256") != os.environ["RELEASE_SHARED_PAYLOAD_SHA256"]:
        raise SystemExit(f"shared payload hash missing from {path}")
    assets = verified.get("assets", [])
    if len(assets) != 1 or assets[0].get("sha256") != os.environ["RELEASE_ARCHIVE_SHA256"]:
        raise SystemExit(f"archive hash missing from {path}")
PY
	python3 "${ROOT}/scripts/release-bundle.py" sbom "${DIST_DIR}/${archive}" \
		"${DIST_DIR}/${archive}.sbom.json" --source-root "${ROOT}" --version "${VERSION}"
	mv "${dataweave_path}" "${DIST_DIR}/${dataweave_asset}"
	python3 "${ROOT}/scripts/release-checksums.py" "${DIST_DIR}"
	cp "${DIST_DIR}/${archive}" "${DIST_DIR}/${archive}.sha256" \
		"${DIST_DIR}/${archive}.sbom.json" "${DIST_DIR}/SHA256SUMS.txt" \
		"${DIST_DIR}/index.json" "${RELEASE_PLATFORM_MANIFEST_PATH}" \
		"${DIST_DIR}/${dataweave_asset}" "${DIST_DIR}/${VERSION}/"

	echo "release artifact written to ${DIST_DIR}/${archive}"
	echo "optional DataWeave executable written to ${DIST_DIR}/${dataweave_asset}"
	echo "release manifest written to ${DIST_DIR}/release-manifest.json"
}

rm -rf "${DIST_DIR}"
mkdir -p "${DIST_DIR}"
case "${MODE}" in
	shared-payload)
		prepare_shared_payload "${DIST_DIR}"
		python3 "${ROOT}/scripts/release-checksums.py" "${DIST_DIR}"
		;;
	platform)
		consume_platform_payload \
			"${RELEASE_SHARED_PAYLOAD_ARCHIVE:?RELEASE_SHARED_PAYLOAD_ARCHIVE is required in platform mode}" \
			"${RELEASE_SHARED_PAYLOAD_SHA256:?RELEASE_SHARED_PAYLOAD_SHA256 is required in platform mode}"
		;;
	default)
		private_payload_dir="${workdir}/private-shared"
		mkdir -p "${private_payload_dir}"
		prepare_shared_payload "${private_payload_dir}"
		consume_platform_payload \
			"${private_payload_dir}/${SHARED_PAYLOAD_NAME}" \
			"${private_payload_dir}/${SHARED_PAYLOAD_CHECKSUM_NAME}"
		;;
esac
