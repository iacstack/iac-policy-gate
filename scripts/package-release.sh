#!/usr/bin/env bash
set -euo pipefail
shopt -s nocaseglob nullglob
version="${1:?release version}"
dist="${2:?output directory}"
[[ "$version" =~ ^v(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)$ ]]
mkdir -p -- "$dist"
dist=$(realpath -- "$dist")
work=$(mktemp -d)
trap 'rm -rf -- "$work"' EXIT
cd "$(dirname "${BASH_SOURCE[0]}")/.."

python3 scripts/check-source-inputs.py

export CGO_ENABLED=0 GOOS=linux
for arch in amd64 arm64; do
  export GOARCH=$arch
  pkg="$work/$arch"
  bash scripts/collect-licenses.sh "$pkg" ./cmd/iac-policy-gate
  go build -buildvcs=false -mod=readonly -trimpath -ldflags "-X main.version=$version" -o "$pkg/iac-policy-gate" ./cmd/iac-policy-gate

  if [[ "$arch" == amd64 ]]; then
    [[ $("$pkg/iac-policy-gate" --version) == "$version" ]]
    IAC_POLICY_GATE_BIN="$pkg/iac-policy-gate" bash tests/smoke.sh
    IAC_POLICY_GATE_BIN="$pkg/iac-policy-gate" bash tests/aws-fsbp-smoke.sh
    IAC_POLICY_GATE_BIN="$pkg/iac-policy-gate" bash tests/deployment-smoke.sh
  fi
  go version -m "$pkg/iac-policy-gate" | grep -Eq "^[[:space:]]*build[[:space:]]+GOARCH=$arch$"
  tar --sort=name --mtime=@0 --owner=0 --group=0 --numeric-owner -C "$pkg" \
    -czf "$dist/iac-policy-gate_${version}_linux_${arch}.tar.gz" iac-policy-gate LICENSE NOTICE THIRD_PARTY_NOTICES.md LICENSES third-party go-modules.tsv toolchain.txt
done
source_archive=$(bash scripts/package-corresponding-source.sh "$dist" "$version" | tail -n 1)
[[ $(tar -xOf "$source_archive" source/SOURCE_VERSION) == "$version" ]]
[[ $(tar -xOf "$source_archive" source/SOURCE_REVISION) == "$(git rev-parse HEAD)" ]]
(cd "$dist"; sha256sum "iac-policy-gate_${version}_linux_amd64.tar.gz" "iac-policy-gate_${version}_linux_arm64.tar.gz" "$(basename "$source_archive")" > SHA256SUMS)
