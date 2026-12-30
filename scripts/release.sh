#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."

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
    ' "build/config.yml"
}

version="$(read_info version)"
if [ -z "$version" ]; then
    echo "error: build/config.yml has no info.version" >&2
    exit 1
fi

for plist in build/darwin/Info.plist build/darwin/Info.dev.plist; do
    plist_version="$(plutil -extract CFBundleShortVersionString raw -o - "$plist" 2>/dev/null || true)"
    if [[ "$plist_version" != "$version" ]]; then
        echo "error: $plist version '$plist_version' does not match build/config.yml info.version $version" >&2
        exit 1
    fi
done

tag="${1:-}"
if [ -z "$tag" ]; then
    echo "usage: scripts/release.sh vX.Y.Z (current version: v$version)" >&2
    exit 1
fi
if [[ "$tag" != v* ]]; then
    tag="v$tag"
fi

expected="v$version"
if [[ "$tag" != "$expected" ]]; then
    echo "error: $tag does not match build/config.yml info.version $version (expected $expected)" >&2
    exit 1
fi

if [[ -n "$(git status --porcelain)" ]]; then
    echo "error: working tree is not clean" >&2
    exit 1
fi

if git rev-parse -q --verify "refs/tags/$tag" >/dev/null; then
    echo "error: tag $tag already exists" >&2
    exit 1
fi

scripts/bundle.sh

# The quality gate may regenerate bindings. Tag only committed sources.
if [[ -n "$(git status --porcelain)" ]]; then
    echo "error: the build changed tracked files; commit them and retry" >&2
    exit 1
fi

git tag -a "$tag" -m "$tag"
git push origin "$tag"
echo "pushed $tag; GitHub Actions will publish the release"
echo "after it publishes: cd ~/Code/personal/homebrew-tap && bin/release-cask chatmio ${tag#v}"
