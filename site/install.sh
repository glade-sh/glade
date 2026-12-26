#!/usr/bin/env sh
set -eu

repo="glade-sh/glade"
install_dir="${GLADE_INSTALL_DIR:-$HOME/.local/bin}"
version="${GLADE_VERSION:-latest}"
github_token="${GLADE_GITHUB_TOKEN:-${GH_TOKEN:-${GITHUB_TOKEN:-}}}"
download_base="${GLADE_DOWNLOAD_BASE:-https://downloads.glade.sh}"
require_provenance="${GLADE_REQUIRE_PROVENANCE:-}"
channel="${GLADE_CHANNEL:-}"

usage() {
  cat <<'USAGE'
Usage: install.sh [--version vX.Y.Z[-preview.N]] [--channel stable|preview]

  (no flags)           install the latest stable release
  --version VERSION    install exactly VERSION (stable or preview)
  --channel preview    install the newest preview release
  --channel stable     install the latest stable release (the default)

GLADE_VERSION and GLADE_CHANNEL set the same options.
USAGE
}

while [ "$#" -gt 0 ]; do
  case "$1" in
    --version)
      [ "$#" -ge 2 ] || { echo "glade install: --version needs a value" >&2; exit 2; }
      version="$2"; shift 2 ;;
    --version=*) version="${1#--version=}"; shift ;;
    --channel)
      [ "$#" -ge 2 ] || { echo "glade install: --channel needs a value" >&2; exit 2; }
      channel="$2"; shift 2 ;;
    --channel=*) channel="${1#--channel=}"; shift ;;
    -h|--help) usage; exit 0 ;;
    *) echo "glade install: unknown option: $1" >&2; usage >&2; exit 2 ;;
  esac
done

case "$channel" in
  ''|stable) ;;
  preview)
    if [ "$version" != latest ]; then
      echo "glade install: --channel preview cannot be combined with --version; pass --version vX.Y.Z-preview.N alone" >&2
      exit 2
    fi
    ;;
  *) echo "glade install: unknown channel '$channel'. Use stable or preview." >&2; exit 2 ;;
esac

case "$require_provenance" in
  1|[Tt][Rr][Uu][Ee]|[Yy][Ee][Ss]) strict_provenance=1 ;;
  ''|0|[Ff][Aa][Ll][Ss][Ee]|[Nn][Oo]) strict_provenance=0 ;;
  *)
    echo "glade install: invalid GLADE_REQUIRE_PROVENANCE value. Use 1, true, yes, 0, false, no, or leave it empty." >&2
    exit 1
    ;;
esac

need() {
  if ! command -v "$1" >/dev/null 2>&1; then
    echo "glade install: missing required command: $1" >&2
    exit 1
  fi
}

for tool in curl awk cp install mkdir mkfifo mktemp mv python3 rm sleep tar uname; do
  need "$tool"
done

if command -v shasum >/dev/null 2>&1; then
  checksum_tool=shasum
elif command -v sha256sum >/dev/null 2>&1; then
  checksum_tool=sha256sum
else
  echo "glade install: missing required command: shasum or sha256sum" >&2
  exit 1
fi

have_gh=0
if command -v gh >/dev/null 2>&1; then
  have_gh=1
elif [ "$strict_provenance" = 1 ]; then
  echo "glade install: GLADE_REQUIRE_PROVENANCE=$require_provenance requires the GitHub CLI (gh); install gh and retry" >&2
  exit 1
fi

os="$(uname -s)"
arch="$(uname -m)"
if [ "$os" = Darwin ] && [ "$(command -v python3)" = /usr/bin/python3 ] &&
    ! /usr/bin/xcode-select -p >/dev/null 2>&1; then
  echo "glade install: macOS Python 3 needs the Xcode Command Line Tools; run xcode-select --install or put another Python 3 on PATH" >&2
  exit 1
fi
if ! python3 -c 'import fcntl, json' >/dev/null 2>&1; then
  echo "glade install: a working Python 3 is required for the installation lock; install Python 3 and check PATH" >&2
  exit 1
fi

# With set -e, macOS sh can exit on "command curl" before the caller handles the error.
curl_with_timeout() {
  curl --connect-timeout 10 "$@"
}

curl_metadata() {
  curl_with_timeout --max-time 120 "$@"
}

curl_archive() {
  curl_with_timeout --max-time 900 --retry 3 "$@"
}

curl_github() {
  if [ -n "$github_token" ]; then
    curl_with_timeout \
      -H "Authorization: Bearer $github_token" \
      -H "X-GitHub-Api-Version: 2022-11-28" \
      "$@"
  else
    curl_with_timeout "$@"
  fi
}

tmpdir="$(mktemp -d)"
download_error="$tmpdir/download-error"
lock_pid=""
transaction=""
had_binary=0
marker_active=0
owner_ready=0

release_install_lock() {
  if [ -n "$lock_pid" ]; then
    if [ "$owner_ready" = 1 ]; then set_install_marker D || true; owner_ready=0; fi
    exec 3>&-
    kill "$lock_pid" 2>/dev/null || true
    # The redirect drops only the shell's own "Terminated" line for this job.
    wait "$lock_pid" 2>/dev/null || true
    lock_pid=""
  fi
}

cleanup() {
  if [ -n "$transaction" ]; then
    if recover_install "$transaction"; then
      if [ "$marker_active" = 1 ]; then
        set_install_marker C || { owner_ready=0; echo "glade install: recovery marker remains pending" >&2; }
      fi
    else
      owner_ready=0
      echo "glade install: recovery remains pending in $transaction" >&2
    fi
  fi
  release_install_lock
  rm -rf "$tmpdir"
}
trap cleanup EXIT
trap 'exit 1' INT TERM

case "$os" in
  Darwin) os="darwin" ;;
  Linux) os="linux" ;;
  *)
    echo "glade install: unsupported OS: $os" >&2
    exit 1
    ;;
esac

case "$arch" in
  x86_64 | amd64) arch="amd64" ;;
  arm64 | aarch64) arch="arm64" ;;
  *)
    echo "glade install: unsupported architecture: $arch" >&2
    exit 1
    ;;
esac

# A share is a source checkout when it holds go.mod, or when a link in its
# path moves it into a checkout that the path itself does not show. A share
# below a checkout that its own path names is a dedicated managed directory.
share_in_checkout() {
  dir=$1
  case "$dir" in /*) ;; *) dir="$PWD/$dir" ;; esac
  while :; do case "$dir" in /) break ;; */) dir=${dir%/} ;; *) break ;; esac; done
  [ -f "$dir/go.mod" ] && return 0
  existing=$dir rest=
  while [ ! -d "$existing" ]; do
    rest="/${existing##*/}$rest"
    existing=${existing%/*}
    [ -n "$existing" ] || existing=/
  done
  physical="$(cd "$existing" && pwd -P)$rest"
  while :; do
    [ -f "$physical/go.mod" ] && break
    [ "$physical" = / ] && return 1
    physical=${physical%/*}
    [ -n "$physical" ] || physical=/
  done
  while :; do
    [ -L "$dir" ] && return 0
    [ -f "$dir/go.mod" ] && return 1
    [ "$dir" = / ] && return 0
    dir=${dir%/*}
    [ -n "$dir" ] || dir=/
  done
}
share_dir="${GLADE_HOME:-${XDG_DATA_HOME:-$HOME/.local/share}/glade}"
if share_in_checkout "$share_dir"; then
  echo "glade install: selected toolchain directory is a source checkout; select a managed installation directory" >&2
  exit 1
fi
mkdir -p "$share_dir"
share_dir="$(cd "$share_dir" && pwd -P)"
case "$share_dir$install_dir" in *'
'*) echo "glade install: newline in installation path is unsupported" >&2; exit 1 ;; esac
mkdir -p "$install_dir"
install_dir="$(cd "$install_dir" && pwd -P)"
lock_dir="$share_dir"
mkdir -p "$lock_dir"
acquire_install_lock() {
rm -f "$tmpdir/install-lock-fifo" "$tmpdir/install-lock-ready" "$tmpdir/install-marker-ack"
mkfifo "$tmpdir/install-lock-fifo"
python3 -c '
import fcntl, os, sys
pipe = os.open(sys.argv[2], os.O_RDONLY)
lock = os.open(sys.argv[1], os.O_CREAT | os.O_RDWR | os.O_NOFOLLOW, 0o600)
fcntl.lockf(lock, fcntl.LOCK_EX)
if os.fstat(lock).st_nlink != 1:
    sys.exit("glade install: toolchain install lock must have a single link")
binary = os.open(sys.argv[7], os.O_CREAT | os.O_RDWR, 0o600)
fcntl.lockf(binary, fcntl.LOCK_EX)
root_owner, binary_owner = sys.argv[8], sys.argv[9]
def check_owner(path, target):
    try:
        with open(path, "rb") as f:
            previous = os.fsdecode(f.read(8192))
    except FileNotFoundError:
        return
    old_target, sep, old_pid = previous.partition("\n")
    if not sep or not old_target or not old_pid.isdigit():
        raise RuntimeError("invalid installer owner fence; manual recovery required")
    try:
        os.kill(int(old_pid), 0)
    except ProcessLookupError:
        pass
    except PermissionError:
        raise RuntimeError("cannot verify the previous installer has exited")
    else:
        raise RuntimeError("previous installer is still active")
    if old_target != target:
        raise RuntimeError("recover the previous installation at its original toolchain directory")
def publish_owner(path, target):
    temp = path + "." + str(os.getpid()) + ".tmp"
    fd = os.open(temp, os.O_WRONLY | os.O_CREAT | os.O_EXCL, 0o600)
    try:
        data = os.fsencode(target + "\n" + sys.argv[6])
        if os.write(fd, data) != len(data):
            raise OSError("short owner fence write")
        os.fsync(fd)
    finally:
        os.close(fd)
    os.replace(temp, path)
try:
    check_owner(root_owner, sys.argv[4])
    check_owner(binary_owner, sys.argv[4])
except (RuntimeError, OSError) as err:
    print("glade install: " + str(err), file=sys.stderr)
    sys.exit(1)
existing = os.pread(lock, 8192, 0)
if existing[:1] == b"P":
    print("glade install: run glade toolchain status to recover the source toolchain", file=sys.stderr)
    sys.exit(1)
if existing[:1] == b"S":
    target, _, owner = os.fsdecode(existing[1:]).partition("\n")
    if target != sys.argv[4]:
        print("glade install: recover the previous installation at its original toolchain directory", file=sys.stderr)
        sys.exit(1)
    if owner:
        try:
            os.kill(int(owner), 0)
        except ProcessLookupError:
            pass
        except (PermissionError, ValueError):
            print("glade install: cannot verify the previous installer has exited", file=sys.stderr)
            sys.exit(1)
        else:
            print("glade install: previous installer is still active", file=sys.stderr)
            sys.exit(1)
# Publish both fences before recovery or any replacement can begin.
publish_owner(root_owner, sys.argv[4])
publish_owner(binary_owner, sys.argv[4])
with open(sys.argv[3], "w"):
    pass
while True:
    command = os.read(pipe, 1)
    if not command:
        break
    if command == b"S":
        data = b"S" + os.fsencode(sys.argv[4]) + b"\n" + os.fsencode(sys.argv[6])
        if os.pread(lock, 1, 0) != b"S":
            if os.pwrite(lock, data, 0) != len(data):
                sys.exit(1)
    elif command == b"P":
        os.ftruncate(lock, 0)
        os.pwrite(lock, b"P", 0)
    elif command == b"C":
        # Clear only after recovery is complete; retain the owner fences.
        os.pwrite(lock, b"\0", 0)
        os.ftruncate(lock, 0)
    elif command == b"D":
        for path in (root_owner, binary_owner):
            try:
                os.unlink(path)
            except FileNotFoundError:
                pass
    else:
        sys.exit(1)
    os.fsync(lock)
    with open(sys.argv[5], "w"):
        pass
' "$lock_dir/.install.lock" "$tmpdir/install-lock-fifo" "$tmpdir/install-lock-ready" "$share_dir" "$tmpdir/install-marker-ack" "$$" "$install_dir/.glade-install.lock" "$share_dir/.install-owner" "$install_dir/.glade-install.owner" &
lock_pid=$!
exec 3<>"$tmpdir/install-lock-fifo"
while [ ! -e "$tmpdir/install-lock-ready" ]; do
  if ! kill -0 "$lock_pid" 2>/dev/null; then
    echo "glade install: could not acquire toolchain install lock" >&2
    exit 1
  fi
  sleep 0.1
done
set_install_marker() {
  rm -f "$tmpdir/install-marker-ack"
  printf '%s' "$1" >&3 || return 1
  marker_wait=0
  while [ ! -e "$tmpdir/install-marker-ack" ]; do
    kill -0 "$lock_pid" 2>/dev/null || return 1
    marker_wait=$((marker_wait + 1))
    [ "$marker_wait" -lt 30 ] || return 1
    sleep 0.1
  done
}
owner_ready=1
}
acquire_install_lock
if share_in_checkout "$share_dir"; then
  echo "glade install: selected toolchain directory is a source checkout; select a managed installation directory" >&2
  exit 1
fi
require_install_lock() {
  set_install_marker S || { echo "glade install: installation lock was lost" >&2; return 1; }
}
# A transaction stores the old assets beside their replacements. The binary
# stages and backups live beside the executable so each rename stays on one FS.
recover_install() {
  txn="$1"
  [ -d "$txn" ] || return 0
  if [ ! -f "$txn/install-dir" ]; then
    rm -rf "$txn"
    return
  fi
  IFS= read -r txn_install_dir < "$txn/install-dir" || return 1
  case "$txn_install_dir" in /*) ;; *) return 1 ;; esac
  txn_install_dir="$(cd "$txn_install_dir" 2>/dev/null && pwd -P)" || return 1
  if [ "$txn_install_dir" != "$install_dir" ]; then
    echo "glade install: recover the previous installation using its original executable directory" >&2
    return 1
  fi
  txn_id="${txn##*/}"
  binary_stage="$txn_install_dir/$txn_id.stage"
  binary_backup="$txn_install_dir/$txn_id.backup"
  if [ -f "$txn/started" ] && [ ! -f "$txn/committed" ]; then
    if [ -f "$txn/names" ]; then
      while IFS= read -r name; do
        [ -n "$name" ] || continue
        case "$name" in *[!A-Za-z0-9_-]*) return 1 ;; esac
        if [ -e "$txn/backup/$name" ] || [ -L "$txn/backup/$name" ]; then
          rm -rf "$share_dir/$name" || return 1
          mv "$txn/backup/$name" "$share_dir/$name" || return 1
        elif [ ! -e "$txn/had-$name" ]; then
          rm -rf "$share_dir/$name" || return 1
        fi
      done < "$txn/names"
    fi
    if [ -e "$binary_backup" ] || [ -L "$binary_backup" ]; then
      rm -f "$txn_install_dir/glade" || return 1
      mv "$binary_backup" "$txn_install_dir/glade" || return 1
    elif [ ! -e "$txn/had-binary" ]; then
      rm -f "$txn_install_dir/glade" || return 1
    fi
  fi
  rm -f "$binary_stage" "$binary_backup" || return 1
  rm -rf "$txn"
}

recover_pending_installs() {
for pending in "$share_dir"/.install-txn.*; do
  [ -d "$pending" ] || continue
  recover_install "$pending" || { owner_ready=0; echo "glade install: could not recover interrupted installation" >&2; exit 1; }
done
set_install_marker C
for stale_source in "$lock_dir"/.toolchain-stage-*; do
  [ -d "$stale_source" ] || continue
  if [ -f "$stale_source/committed" ] || { [ ! -e "$stale_source/old" ] && [ ! -L "$stale_source/old" ]; }; then
    rm -rf "$stale_source"
  else
    set_install_marker P
    echo "glade install: source staging has retained backups without a recovery marker" >&2
    exit 1
  fi
done
}
recover_pending_installs
release_install_lock

archive=""
url=""

manifest_version() {
  python3 - "$1" <<'PY'
import json, re, sys

def unique_object(pairs):
    result = {}
    for key, value in pairs:
        if key in result:
            raise ValueError("duplicate manifest key")
        result[key] = value
    return result

try:
    with open(sys.argv[1], encoding="utf-8") as source:
        data = json.load(source, object_pairs_hook=unique_object)
    if not isinstance(data, dict):
        raise ValueError("manifest must be an object")
    identities = [data[key] for key in ("version", "tagName") if key in data]
    if not identities or any(not isinstance(value, str) or value != identities[0] for value in identities):
        raise ValueError("invalid manifest identity")
    if not re.fullmatch(r"v[0-9]+\.[0-9]+\.[0-9]+(?:-[A-Za-z0-9.-]+)?(?:\+[A-Za-z0-9.-]+)?", identities[0]):
        raise ValueError("invalid manifest version")
    print(identities[0])
except (OSError, ValueError):
    sys.exit(1)
PY
}

try_static_release() {
  manifest="$tmpdir/release-manifest.json"
  manifest_url="$download_base/$version/release-manifest.json"

  curl_metadata -fsSL "$manifest_url" -o "$manifest" >/dev/null 2>"$download_error" || return "$?"
  resolved_version="$(manifest_version "$manifest" 2>/dev/null || true)"
  if [ -z "$resolved_version" ]; then
    echo "glade install: release manifest has no version" >&2
    exit 1
  fi
  if [ "$version" != "latest" ] && [ "$resolved_version" != "$version" ]; then
    echo "glade install: release manifest version does not match requested version" >&2
    exit 1
  fi

  archive="glade_${resolved_version}_${os}_${arch}.tar.gz"
  url="$download_base/$resolved_version/$archive"
  echo "glade install: downloading $url"
  if ! curl_archive -fsSL "$url" -o "$tmpdir/$archive" >/dev/null 2>&1; then
    url="$download_base/$archive"
    echo "glade install: downloading $url"
    curl_archive -fsSL "$url" -o "$tmpdir/$archive" >/dev/null 2>"$download_error" || return "$?"
  fi
  if ! curl_metadata -fsSL "$download_base/$resolved_version/SHA256SUMS.txt" -o "$tmpdir/SHA256SUMS.txt" >/dev/null 2>&1; then
    curl_metadata -fsSL "$download_base/SHA256SUMS.txt" -o "$tmpdir/SHA256SUMS.txt" >/dev/null 2>"$download_error" || return "$?"
  fi
  version="$resolved_version"
  return 0
}

api_base="https://api.github.com/repos/$repo"
release_json="$tmpdir/release.json"

release_asset_api_url() {
  wanted="$1"
  awk -v wanted="$wanted" '
    /"url":/ && /\/releases\/assets\// {
      line = $0
      sub(/^[^"]*"url":[[:space:]]*"/, "", line)
      sub(/".*/, "", line)
      url = line
    }
    /"name":/ {
      line = $0
      sub(/^[^"]*"name":[[:space:]]*"/, "", line)
      sub(/".*/, "", line)
      if (line == wanted && url != "") {
        print url
        found = 1
        exit
      }
    }
    END { if (!found) exit 1 }
  ' "$release_json"
}

download_asset() {
  asset="$1"
  output="$2"
  shift 2
  asset_url="$(release_asset_api_url "$asset")" || {
    echo "glade install: release asset not found: $asset" >&2
    return 1
  }
  curl_github "$@" -fsSL -H "Accept: application/octet-stream" "$asset_url" -o "$output"
}

show_download_error() {
  awk 'NF { gsub(/[[:cntrl:]]/, " "); print substr($0, 1, 240); exit }' "$download_error" >&2
}

download_failed() {
  show_download_error
  echo "glade install: $1. Check your network or proxy, then retry." >&2
  if [ -n "$github_token" ]; then
    echo "glade install: for a private repo, check the configured GitHub token has contents:read access" >&2
  fi
  exit 1
}

fetch_release() {
  release_ref="$1"
  curl_github --max-time 120 -fsSL "$api_base/releases/$release_ref" -o "$release_json" 2>"$download_error" ||
    download_failed "could not resolve release $release_ref"
}

# The newest preview comes from the download index, where each row names its
# channel. Preview releases never move latest/, so the default install and
# --channel stable keep resolving the latest stable release.
resolve_preview_version() {
  index="$tmpdir/index.json"
  curl_metadata -fsSL "$download_base/index.json" -o "$index" >/dev/null 2>"$download_error" ||
    download_failed "could not read $download_base/index.json to find the newest preview"
  python3 - "$index" <<'PY' || return 1
import json, re, sys

pattern = re.compile(r"v([0-9]+)\.([0-9]+)\.([0-9]+)(?:-preview\.([1-9][0-9]*))?")
try:
    with open(sys.argv[1], encoding="utf-8") as source:
        index = json.load(source)
    found = []
    for row in index.get("versions", []):
        match = pattern.fullmatch(row.get("version", ""))
        if match and match.group(4) and row.get("channel") == "preview":
            found.append((tuple(int(part) for part in match.groups()), row["version"]))
    if not found:
        raise ValueError("no preview release is published")
    newest = max(found)
    latest = index.get("latest", "")
    match = pattern.fullmatch(latest) if isinstance(latest, str) else None
    # A preview sorts below its own release, so a stable at or above the
    # newest preview's version is newer; follow the stable release then.
    if match and not match.group(4) and tuple(int(part) for part in match.groups()[:3]) >= newest[0][:3]:
        print(latest)
    else:
        print(newest[1])
except (OSError, ValueError, AttributeError, TypeError) as error:
    print(f"glade install: {error}", file=sys.stderr)
    sys.exit(1)
PY
}

if [ "$channel" = preview ]; then
  version="$(resolve_preview_version)" || exit 1
  echo "glade install: newest preview-channel release is $version"
fi

if try_static_release; then
  static_release=1
else
  mirror_status=$?
  static_release=0
  echo "glade install: downloads.glade.sh unavailable (curl exit $mirror_status); trying GitHub Releases" >&2
  show_download_error
  if [ "$version" = "latest" ]; then
    fetch_release latest
    version="$(awk -F '"' '/"tag_name":/ { print $4; exit }' "$release_json")"
    if [ -z "$version" ]; then
      echo "glade install: latest release did not include a tag name" >&2
      exit 1
    fi
  else
    fetch_release "tags/$version"
  fi

  archive="glade_${version}_${os}_${arch}.tar.gz"
  url="https://github.com/$repo/releases/download/$version/$archive"

  echo "glade install: downloading $url"
  download_asset "$archive" "$tmpdir/$archive" --max-time 900 --retry 3 2>"$download_error" ||
    download_failed "could not download $url"
  download_asset "SHA256SUMS.txt" "$tmpdir/SHA256SUMS.txt" --max-time 120 2>"$download_error" ||
    download_failed "could not download SHA256SUMS.txt for $version"
fi

digest="$(LC_ALL=C awk -v archive="$archive" '
  {
    filename = $2
    sub(/^\*/, "", filename)
    if (filename != archive && filename != "./" archive) next
    n++
    if (NF != 2 || length($1) != 64 || $1 ~ /[^0-9a-fA-F]/ ||
        substr($0, 65, 2) !~ /^ [ *]$/ || substr($0, 67) != filename) bad=1
    digest=$1
  }
  END { if (n != 1 || bad) exit 1; print tolower(digest) }
' "$tmpdir/SHA256SUMS.txt")" || {
  echo "glade install: expected exactly one valid checksum for $archive" >&2
  exit 1
}

# Hash the downloaded bytes directly so the checksum file never selects a path.
if ! actual_sha256="$(
  if [ "$checksum_tool" = shasum ]; then
    shasum -a 256
  else
    sha256sum
  fi < "$tmpdir/$archive"
)" || [ "${actual_sha256%% *}" != "$digest" ]; then
  echo "glade install: checksum verification failed for $archive" >&2
  exit 1
fi
echo "./$archive: OK"

mkdir -p "$install_dir"
install_dir="$(cd "$install_dir" && pwd -P)"

# The published archive bundle contains provenance. Fetch the separately
# published CycloneDX attestation by digest.
attestation_bundle() {
  kind="$1"
  case "$kind" in
    provenance) predicate='https%3A%2F%2Fslsa.dev%2Fprovenance%2Fv1' ;;
    sbom) predicate='https%3A%2F%2Fcyclonedx.org%2Fbom' ;;
    *) return 1 ;;
  esac
  bundle="$tmpdir/$kind.jsonl"
  urls="$tmpdir/$kind.urls"
  curl_metadata -fsSL -H 'Accept: application/vnd.github+json' -H 'X-GitHub-Api-Version: 2022-11-28' \
    "$api_base/attestations/sha256:$digest?predicate_type=$predicate&per_page=100" -o "$tmpdir/$kind-response.json" || return 1
  python3 - "$tmpdir/$kind-response.json" "$bundle" "$urls" <<'PY' || return 1
import json, sys
try:
    with open(sys.argv[1], encoding="utf-8") as source:
        entries = json.load(source)["attestations"]
    if not isinstance(entries, list) or not entries:
        raise ValueError("no attestations")
    with open(sys.argv[2], "w", encoding="utf-8") as bundles, open(sys.argv[3], "w", encoding="utf-8") as urls:
        for entry in entries:
            if isinstance(entry.get("bundle"), dict):
                print(json.dumps(entry["bundle"], separators=(",", ":")), file=bundles)
            elif isinstance(entry.get("bundle_url"), str) and entry["bundle_url"].startswith("https://") and not any(c in entry["bundle_url"] for c in "\r\n"):
                print(entry["bundle_url"], file=urls)
            else:
                raise ValueError("invalid attestation")
except (OSError, ValueError, TypeError, KeyError, AttributeError):
    sys.exit(1)
PY
  while IFS= read -r bundle_url; do
    curl_metadata --proto '=https' --proto-redir '=https' -fsSL "$bundle_url" -o "$tmpdir/bundle-part.json" || return 1
    python3 -c 'import json,sys; print(json.dumps(json.load(open(sys.argv[1])), separators=(",", ":")))' "$tmpdir/bundle-part.json" >> "$bundle" || return 1
  done < "$urls"
  [ -s "$bundle" ]
}
download_release_bundle() {
  if [ "$static_release" = 1 ] &&
      curl_metadata -fsSL "$url.sigstore.json" -o "$release_bundle" 2>/dev/null; then
    return 0
  fi
  if [ "$static_release" = 0 ] || [ "$download_base" = https://downloads.glade.sh ]; then
    curl_metadata -fsSL "https://github.com/$repo/releases/download/$version/$archive.sigstore.json" \
      -o "$release_bundle" 2>/dev/null
  else
    return 1
  fi
}

github_cli() {
  GH_HOST=github.com GH_TELEMETRY=false GH_NO_UPDATE_NOTIFIER=1 gh "$@"
}

gh_authenticated() {
  [ -n "$github_token" ] || github_cli auth status --hostname github.com >/dev/null 2>&1
}

attestation_source() {
  if [ "$have_release_bundle" = 0 ] && gh_authenticated; then
    return 0
  fi
  if attestation_bundle "$1"; then
    printf '%s\n' "$bundle"
  elif [ "$have_release_bundle" = 0 ] || ! gh_authenticated; then
    return 1
  fi
}

verify_attestation() {
  bundle_path="$1"; shift
  if [ -n "$bundle_path" ]; then
    set -- --bundle "$bundle_path" "$@"
  fi
  github_cli attestation verify "$tmpdir/$archive" "$@"
}

if [ "$have_gh" = 1 ]; then
  if [ -n "$github_token" ]; then
    GH_TOKEN="$github_token"
    export GH_TOKEN
  fi
  release_bundle="$tmpdir/$archive.sigstore.json"
  have_release_bundle=0
  if download_release_bundle; then
    have_release_bundle=1
    provenance_bundle="$release_bundle"
  else
    provenance_bundle="$(attestation_source provenance)" || {
      echo "glade install: could not fetch public provenance attestations; try gh auth login and retry" >&2
      exit 1
    }
  fi
  if ! verify_attestation "$provenance_bundle" -R "$repo" \
    --signer-workflow "$repo/.github/workflows/release.yml" \
    --source-ref "refs/tags/$version"; then
    echo "glade install: release provenance verification failed" >&2
    exit 1
  fi
  sbom_bundle="$(attestation_source sbom)" || {
    echo "glade install: could not fetch public SBOM attestations; try gh auth login and retry" >&2
    exit 1
  }
  if ! verify_attestation "$sbom_bundle" -R "$repo" \
    --signer-workflow "$repo/.github/workflows/release.yml" \
    --source-ref "refs/tags/$version" --predicate-type https://cyclonedx.org/bom; then
    echo "glade install: release SBOM attestation verification failed" >&2
    exit 1
  fi
else
  echo "glade install: SHA-256 checksum verified. The checksum guards against corrupted downloads. Provenance verification proves release origin and requires gh. Install gh and rerun, or see https://glade.sh/guide/security-trust#release-proof" >&2
fi

tar -xzf "$tmpdir/$archive" -C "$tmpdir"
acquire_install_lock
if share_in_checkout "$share_dir"; then
  echo "glade install: selected toolchain directory is a source checkout; select a managed installation directory" >&2
  exit 1
fi
recover_pending_installs
transaction="$(mktemp -d "$share_dir/.install-txn.XXXXXXXX")"
txn_id="${transaction##*/}"
# Newlines cannot be represented in the recovery record.
case "$install_dir" in *'
'*) echo "glade install: newline in install directory is unsupported" >&2; exit 1 ;; esac
printf '%s\n' "$install_dir" > "$transaction/install-dir"
mkdir "$transaction/stage" "$transaction/backup"
: > "$transaction/names"
binary_stage="$install_dir/$txn_id.stage"
binary_backup="$install_dir/$txn_id.backup"
install -m 0755 "$tmpdir/glade" "$binary_stage"
if ! "$binary_stage" version >/dev/null; then
  echo "glade install: staged executable failed its version check" >&2
  exit 1
fi
if [ -d "$tmpdir/share/glade" ]; then
  for packaged_dir in "$tmpdir/share/glade"/*; do
    [ -d "$packaged_dir" ] || continue
    name="${packaged_dir##*/}"
    case "$name" in
      third_party|lwcruntime|editor) ;;
      *) echo "glade install: unexpected asset directory: $name" >&2; exit 1 ;;
    esac
    printf '%s\n' "$name" >> "$transaction/names"
    cp -R "$packaged_dir" "$transaction/stage/$name"
    if [ -e "$share_dir/$name" ] || [ -L "$share_dir/$name" ]; then
      : > "$transaction/had-$name"
    fi
  done
fi
if [ -e "$install_dir/glade" ] || [ -L "$install_dir/glade" ]; then
  : > "$transaction/had-binary"
  had_binary=1
fi
: > "$transaction/started"
set_install_marker S
marker_active=1
# Staged replacement of one packaged toolchain directory. The replacement was
# copied to $transaction/stage/$name (the successor of the legacy
# .NAME.install.PID path) and the previous directory moves to
# $transaction/backup/$name (the successor of .NAME.backup.PID). Every rename
# runs under the install lock; recover_install will restore the backup if the
# transaction does not commit.
replace_toolchain_dir() {
  name="$1"
  stage="$transaction/stage/$name"
  backup="$transaction/backup/$name"
  require_install_lock
  if [ -e "$transaction/had-$name" ]; then
    mv "$share_dir/$name" "$backup"
    require_install_lock
  fi
  mv "$stage" "$share_dir/$name"
  require_install_lock
}
while IFS= read -r name; do
  [ -n "$name" ] || continue
  replace_toolchain_dir "$name"
done < "$transaction/names"
if [ -e "$transaction/had-binary" ]; then
  require_install_lock
  mv "$install_dir/glade" "$binary_backup"
  require_install_lock
fi
mv "$binary_stage" "$install_dir/glade"
require_install_lock
: > "$transaction/committed"
recover_install "$transaction"
transaction=""
set_install_marker C
marker_active=0
if [ -d "$tmpdir/share/glade" ]; then
  echo "glade LWC toolchain installed to $share_dir"
fi

echo "glade installed to $install_dir/glade"
release_install_lock
"$install_dir/glade" version
"$install_dir/glade" toolchain status || echo "glade install: active toolchain status unavailable" >&2

# Say how to reach glade and what to run first. "glade update" runs this script,
# so a replaced binary that is already on PATH needs no more output.
next_step="Next: open your Salesforce project folder and run: glade test"
found="$(command -v glade || true)"
if [ -n "$found" ] && [ "$found" -ef "$install_dir/glade" ]; then
  if [ "$had_binary" = 0 ]; then
    printf '\n%s\n' "$next_step"
  fi
else
  if [ -n "$found" ]; then
    lead="Your terminal finds another glade first, at $found."
  else
    lead="Your terminal cannot find glade yet."
  fi
  # install_dir is physical, so compare it with the physical home folder.
  home="$(cd "${HOME:-/}" 2>/dev/null && pwd -P || true)"
  rest="$install_dir"
  prefix=""
  if [ -n "$home" ] && [ "$home" != / ]; then
    case "$install_dir" in
      "$home"/*)
        rest="${install_dir#"$home"}"
        prefix='$HOME'
        ;;
    esac
  fi
  case "$rest" in
    # The shell would change these inside quotes, or PATH would split the name.
    *'$'* | *'`'* | *'"'* | *\\* | *'!'* | *:*)
      printf '\n%s Add this folder to your PATH:\n  %s\n' "$lead" "$install_dir"
      ;;
    *)
      printf '\n%s Run this line:\n  export PATH="%s:$PATH"\n' "$lead" "$prefix$rest"
      printf '%s\n' "To keep it, add the same line to your shell profile, such as ~/.zshrc or ~/.bashrc."
      ;;
  esac
  printf '\n%s\n' "$next_step"
fi
