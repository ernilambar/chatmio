#!/usr/bin/env bash
# Run the quality gate and build the publishable macOS bundle.
#
#   ./scripts/bundle.sh
#
# Produces the same artifacts .github/workflows/release.yml attaches to a
# release: the .app bundle, its -macos-arm64.zip archive and SHA256SUMS, all
# under dist/. Only darwin/arm64 is supported: no Intel build, no universal
# binary.
set -euo pipefail

root="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$root"

# read_info prints a scalar from the `info` block of build/config.yml.
read_info() {
    awk -v key="$1" '
        /^[[:space:]]*info:/ { in_info = 1; next }
        /^[^[:space:]#]/ { in_info = 0 }
        in_info && $0 ~ "^[[:space:]]+" key ":" {
            value = $0
            sub("^[[:space:]]+" key ":[[:space:]]*", "", value)
            sub(/[[:space:]]+#.*$/, "", value)
            gsub(/^"|"$/, "", value)
            print value
            exit
        }
    ' "$root/build/config.yml"
}

app_name="$(read_info productName)"
identifier="$(read_info productIdentifier)"
version="$(read_info version)"
project_name="${identifier##*.}"
output_name="$project_name"

if [ -z "$app_name" ]; then
    printf 'error: build/config.yml has no info.productName\n' >&2
    exit 1
fi
if [ -z "$project_name" ]; then
    printf 'error: build/config.yml has no info.productIdentifier\n' >&2
    exit 1
fi
if [ -z "$version" ]; then
    printf 'error: build/config.yml has no info.version\n' >&2
    exit 1
fi

if [ "$(uname -s)" != "Darwin" ]; then
    printf 'error: this app targets macOS only (this host is %s)\n' "$(uname -s)" >&2
    exit 1
fi

# hw.optional.arm64 stays 1 on Apple silicon even under Rosetta, where uname -m
# reports x86_64; checking the hardware keeps an Intel build from passing as
# the supported target.
if [ "$(sysctl -n hw.optional.arm64 2>/dev/null || echo 0)" != "1" ]; then
    printf 'error: Apple silicon required; this is an Intel Mac\n' >&2
    exit 1
fi

wails_version="$(go list -m -f '{{.Version}}' github.com/wailsapp/wails/v3)"
wails="${WAILS:-$(command -v wails3 || true)}"
if [ -z "$wails" ]; then
    wails="$(go env GOPATH)/bin/wails3"
fi
if [ ! -x "$wails" ]; then
    printf 'error: wails3 CLI not found; install with:\n' >&2
    printf '  go install github.com/wailsapp/wails/v3/cmd/wails3@%s\n' "$wails_version" >&2
    exit 1
fi

printf '==> frontend\n'
(
    cd frontend
    npm ci
    # main.go embeds frontend/dist, and wails3 generate bindings compiles the
    # main package, so the frontend must exist before bindings are regenerated.
    npm run build
)

printf '==> wails bindings\n'
bindings_state() {
    git status --porcelain -- frontend/bindings
    git diff -- frontend/bindings
}
bindings_before="$(bindings_state)"
"$wails" generate bindings -clean=true -ts
# Wails writes generated files executable. Normalise them so generation does
# not dirty the tree with mode-only changes.
find frontend/bindings -type f -exec chmod 644 {} +
bindings_after="$(bindings_state)"
if [ "$bindings_before" != "$bindings_after" ]; then
    printf 'error: wails bindings changed during generation; commit them and retry:\n' >&2
    git status --short -- frontend/bindings >&2
    exit 1
fi

(
    cd frontend
    npm run check
)

# frontend/dist is embedded by main.go, so the frontend build must exist before
# Go can compile or vet the main package on a fresh checkout.
printf '==> gofmt\n'
unformatted="$(gofmt -l .)"
if [ -n "$unformatted" ]; then
    printf 'error: not gofmt-formatted:\n%s\n' "$unformatted" >&2
    exit 1
fi

printf '==> go vet\n'
go vet ./...

printf '==> go test\n'
go test ./...

printf '==> wails build (release)\n'
# Releases require macOS 15 or later. Info.plist advertises the floor to
# LaunchServices, and the Taskfile stamps it into the Mach-O as well; Go's
# internal linker would otherwise default to an older minimum.
deployment_target="15.0"
rm -rf dist
mkdir -p dist
"$wails" build
"$wails" task darwin:create:app:bundle

built_app="$root/build/bin/$project_name.app"
if [ ! -d "$built_app" ]; then
    printf 'error: expected bundle not found: %s\n' "$built_app" >&2
    exit 1
fi

dist_app="$root/dist/$app_name.app"
ditto "$built_app" "$dist_app"

app_arch="$(lipo -archs "$dist_app/Contents/MacOS/$output_name")"
if [ "$app_arch" != "arm64" ]; then
    printf 'error: expected arm64 app binary, got: %s\n' "$app_arch" >&2
    exit 1
fi

min_version="$(plutil -extract LSMinimumSystemVersion raw -o - "$dist_app/Contents/Info.plist" 2>/dev/null || true)"
if [ "$min_version" != "$deployment_target" ]; then
    printf 'error: expected LSMinimumSystemVersion %s, got: %s\n' "$deployment_target" "$min_version" >&2
    exit 1
fi

binary_version="$(vtool -show-build "$dist_app/Contents/MacOS/$output_name" | awk '/minos/ { print $2; exit }')"
if [ "$binary_version" != "$deployment_target" ]; then
    printf 'error: expected Mach-O minos %s, got: %s\n' "$deployment_target" "$binary_version" >&2
    exit 1
fi

printf '==> package\n'
zip="$root/dist/$app_name-macos-arm64.zip"
# --norsrc --noextattr keeps AppleDouble ._* entries out of the archive; the
# signature lives in the Mach-O and CodeResources, not in an xattr.
ditto -c -k --norsrc --noextattr --keepParent "$dist_app" "$zip"
(cd "$root/dist" && shasum -a 256 "$app_name-macos-arm64.zip" >SHA256SUMS)

printf '\nbundle:  %s\narchive: %s\ndigest:  %s\nversion: %s\n' \
    "$dist_app" "$zip" "$(cat "$root/dist/SHA256SUMS")" "$version"
