#!/usr/bin/env bash
set -euo pipefail

if [ $# -lt 1 ]; then
  echo "usage: make new-module name=order" >&2
  exit 1
fi

name="$1"
pkg="$(echo "$name" | tr '[:upper:]' '[:lower:]' | tr -cd 'a-z0-9_')"
title="$(echo "$pkg" | awk -F_ '{for (i=1; i<=NF; i++) printf toupper(substr($i,1,1)) substr($i,2)}')"
dest="internal/domain/$pkg"

if [ -e "$dest" ]; then
  echo "module $dest already exists" >&2
  exit 1
fi

cp -R internal/domain/_template "$dest"
find "$dest" -type f -name '*.go' -exec sed -i \
  -e "s/package example/package $pkg/g" \
  -e "s/example/$pkg/g" \
  -e "s/Example/$title/g" {} +

echo "created $dest (package $pkg, type $title)"
echo
echo "next steps:"
echo "  1. add Models() to bootstrap.Models() if the module owns tables"
echo "  2. construct it in bootstrap.newServices/wire and append to registry()"
echo "  3. add permission codes to the menu seed if the module exposes buttons"
