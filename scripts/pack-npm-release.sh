#!/usr/bin/env bash
# Pack the six verified GoReleaser binaries, followed by the public CLI wrapper.
set -euo pipefail
tag=${1:?expected release tag}
archives=$(cd "${2:?expected release archive directory}" && pwd)
mkdir -p "${3:?expected npm output directory}"
output=$(cd "$3" && pwd)
packages=$(cd "$(dirname "$0")/../packaging/npm" && pwd)
stage=$(mktemp -d)
trap 'rm -rf "$stage"' EXIT
version=${tag#v}

pack() {
  local pkg=$1 required=$2
  (cd "$stage/$pkg" && npm pack --json --pack-destination "$output") |
    jq -cer --arg pkg "$pkg" --arg version "$version" --arg file "$required" '
      select(length == 1) | if type == "array" then .[0] else .[$pkg] end |
      select(.name == $pkg and .version == $version and any(.files[]; .path == $file and .size > 0)) |
      {name, version, filename, integrity}'
}

for manifest in "$packages"/agoraio-cli-*/package.json; do
  pkg=$(jq -r '.name' "$manifest")
  os=$(jq -r '.os[0]' "$manifest")
  arch=$(jq -r '.cpu[0]' "$manifest")
  if [[ "$arch" == x64 ]]; then arch=amd64; fi
  binary=agora
  ext=tar.gz
  if [[ "$os" == win32 ]]; then os=windows; binary=agora.exe; ext=zip; fi
  archive="agora-cli_${tag}_${os}_${arch}.${ext}"
  expected=$(awk -v file="$archive" '$2 == file {print $1; n++} END {exit n != 1}' "$archives/checksums.txt")
  actual=$(shasum -a 256 "$archives/$archive" | awk '{print $1}')
  [[ "$expected" == "$actual" ]] || { echo "Checksum mismatch: $archive" >&2; exit 1; }

  mkdir -p "$stage/$pkg/bin"
  jq --arg version "$version" '.version = $version' "$manifest" > "$stage/$pkg/package.json"
  if [[ "$ext" == zip ]]; then
    unzip -p "$archives/$archive" "$binary" > "$stage/$pkg/bin/$binary"
  else
    tar -xzOf "$archives/$archive" "$binary" > "$stage/$pkg/bin/$binary"
  fi
  chmod 755 "$stage/$pkg/bin/$binary"
  pack "$pkg" "bin/$binary" >> "$stage/packages.ndjson"
done

pkg=agoraio-cli
mkdir "$stage/$pkg"
cp "$packages/$pkg/"{install.cjs,launcher.cmd} "$stage/$pkg/"
jq --arg version "$version" '.version = $version | .optionalDependencies[] = $version' \
  "$packages/$pkg/package.json" > "$stage/$pkg/package.json"
# A manifest mismatch would make a wrapper installation depend on a missing package.
jq -es --slurpfile wrapper "$stage/$pkg/package.json" \
  'map(.name) | sort == ($wrapper[0].optionalDependencies | keys)' "$stage/packages.ndjson" > /dev/null
pack "$pkg" launcher.cmd >> "$stage/packages.ndjson"
cp "$stage/packages.ndjson" "$output/packages.ndjson"
