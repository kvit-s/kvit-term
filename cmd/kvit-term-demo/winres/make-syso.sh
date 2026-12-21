#!/usr/bin/env bash
# Writes the icon of kvit-term-demo.exe, which Windows Explorer shows for the
# file: draws winres/kvit-term.ico from icons/kvit-term.svg (tools/appicon),
# then puts it into cmd/kvit-term-demo/rsrc_windows_amd64.syso. Run it after
# editing the SVG; both files are committed, so no build needs it.
#
#   cmd/kvit-term-demo/winres/make-syso.sh
#
# The go command links a .syso file in a package's folder into every
# windows/amd64 build of that package, so ./build.sh --win, --cross and `go
# build` get the icon too.
#
# The tool is go-winres (github.com/tc-hib/go-winres), run with `go run` at a
# pinned version, so it needs no installation and leaves go.mod alone.
set -euo pipefail
cd "$(dirname "$0")/../../.."
export CGO_ENABLED=0

GO_WINRES=github.com/tc-hib/go-winres@v0.3.3

go run ./tools/appicon
cd cmd/kvit-term-demo
go run "$GO_WINRES" make \
    --in winres/winres.json \
    --out rsrc \
    --arch amd64
echo "wrote cmd/kvit-term-demo/rsrc_windows_amd64.syso"
