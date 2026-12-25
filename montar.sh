#!/bin/sh
# Monta o site em _site: WebAssembly, currículo em texto e página.
set -eu
cd "$(dirname "$0")"
rm -rf _site && cp -r site _site
GOOS=js GOARCH=wasm go build -trimpath -ldflags='-s -w' -o _site/curriculo.wasm ./web
cp "$(go env GOROOT)/lib/wasm/wasm_exec.js" _site/
go run . --texto > _site/cv.txt
