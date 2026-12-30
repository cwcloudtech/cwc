#!/bin/sh
# go-tui doesn't compile for the browser: this makes a copy of it with _go-tui/, and a go.mod which uses it, in .web/.
# ./web-mod.sh && GOOS=js GOARCH=wasm go build -modfile=.web/go.mod -o cwc.wasm .
set -e
cd "$(dirname "$0")"
lib=github.com/grindlemire/go-tui
to="$PWD/.web"
rm -rf "$to"
mkdir "$to"
go mod download "$lib"
cp -R "$(go list -m -f '{{.Dir}}' "$lib")" "$to/go-tui"
chmod -R u+w "$to/go-tui"
rm "$to/go-tui/app_resize_unix.go" "$to/go-tui/app_suspend_unix.go" # built for all that isn't Windows
cp _go-tui/*.go "$to/go-tui/"
cp go.mod go.sum "$to/"
go mod edit -replace "$lib=$to/go-tui" "$to/go.mod"
