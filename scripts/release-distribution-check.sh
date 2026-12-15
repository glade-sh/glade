#!/usr/bin/env bash
set -euo pipefail

[[ $# -eq 1 && "$1" =~ ^v[0-9]+\.[0-9]+\.[0-9]+(-preview\.[1-9][0-9]*)?$ ]] || {
  echo "usage: $0 vMAJOR.MINOR.PATCH | vMAJOR.MINOR.PATCH-preview.N" >&2
  exit 2
}
version="$1"
if [[ "$version" == *-preview.* ]]; then channel=preview; else channel=stable; fi
trap 'echo "Distribution is incomplete: check failed at line $LINENO for $version" >&2' ERR
stage="$(mktemp -d "${TMPDIR:-/tmp}/glade-distribution-check.XXXXXX")"
trap 'rm -rf "$stage"' EXIT
cd "$stage"

if [[ "$channel" == stable ]]; then
  curl -fsSL --max-time 60 https://downloads.glade.sh/index.json \
    | jq -e --arg version "$version" '.schemaVersion == 1 and .latest == $version' >/dev/null
  manifests=(latest "$version")
  installs=(latest "$version")
else
  # A preview is listed in the index but never becomes latest.
  curl -fsSL --max-time 60 https://downloads.glade.sh/index.json \
    | jq -e --arg version "$version" '.schemaVersion == 1 and .latest != $version and any(.versions[]; .version == $version and .channel == "preview")' >/dev/null
  curl -fsSL --max-time 60 https://downloads.glade.sh/latest/release-manifest.json \
    | jq -e --arg version "$version" '.version != $version and .channel == "stable"' >/dev/null
  manifests=("$version")
  installs=("$version" preview)
fi
for manifest in "${manifests[@]}"; do
  curl -fsSL --max-time 60 "https://downloads.glade.sh/$manifest/release-manifest.json" \
    | jq -e --arg version "$version" --arg channel "$channel" '.schemaVersion == 2 and .version == $version and .channel == $channel and (.assets | length) == 4' >/dev/null
done
if [[ "$channel" == stable ]]; then
  curl -fsSL --max-time 60 https://glade.sh/site-build.json \
    | jq -e --arg version "$version" '.releaseVersion == $version' >/dev/null
fi
curl -fsSL --max-time 60 https://glade.sh/install.sh -o install.sh

for requested in "${installs[@]}"; do
  export HOME="$stage/$requested"
  export XDG_DATA_HOME="$HOME/.local/share"
  export XDG_CONFIG_HOME="$HOME/.config"
  export GLADE_HOME="$XDG_DATA_HOME/glade"
  export GLADE_INSTALL_DIR="$stage/$requested/bin"
  if [[ "$requested" == preview ]]; then
    # "--channel preview" must resolve the newest preview; it is only
    # asserted to be this one when this is the newest preview in the index.
    sh "$stage/install.sh" --channel preview
    installed="$("$GLADE_INSTALL_DIR/glade" version)"
    [[ "$installed" == glade\ v*-preview.* ]] || { echo "preview channel installed a non-preview build: $installed" >&2; exit 1; }
  else
    GLADE_VERSION="$requested" sh "$stage/install.sh"
    test "$("$GLADE_INSTALL_DIR/glade" version)" = "glade $version"
  fi
  mkdir -p "$stage/$requested/project"
  cd "$stage/$requested/project"
  "$GLADE_INSTALL_DIR/glade" init --project . --yes
  doctor="$("$GLADE_INSTALL_DIR/glade" doctor)"
  printf '%s\n' "$doctor"
  [[ "$doctor" == *"Ready."* ]] || { echo "installed doctor is not ready" >&2; exit 1; }
done
if [[ "$channel" == stable ]]; then
  printf 'Distribution verified: %s, default and pinned installs ready.\n' "$version"
else
  printf 'Distribution verified: %s, preview channel and pinned installs ready; latest unchanged.\n' "$version"
fi
