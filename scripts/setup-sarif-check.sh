#!/usr/bin/env bash
# SPDX-License-Identifier: Apache-2.0
set -euo pipefail
dest=${1:?Supply a fresh outside-checkout destination}
[[ ! -e "$dest" ]] || { echo 'SARIF validation directory already exists' >&2; exit 1; }
mkdir -p -- "$dest"
curl -fsSL --retry 3 https://raw.githubusercontent.com/oasis-tcs/sarif-spec/main/sarif-2.1/schema/sarif-schema-2.1.0.json -o "$dest/schema.json"
echo "c3b4bb2d6093897483348925aaa73af03b3e3f4bd4ca38cef26dcb4212a2682e  $dest/schema.json" | sha256sum -c -
python3 -m venv "$dest/venv"
"$dest/venv/bin/pip" install --disable-pip-version-check jsonschema==4.25.1
