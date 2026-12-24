#!/usr/bin/env bash
# SPDX-License-Identifier: Apache-2.0
# Verify the exact extracted release archives, not a separately compiled CLI.
set -euo pipefail
version=${1:?Supply release version}
dist=$(realpath "${2:?Supply artifact directory}")
[[ "$version" =~ ^v(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)$ ]]
: "${SARIF_SCHEMA:?Set the verified SARIF schema path}"
: "${SARIF_PYTHON:?Set the Python executable with jsonschema}"
[[ -f "$SARIF_SCHEMA" && -x "$SARIF_PYTHON" ]]
export SARIF_SCHEMA=$(realpath "$SARIF_SCHEMA")
SARIF_PYTHON="$(cd "$(dirname "$SARIF_PYTHON")" && pwd)/$(basename "$SARIF_PYTHON")"
cd "$(dirname "${BASH_SOURCE[0]}")/.."
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
python3 scripts/check-release-packet.py "$version" "$(git rev-parse HEAD)" "$(sha256sum "$dist/SHA256SUMS" | cut -d' ' -f1)" "$dist"
source_archive="$dist/iac-policy-gate_$(git rev-parse HEAD)_source.tar.gz"
toolchain=$(tr -d '[:space:]' < .go-version)
if [[ $(uname -m) == x86_64 ]]; then
  host=amd64
elif [[ $(uname -m) == aarch64 ]]; then
  host=arm64
else
  echo 'Unsupported verification host architecture' >&2
  exit 1
fi
for arch in amd64 arm64; do
  filename="iac-policy-gate_${version}_linux_${arch}.tar.gz"
  target="$work/$arch"
  mkdir "$target"
  tar -xzf "$dist/$filename" -C "$target"
  binary="$target/iac-policy-gate"
  for notice in LICENSE NOTICE THIRD_PARTY_NOTICES.md LICENSES third-party go-modules.tsv toolchain.txt; do
    [[ -e "$target/$notice" ]] || { echo "Missing $notice for $arch" >&2; exit 1; }
  done
  cmp LICENSE "$target/LICENSE"
  cmp NOTICE "$target/NOTICE"
  cmp THIRD_PARTY_NOTICES.md "$target/THIRD_PARTY_NOTICES.md"
  metadata=$(go version -m "$binary")
  grep -Eq "^[[:space:]]+build[[:space:]]+GOARCH=$arch$" <<< "$metadata"
  grep -F "go$toolchain" <<< "$(sed -n '1p' <<< "$metadata")" >/dev/null
  grep -F "go$toolchain " "$target/toolchain.txt" >/dev/null
  if [[ "$arch" == "$host" ]]; then
    executable="$binary"
    mode=native
  else
    case "$arch" in
      arm64) emulator=qemu-aarch64 ;;
      amd64) emulator=qemu-x86_64 ;;
    esac
    command -v "$emulator" >/dev/null || { echo "Cannot qualify $arch: $emulator is required" >&2; exit 1; }
    "$emulator" --version
    executable="$target/run"
    printf '#!/usr/bin/env bash\nexec %q %q "$@"\n' "$emulator" "$binary" > "$executable"
    chmod +x "$executable"
    mode=emulated
  fi
  [[ $("$executable" --version) == "$version" ]]
  export IAC_POLICY_GATE_BIN="$executable"
  for smoke in smoke aws-fsbp-smoke deployment-smoke; do
    bash "tests/$smoke.sh"
  done
  "$SARIF_PYTHON" tests/packs-smoke.py
  printf 'PASS: extracted %s (%s) version %s, all CLI/pack/SARIF smoke.\n' "$arch" "$mode" "$version"
done

# Rebuild from the paired source offline once; this is a source-portability
# check, never a substitute for the qualified extracted executable.
mkdir "$work/source-rebuild"
tar -xzf "$source_archive" -C "$work/source-rebuild"
(
  cd "$work/source-rebuild/source"
  CGO_ENABLED=0 GOOS=linux GOARCH="$host" GOPROXY=off go build \
    -buildvcs=false -mod=vendor -trimpath -ldflags="-X main.version=$version" \
    -o "$work/source-rebuild/gate" ./cmd/iac-policy-gate
)
[[ $("$work/source-rebuild/gate" --version) == "$version" ]]
printf 'PASS: corresponding source rebuilt offline on %s.\n' "$host"
