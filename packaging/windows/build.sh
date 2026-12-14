#!/bin/sh
# Builds nexusql-setup.exe: build.sh <nexusql.exe> <version> <out.exe>. Needs makensis (nsis).
set -eu
exe=$(realpath "$1")
version=$2
mkdir -p "$(dirname "$3")"
out=$(realpath -m "$3")
root=$(realpath "$(dirname "$0")/../..")
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT

cd "$root"
CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build -ldflags "-s -w -H=windowsgui" -o "$tmp/launcher.exe" ./cmd/launcher
cd packaging/windows
makensis -V2 -WX "-DVERSION=$version" "-DNUMERIC=${version%%-*}" "-DEXE=$exe" "-DLAUNCHER=$tmp/launcher.exe" "-DOUT=$out" setup.nsi
