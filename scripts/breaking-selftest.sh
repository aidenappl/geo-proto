#!/usr/bin/env bash
# Proves the breaking check still bites: renumbers one Place field and
# deletes another in a scratch copy of the contract, then expects
# `buf breaking` against the working tree to fail. CI runs it so a loosened
# buf.yaml can't quietly stop guarding the wire.
set -euo pipefail

root=$(cd "$(dirname "$0")/.." && pwd)
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT

cp "$root/buf.yaml" "$tmp/"
cp -R "$root/proto" "$tmp/"
f="$tmp/proto/geo/v1/common.proto"

# The unchanged copy must pass, so a failure below means the mutation.
buf breaking "$tmp" --against "$root"

sed -i.bak -e 's/^  string label = 1;$/  string label = 99;/' -e '/^  double confidence = 6;$/d' "$f"
if ! grep -q '^  string label = 99;$' "$f" || grep -q '^  double confidence = 6;$' "$f"; then
  echo "breaking-selftest: the mutation didn't apply; update this script" >&2
  exit 1
fi

if buf breaking "$tmp" --against "$root" >/dev/null 2>&1; then
  echo "breaking-selftest: buf breaking accepted a renumbered and a deleted field" >&2
  exit 1
fi
echo "breaking-selftest: ok, buf breaking rejects wire breaks"
