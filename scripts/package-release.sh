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

copy_notices() {
  local source=$1 target=$2 f found=false
  mkdir -p -- "$target"
  for f in "$source"/{LICENSE*,LICENCE*,COPYING*,NOTICE*,COPYRIGHT*,PATENTS}; do
    if [[ -f "$f" ]]; then cp -- "$f" "$target/"; found=true; fi
  done
  if ! $found; then printf 'Missing third-party notices for %s\n' "$target" >&2; return 1; fi
}

export CGO_ENABLED=0 GOOS=linux
for arch in amd64 arm64; do
  export GOARCH=$arch
  pkg="$work/$arch"
  mkdir -p "$pkg"
  go build -mod=readonly -trimpath -ldflags "-X main.version=$version" -o "$pkg/iac-policy-gate" ./cmd/iac-policy-gate
  copy_notices "$(go env GOROOT)" "$pkg/third-party/go"
  go list -mod=readonly -deps -f '{{with .Module}}{{if not .Main}}{{.Path}}{{"\t"}}{{.Dir}}{{end}}{{end}}' ./cmd/iac-policy-gate |
    sort -u > "$work/modules-$arch.tsv"
  while IFS=$'\t' read -r path module_dir; do
    [[ -n "$path" ]] || continue
    copy_notices "$module_dir" "$pkg/third-party/$path"
  done < "$work/modules-$arch.tsv"

  if [[ "$arch" == amd64 ]]; then
    [[ $("$pkg/iac-policy-gate" --version) == "$version" ]]
    IAC_POLICY_GATE_BIN="$pkg/iac-policy-gate" bash tests/smoke.sh
    IAC_POLICY_GATE_BIN="$pkg/iac-policy-gate" bash tests/aws-fsbp-smoke.sh
    IAC_POLICY_GATE_BIN="$pkg/iac-policy-gate" bash tests/deployment-smoke.sh
  fi
  go version -m "$pkg/iac-policy-gate" | grep -Eq "^[[:space:]]*build[[:space:]]+GOARCH=$arch$"
  tar --sort=name --mtime=@0 --owner=0 --group=0 --numeric-owner -C "$pkg" \
    -czf "$dist/iac-policy-gate_${version}_linux_${arch}.tar.gz" iac-policy-gate third-party
done
(cd "$dist"; sha256sum "iac-policy-gate_${version}_linux_amd64.tar.gz" "iac-policy-gate_${version}_linux_arm64.tar.gz" > SHA256SUMS)
